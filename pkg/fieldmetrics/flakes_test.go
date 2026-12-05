package fieldmetrics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// AC-16, AC-19: a test with two flakes is listed with its first and last
// sighting; one with a single flake is not; the same CI attempt scanned
// twice counts once. The ledger is the event log in the git directory.
func TestFlakes_ListsRepeatsOnly(t *testing.T) {
	git := t.TempDir()
	x := "example.com/m/pkg/debt.TestLists_LongBraceLineIsLinear"
	require.NoError(t, Record(git,
		FlakeEvent(t0, x, "4aff543", FlakeCI, "46649701076/1", "ci run 46649701076 attempt 1", 1.03),
		FlakeEvent(t0.Add(time.Hour), "example.com/m/pkg/y.TestY", "abc", FlakeLocal, "1", "", 0.2)))
	require.NoError(t, Record(git,
		FlakeEvent(t0.Add(time.Minute), x, "4aff543", FlakeCI, "46649701076/1", "ci run 46649701076 attempt 1", 1.03),
		FlakeEvent(t0.Add(48*time.Hour), x, "0cd2b4a", FlakeLocal, "2", "go test on HEAD", 1.2)))
	got := Flakes(Load(git), time.Time{}, MinFlakes)
	require.Len(t, got, 1)
	f := got[0]
	assert.Equal(t, x, f.Test)
	assert.Equal(t, 2, f.Count)
	assert.Equal(t, []string{"4aff543", "0cd2b4a"}, f.Commits)
	assert.Equal(t, []string{FlakeCI, FlakeLocal}, f.Sources)
	assert.InDelta(t, 1.2, f.MaxSeconds, 1e-9)
	assert.True(t, f.Last.After(f.First))
	assert.Equal(t, "go test on HEAD", f.LastRef)

	all := Flakes(Load(git), time.Time{}, 1)
	assert.Len(t, all, 2, "with a minimum of one, the single flake is listed too")
	s := Summarize(Load(git), time.Time{}, 0, 0)
	assert.Equal(t, got, s.Flakes, "the metrics list the same flakes")
	assert.Empty(t, Flakes(Load(git), t0.Add(24*time.Hour), MinFlakes), "--since drops older sightings")
}
