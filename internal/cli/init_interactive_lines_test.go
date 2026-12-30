package cli

// SPEC-TUIUX-001 T9: a line that comes from a decision prints once per run,
// however often the init loop settles the decision again after back moves.
// The REA Node notice is independent of the native model setting.

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/internal/cli/tui"
	"github.com/insajin/autopus-adk/pkg/config"
)

func TestInitInteractive_DecisionLinesPrintOncePerRun(t *testing.T) {
	newTUIUXEnv(t, true, "")
	original := reaNodeExec
	t.Cleanup(func() { reaNodeExec = original })
	node := &reaNodeExecRecorder{startErr: errors.New("node: not found")}
	reaNodeExec = node.exec
	tuiuxCatalogs(t, "CAT-B")

	// 뒤로 twice from the review: each time the wizard resumes, the stage
	// draws its table again, and the REA decision is settled again.
	run := runTUIUXIN(t, []tui.InitWizardResult{tuiuxW()}, "2\n", "2\n", "\n")

	require.Len(t, *run.calls, 3)
	require.Equal(t, 3, strings.Count(run.out, tuiuxReview+"\n"))
	notice := "  " + reaTextFor("ko").NodeAbsent + "\n"
	assert.Equal(t, 1, strings.Count(run.out, notice), run.out)
	assert.Len(t, node.commands, 1, "the Node probe runs once per run")
	// Catalog availability cannot trigger a model substitution on a redraw.
	rows := regexp.MustCompile(`(?m)^검증·리뷰\s+qa-explorer\s+\S+\s+세션 모델\s+세션 모델`).FindAllString(run.out, -1)
	assert.Len(t, rows, 3, run.out)
	assert.Equal(t, config.CodexProfile{}, readComposeCodexProfile(t, run.dir, "qa-explorer"))
	_, err := os.Stat(run.dir + "/autopus.yaml")
	assert.NoError(t, err, "the third review applied")
}
