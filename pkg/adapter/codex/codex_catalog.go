package codex

import "github.com/insajin/autopus-adk/pkg/config"

// Templates only need the project configuration and the CLI version used
// for concurrency. Model choice belongs to the session invoking the role.
type codexRenderContext struct {
	*config.HarnessConfig
	adapter *Adapter
}

func (a *Adapter) codexRenderData(cfg *config.HarnessConfig) any {
	return codexRenderContext{HarnessConfig: cfg, adapter: a}
}
