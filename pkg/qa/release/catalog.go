package release

import (
	"slices"

	qalane "github.com/insajin/autopus-adk/pkg/qa/lane"
)

// @AX:ANCHOR [AUTO] @AX:SPEC: SPEC-QAMESH-004: canonical release lane IDs and order drive plan, execution, roadmap, and tests.
// @AX:REASON: BuildPlan, Execute, Roadmap, and release guidance expect these lane IDs and ordering to remain stable.
func ReleaseLanes() []string {
	return qalane.Release()
}

// @AX:NOTE [AUTO] @AX:SPEC: SPEC-QAMESH-004: severity ordering defines threshold comparisons in the release blocker matrix.
func SeverityOrder() []Severity {
	return []Severity{SeverityNone, SeverityInfo, SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical}
}

// @AX:NOTE [AUTO] @AX:SPEC: SPEC-QAMESH-004: redaction rule labels must match command-preview masking behavior and JSON contract expectations.
func RedactionRules() []string {
	return []string{"token-flag", "env-secret", "credential-url", "private-path"}
}

func ValidateProfile(profile string) error {
	if _, ok := profilePolicies()[profile]; !ok {
		return ErrInvalidProfile
	}
	return nil
}

func profilePolicy(profile string) (ProfilePolicy, error) {
	policies := profilePolicies()
	policy, ok := policies[profile]
	if !ok {
		return ProfilePolicy{}, ErrInvalidProfile
	}
	return policy, nil
}

// Release profiles: the launch stages a release gate is run for.
const (
	ProfilePrelaunch        = "prelaunch"
	ProfileReleaseCandidate = "release-candidate"
	ProfilePostdeploySmoke  = "postdeploy-smoke"
)

// releaseProfiles lists every profile in launch order.
func releaseProfiles() []string {
	return []string{ProfilePrelaunch, ProfileReleaseCandidate, ProfilePostdeploySmoke}
}

// @AX:NOTE [AUTO] @AX:SPEC: SPEC-QAMESH-004: profile lane buckets encode launch blocking policy for prelaunch, release-candidate, and postdeploy-smoke.
func profilePolicies() map[string]ProfilePolicy {
	return map[string]ProfilePolicy{
		ProfilePrelaunch: {
			MustLanes:     []string{qalane.Fast, qalane.BrowserStaging, qalane.DesktopNative, qalane.GUIExplore},
			OptionalLanes: []string{qalane.CanaryExplicit},
			DeferredLanes: []string{qalane.MobileReadiness, qalane.EvidenceDashboard},
		},
		ProfileReleaseCandidate: {
			MustLanes:     []string{qalane.Fast, qalane.BrowserStaging, qalane.DesktopNative, qalane.CanaryExplicit},
			OptionalLanes: []string{qalane.GUIExplore, qalane.EvidenceDashboard},
			DeferredLanes: []string{qalane.MobileReadiness},
		},
		ProfilePostdeploySmoke: {
			MustLanes:     []string{qalane.CanaryExplicit},
			OptionalLanes: []string{qalane.Fast, qalane.BrowserStaging, qalane.GUIExplore, qalane.EvidenceDashboard},
			DeferredLanes: []string{qalane.DesktopNative, qalane.MobileReadiness},
		},
	}
}

func lanePolicy(policy ProfilePolicy, lane string) LanePolicy {
	switch {
	case slices.Contains(policy.MustLanes, lane):
		return LanePolicyMust
	case slices.Contains(policy.OptionalLanes, lane):
		return LanePolicyOptional
	default:
		return LanePolicyDeferred
	}
}

func LaneCatalog() []LaneCatalogRow {
	rows := make([]LaneCatalogRow, 0, len(ReleaseLanes()))
	for _, lane := range ReleaseLanes() {
		rows = append(rows, laneCatalogRow(lane))
	}
	return rows
}

// @AX:NOTE [AUTO] @AX:SPEC: SPEC-QAMESH-004: lane catalog rows hardcode owner SPEC, readiness contract, and implementation state for release governance.
func laneCatalogRow(id string) LaneCatalogRow {
	switch id {
	case qalane.Fast:
		return laneRow(id, "SPEC-QAMESH-002", "ready", "project-qa-run", releaseProfiles())
	case qalane.BrowserStaging:
		return laneRow(id, "SPEC-QAMESH-005", "ready", "project-local-journey-pack", releaseProfiles())
	case qalane.DesktopNative:
		return laneRow(id, "SPEC-QAMESH-005", "ready", "project-local-journey-pack", releaseProfiles())
	case qalane.GUIExplore:
		return laneRow(id, "SPEC-QAMESH-003", "ready", "explicit-gui-journey-pack", releaseProfiles())
	case qalane.MobileReadiness:
		return laneRow(id, "SPEC-QAMESH-006", "ready", "sibling-readiness-contract", releaseProfiles())
	case qalane.CanaryExplicit:
		return laneRow(id, "SPEC-QAMESH-004", "ready", "explicit-journey-pack", releaseProfiles())
	case qalane.EvidenceDashboard:
		// No adapter in pkg/qa/adapter lists this lane and no code path executes
		// it, so the catalog reports it as planned. Advertising "ready" is what
		// let the gate score it as a silent pass.
		return laneRow(id, "SPEC-QAMESH-007", "planned", "no-adapter-executor", releaseProfiles())
	default:
		return laneRow(id, "SPEC-QAMESH-004", "planned", "unknown", nil)
	}
}

func laneRow(lane, ownerSpec, state, readiness string, profiles []string) LaneCatalogRow {
	return LaneCatalogRow{
		Lane:                lane,
		OwnerSpec:           ownerSpec,
		OwnerRepo:           "autopus-adk",
		ReadinessContract:   readiness,
		ImplementationState: state,
		SupportedProfiles:   profiles,
	}
}

func SiblingSpecs() []SiblingSpec {
	return []SiblingSpec{
		{SpecID: "SPEC-QAMESH-005", OwnerRepo: "autopus-adk", Lanes: []string{qalane.BrowserStaging, qalane.DesktopNative}, Status: "ready", Relationship: "sibling"},
		{SpecID: "SPEC-QAMESH-006", OwnerRepo: "autopus-adk", Lanes: []string{qalane.MobileReadiness}, Status: "ready", Relationship: "sibling"},
		{SpecID: "SPEC-QAMESH-007", OwnerRepo: "autopus-adk", Lanes: []string{qalane.EvidenceDashboard}, Status: "planned", Relationship: "sibling"},
	}
}

func laneByID(lane string) LaneCatalogRow {
	for _, row := range LaneCatalog() {
		if row.Lane == lane {
			return row
		}
	}
	return laneCatalogRow(lane)
}
