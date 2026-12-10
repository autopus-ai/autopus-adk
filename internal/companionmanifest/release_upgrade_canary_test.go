package companionmanifest

import (
	"fmt"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type upgradeCanaryStep struct {
	Name string         `yaml:"name"`
	Uses string         `yaml:"uses"`
	With map[string]any `yaml:"with"`
	Env  map[string]any `yaml:"env"`
	Run  string         `yaml:"run"`
}

type upgradeCanaryJob struct {
	Permissions map[string]string   `yaml:"permissions"`
	RunsOn      string              `yaml:"runs-on"`
	Steps       []upgradeCanaryStep `yaml:"steps"`
}

type upgradeCanaryWorkflow struct {
	On          map[string]recoveryDispatch `yaml:"on"`
	Permissions map[string]string           `yaml:"permissions"`
	Jobs        map[string]upgradeCanaryJob `yaml:"jobs"`
}

func readUpgradeCanaryWorkflow(t *testing.T) (string, upgradeCanaryWorkflow) {
	t.Helper()
	raw := readReleaseFile(t, ".github/workflows/upgrade-canary.yaml")
	var workflow upgradeCanaryWorkflow
	if err := yaml.Unmarshal([]byte(raw), &workflow); err != nil {
		t.Fatalf("parse upgrade canary workflow: %v", err)
	}
	return raw, workflow
}

func upgradeCanaryStepNamed(t *testing.T, workflow upgradeCanaryWorkflow, name string) upgradeCanaryStep {
	t.Helper()
	for _, step := range workflow.Jobs["public-asset-admission"].Steps {
		if step.Name == name {
			return step
		}
	}
	t.Fatalf("upgrade canary step %q is missing", name)
	return upgradeCanaryStep{}
}

func TestUpgradeCanary_ManualExactPublicSignedPredecessorToCurrent(t *testing.T) {
	c := currentReleaseCoordinate()
	raw, workflow := readUpgradeCanaryWorkflow(t)
	dispatch, ok := workflow.On["workflow_dispatch"]
	if len(workflow.On) != 1 || !ok || len(dispatch.Inputs) != 0 {
		t.Fatalf("upgrade canary trigger is not input-free workflow_dispatch: %#v", workflow.On)
	}
	if len(workflow.Permissions) != 1 || workflow.Permissions["contents"] != "read" {
		t.Fatalf("upgrade canary permissions = %#v, want contents: read", workflow.Permissions)
	}
	job := workflow.Jobs["public-asset-admission"]
	if job.RunsOn != "macos-15" || len(job.Permissions) != 0 {
		t.Fatalf("upgrade canary job boundary = runner %q permissions %#v", job.RunsOn, job.Permissions)
	}
	admission := upgradeCanaryStepNamed(t, workflow,
		"Admit exact public signed "+c.priorPhase+" to "+c.phase+" upgrade")
	for _, required := range []string{
		"posix-upgrade-canary.sh live " + c.priorVersion + " " + c.version,
		fmt.Sprintf(".previous_public_version == %q", c.priorVersion),
		fmt.Sprintf(".candidate_public_version == %q", c.version),
		`.actual_release_executables_verified == true`,
		`.public_signed_installers_verified == true`,
	} {
		if !strings.Contains(admission.Run, required) {
			t.Fatalf("upgrade canary admission missing %q", required)
		}
	}
	for _, forbidden := range []string{"${{ inputs.", "github.event.inputs", "PREVIOUS_VERSION", "CANDIDATE_VERSION"} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("upgrade canary retains variable version authority %q", forbidden)
		}
	}
	if len(admission.Env) != 2 ||
		admission.Env["UPGRADE_CANARY_RECEIPT_DIR"] == nil ||
		admission.Env["UPGRADE_CANARY_GITHUB_TOKEN"] != "${{ github.token }}" {
		t.Fatalf("upgrade canary admission env = %#v", admission.Env)
	}
}

