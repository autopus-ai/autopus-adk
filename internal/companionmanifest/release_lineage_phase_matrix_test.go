package companionmanifest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Which coordinates the lineage verifier admits is a different question from
// what the source validator accepts, so the phase matrix lives on its own. A0
// bootstraps without prior evidence; every later live phase must reach the
// token check, and every failed or burned coordinate must be refused by the
// frozen policy rather than silently treated as a new phase.
func TestLineageVerifier_A0BootstrapsWhileA1ThroughCurrentWithoutLiveEvidenceFailClosed(t *testing.T) {
	script := filepath.Join(repositoryRoot(t), "scripts/companion-release/verify-public-key-lineage.sh")
	cases := []struct {
		name    string
		tag     string
		wantOK  bool
		message string
	}{
		{name: "A0", tag: "v0.50.69", wantOK: true, message: "bootstrap accepted"},
		{name: "A1", tag: "v0.50.70", message: "missing GITHUB_TOKEN"},
		{name: "A2", tag: "v0.50.71", message: "missing GITHUB_TOKEN"},
		{name: "A3", tag: "v0.50.72", message: "missing GITHUB_TOKEN"},
		{name: "A4", tag: "v0.50.73", message: "missing GITHUB_TOKEN"},
		{name: "A5", tag: "v0.50.74", message: "missing GITHUB_TOKEN"},
		{name: "A6", tag: "v0.50.77", message: "missing GITHUB_TOKEN"},
		{name: "A7", tag: "v0.50.78", message: "missing GITHUB_TOKEN"},
		{name: "A8", tag: "v0.50.79", message: "missing GITHUB_TOKEN"},
		{name: "A9", tag: "v0.50.80", message: "missing GITHUB_TOKEN"},
		{name: "A10", tag: "v0.50.81", message: "missing GITHUB_TOKEN"},
		{name: "A11", tag: "v0.50.82", message: "missing GITHUB_TOKEN"},
		{name: "A12", tag: "v0.50.83", message: "missing GITHUB_TOKEN"},
		{name: "A13", tag: "v0.50.84", message: "missing GITHUB_TOKEN"},
		{name: "A14", tag: "v0.50.85", message: "missing GITHUB_TOKEN"},
		{name: "A15", tag: "v0.50.86", message: "missing GITHUB_TOKEN"},
		{name: "A16", tag: "v0.50.87", message: "missing GITHUB_TOKEN"},
		{name: "A17", tag: "v0.50.88", message: "missing GITHUB_TOKEN"},
		{name: "A18", tag: "v0.50.89", message: "missing GITHUB_TOKEN"},
		{name: "A19", tag: "v0.50.90", message: "missing GITHUB_TOKEN"},
		{name: "A20", tag: "v0.50.91", message: "missing GITHUB_TOKEN"},
		{name: "A21", tag: "v0.50.92", message: "missing GITHUB_TOKEN"},
		{name: "A22", tag: "v0.50.109", message: "missing GITHUB_TOKEN"},
		{name: "A23", tag: "v0.50.111", message: "missing GITHUB_TOKEN"},
		{name: "A24", tag: "v0.50.113", message: "missing GITHUB_TOKEN"},
		{name: "A25", tag: "v0.50.114", message: "missing GITHUB_TOKEN"},
		{name: "A26", tag: "v0.50.115", message: "missing GITHUB_TOKEN"},
		{name: "A27", tag: "v0.50.116", message: "missing GITHUB_TOKEN"},
		{name: "A28", tag: "v0.50.117", message: "missing GITHUB_TOKEN"},
		{name: "A29", tag: "v0.50.118", message: "missing GITHUB_TOKEN"},
		{name: "A30", tag: "v0.50.119", message: "missing GITHUB_TOKEN"},
		{name: "A31", tag: "v0.50.120", message: "missing GITHUB_TOKEN"},
		{name: "A32", tag: "v0.50.121", message: "missing GITHUB_TOKEN"},
		{name: "A33", tag: "v0.50.122", message: "missing GITHUB_TOKEN"},
		{name: "A34", tag: "v0.50.123", message: "missing GITHUB_TOKEN"},
		{name: "A35", tag: "v0.50.125", message: "missing GITHUB_TOKEN"},
		{name: "A36", tag: "v0.50.127", message: "missing GITHUB_TOKEN"},
		{name: "A37", tag: "v0.50.128", message: "missing GITHUB_TOKEN"},
		{name: "A38", tag: "v0.50.131", message: "missing GITHUB_TOKEN"},
		{name: "A39", tag: "v0.50.132", message: "missing GITHUB_TOKEN"},
		{name: "A40", tag: "v0.50.133", message: "missing GITHUB_TOKEN"},
		{name: "A41", tag: "v0.51.0", message: "missing GITHUB_TOKEN"},
		{name: "A42", tag: "v0.51.1", message: "missing GITHUB_TOKEN"},
		{name: "A43", tag: "v0.51.2", message: "missing GITHUB_TOKEN"},
		{name: "A44", tag: "v0.51.3", message: "missing GITHUB_TOKEN"},
		{name: "A45", tag: "v0.51.4", message: "missing GITHUB_TOKEN"},
		{name: "A46", tag: "v0.51.5", message: "missing GITHUB_TOKEN"},
		{name: "A47", tag: "v0.51.6", message: "missing GITHUB_TOKEN"},
		{name: "A48", tag: "v0.51.7", message: "missing GITHUB_TOKEN"},
		{name: "A49", tag: "v0.51.8", message: "missing GITHUB_TOKEN"},
		{name: "A50", tag: "v0.51.9", message: "missing GITHUB_TOKEN"},
		{name: "A51", tag: "v0.51.10", message: "missing GITHUB_TOKEN"},
		{name: "A52", tag: "v0.52.0", message: "missing GITHUB_TOKEN"},
		{name: "A53", tag: "v0.53.0", message: "missing GITHUB_TOKEN"},
		{name: "A54", tag: "v0.54.0", message: "missing GITHUB_TOKEN"},
		{name: "A55", tag: "v0.55.0", message: "missing GITHUB_TOKEN"},
		{name: "A56", tag: "v0.56.0", message: "missing GITHUB_TOKEN"},
		{name: "A57", tag: "v0.57.0", message: "missing GITHUB_TOKEN"},
		{name: "A58", tag: "v0.58.0", message: "missing GITHUB_TOKEN"},
		{name: "A59", tag: "v0.59.0", message: "missing GITHUB_TOKEN"},
		{name: "A60", tag: "v0.60.0", message: "missing GITHUB_TOKEN"},
		{name: "A61", tag: "v0.60.1", message: "missing GITHUB_TOKEN"},
		{name: "A62", tag: "v0.60.2", message: "missing GITHUB_TOKEN"},
		{name: "A63", tag: "v0.60.3", message: "missing GITHUB_TOKEN"},
		{name: "A64", tag: "v0.60.4", message: "missing GITHUB_TOKEN"},
		{name: "A65", tag: "v0.60.5", message: "missing GITHUB_TOKEN"},
		{name: "A66", tag: "v0.60.6", message: "missing GITHUB_TOKEN"},
		{name: "A67", tag: "v0.60.7", message: "missing GITHUB_TOKEN"},
		{name: "A68", tag: "v0.60.8", message: "missing GITHUB_TOKEN"},
		{name: "A69", tag: "v0.60.9", message: "missing GITHUB_TOKEN"},
		{name: "A70", tag: "v0.61.0", message: "missing GITHUB_TOKEN"},
		{name: "A71", tag: "v0.62.0", message: "missing GITHUB_TOKEN"},
		{name: "A72", tag: "v0.63.0", message: "missing GITHUB_TOKEN"},
		{name: "A73", tag: "v0.64.0", message: "missing GITHUB_TOKEN"},
		{name: "A74", tag: "v0.65.0", message: "missing GITHUB_TOKEN"},
		{name: "A75", tag: "v0.66.0", message: "missing GITHUB_TOKEN"},
		{name: "A76", tag: "v0.67.0", message: "missing GITHUB_TOKEN"},
		{name: "A77", tag: "v0.68.0", message: "missing GITHUB_TOKEN"},
		{name: "A78", tag: "v0.68.1", message: "missing GITHUB_TOKEN"},
		{name: "A79", tag: "v0.68.2", message: "missing GITHUB_TOKEN"},
		{name: "A80", tag: "v0.69.0", message: "missing GITHUB_TOKEN"},
		{name: "A81", tag: "v0.70.0", message: "missing GITHUB_TOKEN"},
		{name: "A82", tag: "v0.71.0", message: "missing GITHUB_TOKEN"},
		{name: "A83", tag: "v0.72.0", message: "missing GITHUB_TOKEN"},
		{name: "failed_A6_tag_75", tag: "v0.50.75", message: frozenReleasePhasePolicy},
		{name: "failed_A6_tag_76", tag: "v0.50.76", message: frozenReleasePhasePolicy},
		{name: "failed_A22_tag_93", tag: "v0.50.93", message: frozenReleasePhasePolicy},
		{name: "failed_A22_tag_94", tag: "v0.50.94", message: frozenReleasePhasePolicy},
		{name: "failed_A22_tag_95", tag: "v0.50.95", message: frozenReleasePhasePolicy},
		{name: "failed_A22_tag_96", tag: "v0.50.96", message: frozenReleasePhasePolicy},
		{name: "failed_A22_tag_97", tag: "v0.50.97", message: frozenReleasePhasePolicy},
		{name: "failed_A22_tag_98", tag: "v0.50.98", message: frozenReleasePhasePolicy},
		{name: "failed_A22_tag_99", tag: "v0.50.99", message: frozenReleasePhasePolicy},
		{name: "failed_A22_tag_100", tag: "v0.50.100", message: frozenReleasePhasePolicy},
		{name: "burned_A23_tag_110", tag: "v0.50.110", message: frozenReleasePhasePolicy},
		{name: "burned_A24_tag_112", tag: "v0.50.112", message: frozenReleasePhasePolicy},
		{name: "burned_A35_tag_124", tag: "v0.50.124", message: frozenReleasePhasePolicy},
		{name: "burned_A36_tag_126", tag: "v0.50.126", message: frozenReleasePhasePolicy},
		{name: "burned_A38_tag_129", tag: "v0.50.129", message: frozenReleasePhasePolicy},
		{name: "burned_A38_tag_130", tag: "v0.50.130", message: frozenReleasePhasePolicy},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			command := exec.Command("bash", script)
			command.Env = []string{"GITHUB_REF_NAME=" + test.tag, "PATH=" + os.Getenv("PATH")}
			output, err := command.CombinedOutput()
			if test.wantOK && err != nil {
				t.Fatalf("A0 bootstrap failed: %v\n%s", err, output)
			}
			if !test.wantOK && err == nil {
				t.Fatalf("%s unexpectedly passed\n%s", test.name, output)
			}
			if !strings.Contains(string(output), test.message) {
				t.Fatalf("%s output = %q, want %q", test.name, output, test.message)
			}
		})
	}
}
