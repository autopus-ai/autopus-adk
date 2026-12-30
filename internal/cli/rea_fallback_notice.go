package cli

import (
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

// reaFallbackLine is the Form Text line of one REA analysis-rung fallback
// (SPEC-REA-001): Korean for "ko", English otherwise. The OMP wording is the
// SPEC's; the Codex one names its catalog the same way.
func reaFallbackLine(fact adapter.ReaFallback, lang string) string {
	agent, requested := terminalSafe(fact.Agent), terminalSafe(fact.Requested)
	switch {
	case fact.Catalog == "OMP" && lang == "ko":
		return fmt.Sprintf("%s: %s이 OMP catalog에 없어 세션 모델을 씁니다", agent, requested)
	case fact.Catalog == "OMP":
		return fmt.Sprintf("%s: %s not in catalog → session model", agent, requested)
	case lang == "ko":
		return fmt.Sprintf("%s: %s이 %s catalog에 없어 세션 모델을 씁니다", agent, requested, terminalSafe(fact.Catalog))
	default:
		return fmt.Sprintf("%s: %s not in %s catalog → session model", agent, requested, terminalSafe(fact.Catalog))
	}
}

// reaFallbackNotice prints a distinct fallback once across preview and apply.
// It writes to stderr so JSON on stdout stays parseable.
type reaFallbackNotice struct {
	mu   sync.Mutex
	out  io.Writer
	lang string
	seen map[adapter.ReaFallback]bool
}

func (n *reaFallbackNotice) report(fact adapter.ReaFallback) {
	if n.claim(fact) {
		_, _ = fmt.Fprintln(n.out, "  "+reaFallbackLine(fact, n.lang))
	}
}

// claim marks fact as printed for the run, the same platform, agent, and
// candidate key report dedupes on, and reports whether it was new.
func (n *reaFallbackNotice) claim(fact adapter.ReaFallback) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.seen[fact] {
		return false
	}
	n.seen[fact] = true
	return true
}

// withReaFallbackNotice installs a command-scoped adapter sink.
func withReaFallbackNotice(ctx context.Context, cmd *cobra.Command) context.Context {
	notice := &reaFallbackNotice{out: cmd.ErrOrStderr(), lang: composeLanguage(), seen: map[adapter.ReaFallback]bool{}}
	return adapter.WithReaFallbackSink(ctx, notice.report)
}
