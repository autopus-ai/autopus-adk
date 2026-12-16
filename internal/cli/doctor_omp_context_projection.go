package cli

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

func appendOMPContextDoctorChecks(checks []jsonCheck, report ompContextDoctorReport) []jsonCheck {
	if !report.Enabled {
		return checks
	}
	checks = append(checks, projectOMPContextDoctorChecks(report)...)
	sort.SliceStable(checks, func(i, j int) bool { return checks[i].ID < checks[j].ID })
	return checks
}

func projectOMPContextDoctorChecks(report ompContextDoctorReport) []jsonCheck {
	if !report.Enabled {
		return nil
	}
	severity, status := ompContextDoctorLevel(report.Status)
	mode := fmt.Sprintf("context status=%s reason=%s profile=%s requested_history=%s effective_history=%s requested_memory=%s effective_memory=%s",
		ompContextDoctorSafeToken(report.Status), ompContextDoctorSafeReason(report.Reason),
		ompContextDoctorSafeToken(report.Profile), ompContextDoctorSafeToken(report.RequestedHistoryMode),
		ompContextDoctorSafeToken(report.EffectiveHistoryMode), ompContextDoctorSafeToken(report.RequestedMemoryMode),
		ompContextDoctorSafeToken(report.EffectiveMemoryMode))
	if hint := ompContextRecovery(report.Reason); hint != "" {
		mode += " — " + hint + ", then run 'auto doctor'"
	}
	checks := []jsonCheck{
		{ID: "doctor.platform.omp.context.mode", Severity: severity, Status: status, Detail: mode},
		{
			ID: "doctor.platform.omp.context.receipt", Severity: severity, Status: status,
			Detail: fmt.Sprintf("receipt=%s freshness=%s identity_current=%t version=%s",
				ompContextDoctorSafeToken(report.ReceiptStatus), ompContextDoctorSafeToken(report.ReceiptFreshness),
				report.IdentityCurrent, ompContextDoctorSafeVersion(report.CurrentVersion)),
		},
		{
			ID: "doctor.platform.omp.context.lifecycle", Severity: severity, Status: status,
			Detail: fmt.Sprintf("checkpoint=%t rehydrated=%t exact_match=%t",
				report.Checkpoint, report.Rehydrated, report.ExactMatch),
		},
		{
			ID: "doctor.platform.omp.context.fallback", Severity: severity, Status: status,
			Detail: fmt.Sprintf("fallback=%s reason=%s",
				ompContextDoctorSafeToken(report.FallbackMode), ompContextDoctorSafeReason(report.FallbackReason)),
		},
		{
			ID: "doctor.platform.omp.context.artifact", Severity: severity, Status: status,
			Detail: fmt.Sprintf("cleanup_count=%d root_class=%s",
				safeOMPContextDoctorCount(report.ArtifactCleanupCount), ompContextDoctorSafeToken(report.RootClass)),
		},
		{
			ID: "doctor.platform.omp.context.memory", Severity: severity, Status: status,
			Detail: fmt.Sprintf("interception=%t provenance=%t active_injection=%t",
				report.MemoryInterception, report.MemoryProvenance, report.MemoryActiveInjection),
		},
	}
	if report.Expiry != "" {
		expiry, _ := time.Parse(time.RFC3339, report.Expiry)
		state := canaryAge(expiry, time.Now(), canaryWindow)
		check := jsonCheck{ID: "doctor.platform.omp.context.expiry", Status: "pass", Severity: "info", Detail: "expires_at=" + report.Expiry + " state=" + state}
		if state != "fresh" {
			check.Status, check.Severity = "warn", "warning"
			check.Detail += "; run 'auto doctor omp-canary refresh --if-needed'"
		}
		checks = append(checks, check)
	}
	for _, capability := range report.Capabilities {
		capSeverity, capStatus := "info", "pass"
		if capability.Required && !capability.Supported {
			capSeverity, capStatus = ompContextDoctorLevel(report.Status)
		}
		checks = append(checks, jsonCheck{
			ID:       "doctor.platform.omp.context.capability." + ompContextDoctorSafeToken(capability.ID),
			Severity: capSeverity, Status: capStatus,
			Detail: fmt.Sprintf("capability=%s supported=%t required=%t reason=%s",
				ompContextDoctorSafeToken(capability.ID), capability.Supported, capability.Required,
				ompContextDoctorSafeReason(capability.Reason)),
		})
	}
	sort.SliceStable(checks, func(i, j int) bool { return checks[i].ID < checks[j].ID })
	return checks
}

