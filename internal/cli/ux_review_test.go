package cli

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

func TestUXServeWaitReturnsRecordedDecisionWithoutAnotherPrompt(t *testing.T) {
	dir := newUXRepo(t, "")
	_, err := runUX(t, dir, "", "start", "checkout", "--flow", "guest", "--screen", "app/checkout/**")
	require.NoError(t, err)
	require.NoError(t, harnessfb.WriteFile(dir, ".autopus/ux/checkout/proto/index.html", []byte("<p>pay</p>")))
	out, err := runUX(t, dir, "", "start", "checkout", "--choice", "A panel + B list")
	require.NoError(t, err)
	assert.Contains(t, out, "prototype")
	assert.Contains(t, out, "A panel + B list")
	old := uxStdinIsTerminal
	t.Cleanup(func() { uxStdinIsTerminal = old })
	uxStdinIsTerminal = func() bool { return true }
	_, err = runUX(t, dir, "yes\n", "approve", "checkout")
	require.NoError(t, err)
	out, err = runUX(t, dir, "", "serve", "checkout", "--wait", "--timeout", "500ms")
	require.NoError(t, err)
	assert.Contains(t, out, "approved")
	assert.Contains(t, out, "A panel + B list")
	out, err = runUX(t, dir, "", "start", "checkout", "--choice", "B only")
	require.NoError(t, err)
	assert.Contains(t, out, "approval-stale")
	out, err = runUX(t, dir, "", "serve", "checkout", "--wait", "--timeout", "50ms")
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Contains(t, out, "http://127.0.0.1:")
	assert.Contains(t, out, "B only")
}

func TestUXRefsKeepObservedUIInOriginalScope(t *testing.T) {
	dir := newUXRepo(t, "")
	ux := func(args ...string) string {
		t.Helper()
		out, err := runUX(t, dir, "", args...)
		require.NoError(t, err)
		return out
	}
	ux("start", "team", "--flow", "Team settings", "--screen", "members/**")
	ux("refs", "team", "--url", "https://example.org/team", "--kind", "product", "--observed", "Pending invite", "--pattern", "Badge", "--why", "Clarity", "--adaptation", "Use existing tag")
	assert.Contains(t, ux("status", "team"), "members/**: observed")
	ux("start", "team", "--screen", "billing/**")
	assert.Contains(t, ux("status", "team"), "billing/**: missing")
	ux("start", "team", "--screen", "members/**", "--screen", "billing/**")
	ux("refs", "team", "--screen", "members/**", "--screen", "billing/**", "--url", "https://example.org/guide", "--pattern", "Badge", "--why", "Clarity")
	out := ux("status", "team")
	assert.Contains(t, out, "members/**: observed")
	assert.Contains(t, out, "billing/**: text-only")
}
