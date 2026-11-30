package opencode

import (
	"path/filepath"
	"strings"

	contentfs "github.com/insajin/autopus-adk/content"
	"github.com/insajin/autopus-adk/pkg/adapter"
	pkgcontent "github.com/insajin/autopus-adk/pkg/content"
	"github.com/insajin/autopus-adk/pkg/rulecond"
)

const openCodeDeferredToolsRule = `# OpenCode Deferred Tool Compatibility

Use only tools exposed by the current OpenCode runtime. If a requested tool is
absent, stop that route with an unsupported-tool diagnostic. Persistent Claude
team lifecycle is unavailable here; use the ordinary OpenCode task pipeline.
`

func (a *Adapter) prepareRuleMappings() ([]adapter.FileMapping, error) {
	return pkgcontent.EmbeddedRuleMappings(func(name string, data []byte) (string, error) {
		if name == "deferred-tools.md" {
			return openCodeDeferredToolsRule, nil
		}
		return pkgcontent.ReplacePlatformReferences(string(data), "opencode"), nil
	}, func(name string) string {
		return filepath.Join(".opencode", "rules", "autopus", name)
	})
}

// managedRulePaths splits the embedded rules into the instructions OpenCode
// loads every session and the ones it must not. A skill-scoped rule is loaded
// only by the skill that references it, and on V2 a rule the hook plugin
// delivers on a shell match leaves the baseline (pluginDeliversRule).
func managedRulePaths(v2 bool) (active, deferred []string, err error) {
	entries, err := contentfs.FS.ReadDir("rules")
	if err != nil {
		return nil, nil, err
	}
	active = make([]string, 0, len(entries))
	deferred = make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		raw, readErr := contentfs.FS.ReadFile("rules/" + entry.Name())
		if readErr != nil {
			return nil, nil, readErr
		}
		rule, parseErr := rulecond.ParseRule(entry.Name(), raw)
		if parseErr != nil {
			return nil, nil, parseErr
		}
		path := toSlash(filepath.Join(".opencode", "rules", "autopus", entry.Name()))
		if rulecond.Classify(rule) == rulecond.ClassSkillScoped || (v2 && pluginDeliversRule(rule)) {
			deferred = append(deferred, path)
		} else {
			active = append(active, path)
		}
	}
	return active, deferred, nil
}
