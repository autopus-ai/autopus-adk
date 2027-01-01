package verifyci

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
	"github.com/stretchr/testify/require"
)

const replayPkg = "example.com/ci/db"

func setupReplayFixture(t *testing.T) (string, TimingReport) {
	t.Helper()
	dir, _ := producerCheckout(t)
	t.Setenv("MODE", "")
	t.Setenv("ONCE", filepath.Join(t.TempDir(), "ran"))
	for path, body := range map[string]string{
		"db/helper_test.go": `package db
import test "testing"
func prepareStore(subject *test.T) int { return 12 }
`,
		"db/db_test.go": `package db
import ("os"; "testing"; clock "time")
func setupDB(t *testing.T){clock.Sleep(2*clock.Millisecond)}
func TestOne(t *testing.T) {
 if err:=os.Mkdir(os.Getenv("ONCE"),0700);err!=nil { t.Fatal("replayed package twice",err) }
 setupDB(t); x:=prepareStore(t); if x!=12{t.Fatal(x)}
}
func TestTwo(t *testing.T) {
 switch os.Getenv("MODE"){
 case "skip": t.Skip("unavailable")
 case "fail": t.Fatal("failure")
 case "miss": return
 case "collision": t.Attr("autopus.setup", "setupDB 24h")
 }
 setupDB(t); prepareStore(t); setupDB(t)
}
func TestTwoExtra(t *testing.T) { t.Fatal("wrong test filter") }
`,
	} {
		require.NoError(t, harnessfb.WriteFile(dir, path, []byte(body)))
	}
	cmd := exec.Command("git", "add", "db")
	cmd.Dir = dir
	require.NoError(t, cmd.Run())
	r := TimingReport{Tests: []TestDuration{{replayPkg, "TestOne", "pass", 42}, {replayPkg, "TestTwo", "pass", 43}},
		Setup: []SetupTiming{{Package: replayPkg, Name: "explicit", Evidence: "measured", Seconds: 10}}}
	r.FindSetup(dir)
	require.Len(t, r.Candidates, 2)
	return dir, r
}

func TestMeasureSetupOverlay(t *testing.T) {
	dir, r := setupReplayFixture(t)
	tests := slices.Clone(r.Tests)
	require.NoError(t, r.MeasureSetup(t.Context(), dir))
	require.Equal(t, tests, r.Tests)
	require.Len(t, r.Setup, 3, "replay did not measure both helpers")
	require.DirExists(t, os.Getenv("ONCE"))
	groups := map[string]SetupTiming{}
	for _, row := range r.Setup {
		groups[row.Name] = row
	}
	require.Equal(t, "measured", groups["explicit"].Evidence)
	require.Equal(t, 2, groups["prepareStore"].Calls)
	db := groups["setupDB"]
	require.Equal(t, "measured_replay", db.Evidence)
	require.Equal(t, 3, db.Calls)
	require.Equal(t, []string{"TestOne", "TestTwo"}, db.Tests)
	require.GreaterOrEqual(t, db.Seconds, 0.006)
	require.Less(t, db.Seconds, 42.0)
	require.Empty(t, r.Candidates)
	r.FindSetup(dir)
	require.Empty(t, r.Candidates, "a measured helper must not reappear")
	cmd := exec.Command("git", "diff", "--exit-code")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)
}

func TestMeasureSetupRejectsIncompleteReplay(t *testing.T) {
	for _, mode := range []string{"fail", "skip", "miss", "collision", "filter", "ambiguous", "pattern", "outside", "broad"} {
		t.Run(mode, func(t *testing.T) {
			dir, r := setupReplayFixture(t)
			t.Setenv("MODE", mode)
			switch mode {
			case "filter":
				t.Setenv("GOFLAGS", "-skip=TestOne")
			case "ambiguous":
				require.NoError(t, harnessfb.WriteFile(dir, "db/external_test.go", []byte("package db_test\nimport \"testing\"\nfunc setupDB(t *testing.T){}\n")))
			case "pattern":
				r.Candidates[0].Tests[0] = "Test.*"
			case "outside":
				r.Candidates[0].Package = "example.com/ci/../db"
			case "broad":
				r.Candidates[0].Package = "example.com/ci/..."
			}
			require.Error(t, r.MeasureSetup(t.Context(), dir))
			require.Len(t, r.Setup, 1)
			require.Len(t, r.Candidates, 2)
			if slices.Contains([]string{"ambiguous", "pattern", "outside", "broad", "filter"}, mode) {
				_, err := os.Stat(os.Getenv("ONCE"))
				require.ErrorIs(t, err, os.ErrNotExist)
			}
		})
	}
}

func TestMeasureSetupRefusesLinkedSources(t *testing.T) {
	dir, r := setupReplayFixture(t)
	for _, linked := range []string{"db", "db/db_test.go"} {
		root := t.TempDir()
		require.NoError(t, harnessfb.WriteFile(root, "go.mod", []byte("module example.com/ci\n\ngo 1.26\n")))
		if linked != "db" {
			data, err := harnessfb.ReadFile(dir, "db/helper_test.go")
			require.NoError(t, err)
			require.NoError(t, harnessfb.WriteFile(root, "db/helper_test.go", data))
		}
		require.NoError(t, os.Symlink(filepath.Join(dir, linked), filepath.Join(root, linked)))
		require.Error(t, r.MeasureSetup(t.Context(), root))
		require.Len(t, r.Candidates, 2)
	}
}
