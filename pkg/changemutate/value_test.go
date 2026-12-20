package changemutate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const valueSource = `package m
func Left(a int) int { return a }
func Right(a int) int { return a }
`

const valueTests = `package m
import "testing"
func TestLeft(t *testing.T) {
	t.Run("sample", func(t *testing.T) { if Left(3) != 3 { t.Fatal("left") } })
}
func TestSame(t *testing.T) { if Left(4) != 4 { t.Fatal("left") } }
func TestRight(t *testing.T) { if Right(5) != 5 { t.Fatal("right") } }
func TestSmoke(t *testing.T) { _ = Left(7) }
`

func TestCheck_TestValueUsesEveryTopLevelTest(t *testing.T) {
	dir := gitRepo(t, nil)
	write(t, dir, map[string]string{"m.go": valueSource, "m_test.go": valueTests})
	r := checkWith(t, Options{Root: dir, TestValue: true})
	require.NotNil(t, r.TestValue)
	require.True(t, r.TestValue.Complete, r.Text())
	assert.Equal(t, 2, r.Killed)
	rows := map[string]TestEvidence{}
	for _, test := range r.TestValue.Tests {
		rows[test.Test] = test
	}
	left := rows["example.com/m.TestLeft"]
	assert.Equal(t, []int{1}, left.Detected)
	assert.Equal(t, []int{2}, left.Missed)
	assert.Equal(t, []string{"example.com/m.TestSame"}, left.OverlapWith)
	assert.Empty(t, left.Unique)
	assert.Equal(t, []int{1}, rows["example.com/m.TestSame"].Detected)
	assert.Equal(t, []int{2}, rows["example.com/m.TestRight"].Unique)
	assert.Equal(t, []int{1, 2}, rows["example.com/m.TestSmoke"].Missed)
	assert.Empty(t, rows["example.com/m.TestSmoke"].OverlapWith)
	assert.Contains(t, r.Text(), "m.go:3")
	assert.Contains(t, r.Text(), "example.com/m.TestRight")
}

func TestCheck_TestValueRejectsIncompleteOverlapAndBaselineFailures(t *testing.T) {
	dir := gitRepo(t, nil)
	write(t, dir, map[string]string{"m.go": valueSource, "m_test.go": valueTests})
	r := checkWith(t, Options{Root: dir, TestValue: true, Max: 1})
	require.NotNil(t, r.TestValue)
	require.Positive(t, r.Capped)
	assert.False(t, r.TestValue.Complete)
	require.NotEmpty(t, r.TestValue.Tests)
	for _, test := range r.TestValue.Tests {
		assert.Empty(t, test.OverlapWith)
	}
	write(t, dir, map[string]string{"m_test.go": strings.Replace(valueTests, "Left(4) != 4", "Left(4) != 9", 1)})
	r = checkWith(t, Options{Root: dir, TestValue: true})
	require.NotNil(t, r.TestValue)
	assert.Equal(t, StatusUnavailable, r.Status)
	var baselineFailures []string
	for _, test := range r.TestValue.Tests {
		if test.Baseline == "fail" {
			baselineFailures = append(baselineFailures, test.Test)
		}
		assert.Empty(t, test.Detected)
	}
	assert.Equal(t, []string{"example.com/m.TestSame"}, baselineFailures)
}

func TestCheck_TestValueSeparatesPackagesAndWithholdsPartialJudgments(t *testing.T) {
	dir := gitRepo(t, nil)
	write(t, dir, map[string]string{
		"m.go": "package m\nfunc Left(a int) int { return a }\n",
		"left_test.go": `package m
import "testing"
func TestSame(t *testing.T) { if Left(4)!=4 { t.Fatal("left") } }
`,
		"other/other_test.go": `package other
import (
	"testing"
	"example.com/m"
)
func TestSame(t *testing.T) { if m.Left(4)==0 { t.Skip("only normal input") } }
`,
	})
	r := checkWith(t, Options{Root: dir, TestValue: true})
	require.NotNil(t, r.TestValue)
	assert.False(t, r.TestValue.Complete)
	require.Len(t, r.TestValue.Tests, 2, r.Text())
	first, other := r.TestValue.Tests[0], r.TestValue.Tests[1]
	assert.Equal(t, "example.com/m.TestSame", first.Test)
	assert.Equal(t, "example.com/m/other.TestSame", other.Test)
	assert.Contains(t, first.Detected, 1)
	assert.Empty(t, first.Unique)
	assert.Contains(t, other.Unjudged, 1)
	assert.Empty(t, other.Missed)
}