// Only fixed text may enter diagnostics. A release canary or a model
// catalog refresh cannot replace the local installed-runtime receipt.
func ompContextRecovery(reason string) string {
	switch reason {
	case "identity_unverified":
		return "check PATH and verify 'omp --version'"
	case "config_readback_unproved", "config_schema_unproved":
		return "check 'omp config list --json' for readable compaction and memory settings"
	case "overlay_readback_unproved", "mode_readback_mismatch":
		return "compare the session overlay and selected omp_context_policy profile with 'omp config list --json'"
	case "receipt_invalid":
		return "check .autopus/runtime/omp-context for symlinks, private directories and valid 0600 receipt.json files"
	case "receipt_missing", "receipt_stale", "version_stale", "installed_lifecycle_unproved":
		return "run 'auto doctor omp-canary' for a fresh installed-canary receipt or select an omp_context_policy profile with history_mode and memory_mode off in autopus.yaml"
	case "persistence_control_unproved", "cleanup_unproved":
		return "verify runtime_root_policy isolation and cleanup in a fresh installed-canary run"
	case "memory_interception_unproved", "memory_provenance_unproved":
		return "verify memory interception and provenance or select a profile with memory_mode off in autopus.yaml"
	default:
		return ""
	}
}

func ompContextDoctorLevel(value string) (string, string) {
	switch value {
	case "supported":
		return "info", "pass"
	case "degraded":
		return "warning", "warn"
	default:
		return "error", "fail"
	}
}

func ompContextDoctorSafeToken(value string) string {
	value = ompDoctorToken(value)
	lower := strings.ToLower(value)
	for _, marker := range []string{"secret", "password", "bearer", "api_key", "api-key", "provider"} {
		if strings.Contains(lower, marker) {
			return "redacted"
		}
	}
	return value
}

func ompContextDoctorSafeVersion(value string) string {
	if ompDoctorVersion.MatchString(strings.TrimSpace(value)) {
		return strings.TrimSpace(value)
	}
	return "redacted"
}

func ompContextDoctorSafeReason(value string) string {
	allowed := map[string]bool{
		"fresh": true, "not_applicable": true, "not_requested": true,
		"identity_unverified": true, "config_readback_unproved": true, "config_schema_unproved": true,
		"config_schema_verified": true, "overlay_readback_verified": true, "overlay_readback_unproved": true,
		"installed_lifecycle_proved": true, "installed_lifecycle_unproved": true,
		"receipt_missing": true, "receipt_invalid": true, "receipt_stale": true, "version_stale": true,
		"mode_readback_mismatch": true, "persistence_control_unproved": true,
		"no_session_proved": true, "isolated_task_owned_proved": true,
		"cleanup_verified": true, "cleanup_unproved": true,
		"memory_interception_proved": true, "memory_interception_unproved": true,
		"memory_provenance_unproved": true, "verified": true,
		"required-source-changed": true, "ephemeral-state-unavailable": true,
		"runtime-cleanup-failed": true, "rehydration-verification-failed": true,
		// The compaction benefit is measured by a cohort run, not by the probe,
		// so its verdict needs its own vocabulary here. Three states, kept
		// distinct on purpose: proved good, measured to deliver nothing, and
		// never measured by this repository.
		"measured_reduction_verified": true, "measured_zero_reduction": true,
		"reduction_unmeasured": true, "version_unavailable": true,
	}
	if allowed[strings.TrimSpace(value)] {
		return strings.TrimSpace(value)
	}
	return "redacted"
}

func safeOMPContextDoctorCount(value int) int {
	if value < 0 || value > 1_000_000 {
		return -1
	}
	return value
}
