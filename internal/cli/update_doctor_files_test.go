package cli

import (
	"bytes"
	"testing"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/stretchr/testify/require"
)

func TestDoctorComparisonDistinguishesFiles(t *testing.T) {
	findings := func(files ...string) []jsonCheck {
		var report doctorJSONReport
		var payload doctorPlatformPayload
		for _, path := range files {
			report.appendPlatformValidationFinding("codex", &payload, adapter.ValidationError{Level: "error", File: path, Message: "invalid"})
		}
		return report.checks
	}
	before := findings("a.md", "stable.md")
	after := findings("b.md", "stable.md")
	var out bytes.Buffer
	printDoctorComparison(&out, before, after)
	require.Contains(t, out.String(), "resolved: doctor.platform.codex [a.md]")
	require.Contains(t, out.String(), "new: doctor.platform.codex [b.md]")
	require.Contains(t, out.String(), "unchanged: doctor.platform.codex [stable.md]")
	out.Reset()
	printDoctorComparison(&out, before, []jsonCheck{{ID: "doctor.platform.codex", Status: "fail"}})
	require.Contains(t, out.String(), "unverified: doctor.platform.codex [a.md]")
}
