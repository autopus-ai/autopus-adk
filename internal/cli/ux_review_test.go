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
