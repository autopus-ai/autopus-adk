package goldenfile

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recorder stands in for a test so a failure can be observed instead of
// failing this test.
type recorder struct {
	testing.TB
	failures []string
}

func (r *recorder) Errorf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}
func (r *recorder) Fatalf(format string, args ...any) { r.Errorf(format, args...) }

// setCI sets CI as the test binary would have seen it at start.
func setCI(t *testing.T, v string) {
	old := ciAtStart
	ciAtStart = v
	t.Cleanup(func() { ciAtStart = old })
}

func golden(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "out.golden")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o640))
	return path
}

// Without the switch a changed output fails and the file is not touched;
// the same output passes.
func TestAssert_ComparesWithoutTheSwitch(t *testing.T) {
	t.Setenv(Env, "")
	setCI(t, "")
	path := golden(t, "old\n")

	r := &recorder{TB: t}
	Assert(r, path, []byte("new\n"))
	require.Len(t, r.failures, 1)
	assert.Contains(t, r.failures[0], Env+"=1")
	data, _ := os.ReadFile(path)
	assert.Equal(t, "old\n", string(data))

	r = &recorder{TB: t}
	Assert(r, path, []byte("old\n"))
	assert.Empty(t, r.failures)
}

// UPDATE_GOLDEN=1 or a deprecated alias records a changed output and then
// passes; an unchanged file is not rewritten.
func TestAssert_RecordsOnlyChangedFiles(t *testing.T) {
	setCI(t, "")
	for name, setup := range map[string]func(t *testing.T) []bool{
		"env":   func(t *testing.T) []bool { t.Setenv(Env, "1"); return nil },
		"alias": func(t *testing.T) []bool { t.Setenv(Env, ""); return []bool{true} },
	} {
		t.Run(name, func(t *testing.T) {
			aliases := setup(t)
			path := golden(t, "old\n")
			r := &recorder{TB: t}
			Assert(r, path, []byte("new\n"), aliases...)
			assert.Empty(t, r.failures)
			data, _ := os.ReadFile(path)
			assert.Equal(t, "new\n", string(data))
			info, _ := os.Stat(path)
			assert.Equal(t, os.FileMode(0o640), info.Mode().Perm(), "an existing golden keeps its mode")

			past := time.Now().Add(-time.Hour).Truncate(time.Second)
			require.NoError(t, os.Chtimes(path, past, past))
			Assert(r, path, []byte("new\n"), aliases...)
			info, _ = os.Stat(path)
			assert.True(t, info.ModTime().Equal(past), "unchanged bytes are not written again")
		})
	}
}

// A missing golden is recorded with its directory.
func TestWrite_CreatesTheDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "x.golden")
	assert.True(t, Write(t, path, []byte("x")))
	assert.False(t, Write(t, path, []byte("x")))
}

// CI compares only: asking to record there fails and writes nothing. An
// explicit CI=false is a local run.
func TestUpdating_RefusesUnderCI(t *testing.T) {
	t.Setenv(Env, "1")
	setCI(t, "true")
	path := golden(t, "old\n")
	r := &recorder{TB: t}
	Assert(r, path, []byte("new\n"))
	require.NotEmpty(t, r.failures)
	assert.Contains(t, r.failures[0], "refusing to record golden files under CI")
	data, _ := os.ReadFile(path)
	assert.Equal(t, "old\n", string(data))

	setCI(t, "false")
	r = &recorder{TB: t}
	assert.True(t, Updating(r))
	assert.Empty(t, r.failures)
}

// A test that clears CI for the code under test (as the S16 parity tests
// do) still cannot record in a CI run.
func TestUpdating_CIClearedByATestStillRefuses(t *testing.T) {
	t.Setenv(Env, "1")
	setCI(t, "true")
	t.Setenv("CI", "")
	r := &recorder{TB: t}
	assert.False(t, Updating(r))
	require.NotEmpty(t, r.failures)
	assert.Contains(t, r.failures[0], "refusing to record")
}
