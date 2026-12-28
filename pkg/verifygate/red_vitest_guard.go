package verifygate

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Vitest's JSON reporter omits unhandled rejections. An assertion and a
// global error can therefore look identical to an assertion alone. Require
// a separate end-of-run witness from the same invocation. The random name
// is scoped to this replay, and no test or error content crosses the channel.
type vitestGuard struct {
	module, report string
	marker         []byte
}

func newVitestGuard(root string) (vitestGuard, error) {
	dir, err := os.MkdirTemp(root, ".auto-vitest-")
	if err != nil {
		return vitestGuard{}, err
	}
	base := filepath.Base(dir)
	g := vitestGuard{module: filepath.Join(dir, "guard.mjs"), report: filepath.Join(dir, "report.json"), marker: []byte("\n" + base + ":complete\n")}
	js := fmt.Sprintf(`export default class ReplayGuard {
  onTestRunEnd(modules, errors, reason) {
    if (modules.length && Array.isArray(errors) && errors.length === 0 &&
        (reason === 'passed' || reason === 'failed')) process.stdout.write(%q)
  }
}`, g.marker)
	return g, harnessfb.WriteFile(root, base+"/guard.mjs", []byte(js))
}

func (g vitestGuard) clean(output []byte) bool {
	return bytes.Count(output, g.marker) == 1
}
