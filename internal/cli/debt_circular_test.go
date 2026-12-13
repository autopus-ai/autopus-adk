package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/debt"
)

func TestDebt_CircularCandidateOnlyReports(t *testing.T) {
	isolateStop(t)
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q")
	gitRun(t, dir, "commit", "-q", "--allow-empty", "-m", "initial")
	t.Setenv("AUTOPUS_DEBT_STOP", "on")
	writeFile(t, dir, "src/lib.rs", `const CODES: &[&str] = &["a", "b"];
fn valid(code: &str) -> bool { CODES.contains(&code) }
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn all_valid() {
        for code in CODES {
            assert!(valid(code));
        }
    }
}
`)
	out, err := runCobra(t, dir, newDebtBaselineCmd())
	require.NoError(t, err, out)
	base, err := debt.LoadBaseline(dir)
	require.NoError(t, err)
	assert.Empty(t, base.Items)
	assert.Contains(t, out, "0 items")
	out, err = runDebtCheckArgs(t, dir)
	require.NoError(t, err, out)
	assert.Contains(t, out, "circular-test all_valid")

	gitRun(t, dir, "add", "src/lib.rs")
	in := stopHookInput{SessionID: "debt-circular"}
	block, _ := debtGate(t.Context(), in, dir, []string{"src/lib.rs"})
	assert.Nil(t, block)

	writeFile(t, dir, "src/main.rs", "// TODO exercise the blocking path\nfn main() {}\n")
	out, err = runDebtCheckArgs(t, dir)
	require.Error(t, err, out)
	assert.Contains(t, out, "exercise the blocking path")
	assert.Contains(t, out, "circular-test all_valid")
	gitRun(t, dir, "add", "src/main.rs")
	block, _ = debtGate(t.Context(), in, dir, []string{"src/lib.rs", "src/main.rs"})
	require.NotNil(t, block)
	assert.Contains(t, block.Reason, "exercise the blocking path")
	assert.NotContains(t, block.Reason, "all_valid")
	out, err = runCobra(t, dir, newDebtCleanupCmd(), "--top", "1")
	require.NoError(t, err, out)
	assert.Contains(t, out, "exercise the blocking path")
	assert.NotContains(t, out, "all_valid", "report-only candidates cannot crowd out cleanup work")
}