func TestUpgradeCanary_BindsAvailablePublicPredecessorAndCandidateProvenance(t *testing.T) {
	_, workflow := readUpgradeCanaryWorkflow(t)
	step := upgradeCanaryStepNamed(t, workflow, "Bind public release and workflow provenance")
	c, pins := currentReleaseCoordinate(), currentPredecessorPins
	for _, required := range []string{
		"releases/" + pins.releaseID,
		pins.tagObjectSHA,
		c.priorCommit,
		pins.treeSHA,
		"sha256:" + pins.arm64Archive,
		"releases/tags/" + c.tag, "git/ref/tags/" + c.priorTag,
		`schema_version:"autopus-upgrade-canary-provenance.v1"`,
		"GITHUB_WORKFLOW_REF", "GITHUB_WORKFLOW_SHA", "GITHUB_RUN_ID", "GITHUB_RUN_ATTEMPT",
	} {
		if !strings.Contains(step.Run, required) {
			t.Fatalf("upgrade canary provenance missing %q", required)
		}
	}
	if len(step.Env) != 2 || step.Env["GITHUB_TOKEN"] != "${{ github.token }}" || step.Env["RECEIPT_DIR"] == nil {
		t.Fatalf("upgrade canary provenance env = %#v", step.Env)
	}
	for _, unavailable := range []string{"aws s3", "gs://", "azure", "rekor upload", "cosign attest"} {
		if strings.Contains(strings.ToLower(step.Run), unavailable) {
			t.Fatalf("upgrade canary invents external receipt authority %q", unavailable)
		}
	}
}

func TestUpgradeCanary_PinsActionsAndUploadsDiagnosticReceipt(t *testing.T) {
	raw, workflow := readUpgradeCanaryWorkflow(t)
	job := workflow.Jobs["public-asset-admission"]
	if len(job.Steps) != 4 {
		t.Fatalf("upgrade canary step count = %d, want 4", len(job.Steps))
	}
	if job.Steps[0].Uses != "actions/checkout@df4cb1c069e1874edd31b4311f1884172cec0e10" ||
		job.Steps[0].With["persist-credentials"] != false {
		t.Fatalf("upgrade canary checkout = %#v", job.Steps[0])
	}
	c := currentReleaseCoordinate()
	upload := upgradeCanaryStepNamed(t, workflow, "Upload public asset admission receipt")
	if upload.Uses != "actions/upload-artifact@ea165f8d65b6e75b540449e92b4886f43607fa02" ||
		upload.With["name"] != "upgrade-canary-"+c.priorVersion+"-to-"+c.version || upload.With["retention-days"] != 30 {
		t.Fatalf("upgrade canary receipt upload = %#v", upload)
	}
	if !strings.Contains(raw, "not a\n      # substitute for the immutable public release") {
		t.Fatal("upgrade canary receipt does not disclaim immutable authority")
	}
}

func TestUpgradeCanary_ModelsPublicV109WithoutManagedOMPConfig(t *testing.T) {
	raw := readReleaseFile(t, "scripts/release-signing/tests/posix-upgrade-canary.sh")
	omp := readReleaseFile(t, "scripts/release-signing/tests/posix-upgrade-canary-omp.sh")
	absence := `assert_absent "$PROJECT/.omp/config.yml"`
	creation := `printf 'theme:\n  dark: canary-user\n' > "$PROJECT/.omp/config.yml"`
	// From v0.50.127 the previous release claims .omp/config.yml, so the user
	// setting is added beside the claimed block instead of replacing it.
	appended := `printf 'theme:\n  dark: canary-user\n' >> "$PROJECT/.omp/config.yml"`
	for _, want := range []string{absence, creation, appended} {
		if !strings.Contains(omp, want) {
			t.Fatalf("upgrade canary OMP helper does not contain %q", want)
		}
	}
	verify, mutate := strings.Index(raw, "assert_public_previous_fixture\n"), strings.Index(raw, "write_user_omp_config\n")
	if verify < 0 || mutate < 0 {
		t.Fatal("live mode does not verify the previous fixture and then write the user OMP config")
	}
	if verify > mutate {
		t.Fatal("upgrade canary verifies the previous fixture after mutating it")
	}
	if !strings.Contains(raw, "    assert_previous_omp_surface\n") {
		t.Fatal("the previous fixture check does not verify the previous OMP surface")
	}
	if strings.Contains(raw+omp, `cat "$PROJECT/.omp/config.yml"`) {
		t.Fatal("upgrade canary still reads the absent predecessor OMP config")
	}
	if !strings.Contains(
		raw,
		`AUTOPUS_GITHUB_TOKEN=${UPGRADE_CANARY_GITHUB_TOKEN:-} "$AUTO" update`,
	) {
		t.Fatal("upgrade canary does not scope authenticated freshness lookup to candidate update")
	}
}
