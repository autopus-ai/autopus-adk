package changemutate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const originalChecks = `package m
import "testing"
var alreadyRan bool
func TestExisting(t *testing.T) { alreadyRan = true; if Left(3) != 3 { t.Fatal("left") } }
`

func TestCompareExistingClassifiesMovedTests(t *testing.T) {
	dir := gitRepo(t, map[string]string{"m_test.go": originalChecks})
	git(t, dir, "mv", "m_test.go", "renamed_test.go")
	names, err := testOrigins(t.Context(), dir, "HEAD", []string{"renamed_test.go"})
	require.NoError(t, err)
	require.Equal(t, "existing", names["TestExisting"])
	write(t, dir, map[string]string{"renamed_test.go": strings.Replace(originalChecks, "TestExisting", "TestRenamed", 1)})
	_, err = testOrigins(t.Context(), dir, "HEAD", []string{"renamed_test.go"})
	require.ErrorContains(t, err, "ambiguous")
}

func TestCompareExistingUsesBaseAndIndependentGroups(t *testing.T) {
	const edited = "package m\nimport \"testing\"\nfunc TestEdited(t *testing.T) { if Left(2)!=2 { t.Fatal(2) } }\n"
	dir := gitRepo(t, map[string]string{"old_test.go": originalChecks, "mixed_test.go": edited})
	write(t, dir, map[string]string{
		"m.go": valueSource,
		"mixed_test.go": strings.ReplaceAll(edited, "2", "5") + `
func TestTwin(t *testing.T) {
	if alreadyRan { t.Fatal("new and existing tests shared a process") }
	if Left(7)!=7 { t.Fatal("left") }
}
func TestExtra(t *testing.T) { if Left(4)+Right(6)!=10 { t.Fatal("both") } }
func TestSmoke(t *testing.T) { _=Left(5) }
`})
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-qm", "feature")
	o := Options{Root: dir, Base: "HEAD^", CompareExisting: true}
	r := checkWith(t, o)
	require.NotNil(t, r.TestValue, r.Text())
	require.True(t, r.TestValue.Complete, r.Text())
	require.Equal(t, 2, r.Killed)
	rows := map[string]TestEvidence{}
	for _, row := range r.TestValue.Tests {
		rows[row.Test] = row
	}
	require.True(t, rows["example.com/m.TestTwin"].ReviewCandidate, r.Text())
	require.Equal(t, []string{"example.com/m"}, r.TestValue.Packages)
	require.Equal(t, "existing", rows["example.com/m.TestExisting"].Origin)
	require.Equal(t, "edited", rows["example.com/m.TestEdited"].Origin)
	require.Equal(t, "new", rows["example.com/m.TestTwin"].Origin)
	require.Contains(t, r.Text(), "review candidate")
	require.Equal(t, []int{2}, rows["example.com/m.TestExtra"].Additional)
	require.False(t, rows["example.com/m.TestExtra"].ReviewCandidate)
	require.False(t, rows["example.com/m.TestSmoke"].ReviewCandidate)
	o.Max = 1
	r = checkWith(t, o)
	require.Positive(t, r.Capped)
	require.False(t, r.TestValue.Complete)
	for _, row := range r.TestValue.Tests {
		require.False(t, row.ReviewCandidate)
	}
}

func TestCompareExistingRefusesUnreliableEvidence(t *testing.T) {
	for name, body := range map[string]string{
		"baseline failure": "t.Fatal(42)",
		"skipped":          "t.Skip()",
		"mutant skip":      "if Left(2)==0 { t.Skip() }",
		"pass":             "if Left(2)!=2 { t.Fatal(2) }",
	} {
		t.Run(name, func(t *testing.T) {
			dir := gitRepo(t, map[string]string{"old_test.go": originalChecks})
			write(t, dir, map[string]string{"m.go": valueSource, "new_test.go": `package m
import "testing"
func TestNew(t *testing.T) { if Left(2)!=2 { t.Fatal(2) } }
func TestControl(t *testing.T) { ` + body + ` }
`})
			r := checkWith(t, Options{Root: dir, CompareExisting: true})
			require.NotNil(t, r.TestValue, r.Text())
			require.Equal(t, name == "pass", r.TestValue.Complete, r.Text())
			for _, row := range r.TestValue.Tests {
				if row.Test == "example.com/m.TestNew" {
					require.Equal(t, name == "pass", row.ReviewCandidate, r.Text())
					if name == "mutant skip" {
						require.Equal(t, []int{1}, r.TestValue.Undetermined, r.Text())
						require.Equal(t, []int{1}, row.Unjudged)
						require.Equal(t, []int{2}, row.Missed)
						require.Empty(t, row.Detected)
						require.Zero(t, r.Killed)
						require.Equal(t, 1, r.Survived)
						require.Contains(t, r.Text(), "Undetermined: [1]")
					}
					return
				}
			}
			t.Fatal("missing new test evidence")
		})
	}
}

func TestCompareExistingCrossPackageUnion(t *testing.T) {
	// Go runs TestMain(*T) by name and invokes TestMain(*M) around the suite.
	dir := gitRepo(t, map[string]string{"old_test.go": originalChecks + "func TestMain(m *testing.M) { m.Run() }\n",
		"consumer/old_test.go": `package consumer
import ("testing"; "example.com/m")
func TestMain(t *testing.T) { if m.Right(8)!=8 { t.Fatal("right") } }
`})
	write(t, dir, map[string]string{"m.go": valueSource, "consumer/more_test.go": `package consumer
import ("testing"; "example.com/m")
func TestBoth(t *testing.T) { if m.Left(2)+m.Right(3)!=5 { t.Fatal("both") } }
`})
	r := checkWith(t, Options{Root: dir, CompareExisting: true})
	require.NotNil(t, r.TestValue)
	require.True(t, r.TestValue.Complete, r.Text())
	require.ElementsMatch(t, []string{"example.com/m", "example.com/m/consumer"}, r.TestValue.Packages)
	for _, row := range r.TestValue.Tests {
		if row.Test == "example.com/m/consumer.TestBoth" {
			require.Equal(t, []int{1, 2}, row.Detected)
			require.True(t, row.ReviewCandidate, r.Text())
			return
		}
	}
	t.Fatal("missing comparison for consumer")
}
