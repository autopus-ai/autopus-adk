package debt

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCircular_TSOnlyVisitsCalls(t *testing.T) {
	source := strings.Repeat("item items testing iterator test + it; ", 10000) + "it('x',fn); test.each(table)('y',fn)"
	assert.Equal(t, []string{"it(", "test.each("}, tsTestCall.FindAllString(source, -1))
}

func TestCircular_SkipSupportModules(t *testing.T) {
	files := map[string]string{"src/codes.ts": tsProduct, "src/codes.test.ts": tsTests}
	for _, name := range []string{"codes.test-helper", "codes.test-support", "codes-fixture"} {
		files["src/"+name+".ts"] = tsProduct
		files["src/"+name+".test.ts"] = strings.ReplaceAll(tsTests, "./codes", "./"+name)
	}
	assert.ElementsMatch(t, []string{"src/codes.test.ts:5", "src/codes.test.ts:10"}, lintItems(t, lintRepo(t, files), KindCircular))
}

func TestCircular_FieldKeysAreNotReads(t *testing.T) {
	const product = `package plan
var Phases = []string{"build"}
type Plan struct{ Phases []string }
func Build() Plan { return Plan{Phases: []string{"build"}} }
func Copy() Plan { return Plan{Phases: Phases} }`
	const tests = `package plan
import "testing"
func TestBuild(t *testing.T) { if Build().Phases[0] != Phases[0] { t.Fatal() } }
func TestCopy(t *testing.T) { if Copy().Phases[0] != Phases[0] { t.Fatal() } }`
	assert.Equal(t, []string{"plan_test.go:4"}, lintItems(t, lintRepo(t, map[string]string{"plan.go": product, "plan_test.go": tests}), KindCircular))
}

func TestCircular_RustPins(t *testing.T) {
	root := mirrorProject(t)
	write(t, root, "src/lib.rs", rustCircular)
	scan := func() []Item {
		items, err := Scan(context.Background(), root, 300)
		require.NoError(t, err)
		return items
	}
	mirrors := kindItems(scan(), KindMirror)
	require.Len(t, mirrors, 2)
	write(t, root, FalsePositivesPath, fpRow(mirrors[0], "pinned-by: every_code_is_known")+fpRow(mirrors[1], "pinned-by: literal_codes_are_known"))
	got := scan()
	assert.Empty(t, declItems(got))
	circ := kindItems(got, KindCircular)
	require.Len(t, circ, 2)
	assert.Contains(t, circ[0].Text, FalsePositivesPath+":1")
	assert.NotContains(t, circ[0].Text, FalsePositivesPath+":2")
}
