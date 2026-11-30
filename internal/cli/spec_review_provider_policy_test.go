package cli

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/orchestra"
)

type issue59ReviewBackend struct {
	mu        sync.Mutex
	name      string
	responses []orchestra.ProviderResponse
	requests  []orchestra.ProviderRequest
	err       error
}

func (b *issue59ReviewBackend) Execute(_ context.Context, req orchestra.ProviderRequest) (*orchestra.ProviderResponse, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.requests = append(b.requests, req)
	index := len(b.requests) - 1
	if index >= len(b.responses) {
		index = len(b.responses) - 1
	}
	if index < 0 {
		return nil, b.err
	}
	response := b.responses[index]
	response.Provider = req.Provider
	return &response, b.err
}

func (b *issue59ReviewBackend) Name() string { return b.name }

func (b *issue59ReviewBackend) requestCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.requests)
}

func TestExecuteStructuredSpecReviewProvider_CodexExecKeepsPrimaryPane(t *testing.T) {
	pane := &issue59ReviewBackend{
		name:      "pane",
		responses: []orchestra.ProviderResponse{{Output: `{"verdict":"PASS","summary":"ok","findings":[]}`}},
	}

	outcome := structuredSpecReviewRun{
		cfg:            orchestra.OrchestraConfig{TimeoutSeconds: 90, Prompt: "review"},
		backend:        pane,
		parser:         &orchestra.OutputParser{},
		schemaPath:     "schema.json",
		embeddedSchema: "{}",
		mode:           "parallel",
	}.executeProvider(context.Background(), orchestra.ProviderConfig{Name: "codex", Binary: "codex", Args: []string{"", "exec"}})

	require.Nil(t, outcome.failed)
	assert.Equal(t, "pane", outcome.resp.ExecutedBackend)
	assert.Equal(t, 1, pane.requestCount())
}

func TestExecuteStructuredSpecReviewProvider_CodexRepromptKeepsPrimaryPane(t *testing.T) {
	pane := &issue59ReviewBackend{
		name: "pane",
		responses: []orchestra.ProviderResponse{
			{Output: "not json"},
			{Output: `{"verdict":"PASS","summary":"ok","findings":[]}`},
		},
	}
	outcome := structuredSpecReviewRun{
		cfg:            orchestra.OrchestraConfig{TimeoutSeconds: 90, Prompt: "review"},
		backend:        pane,
		parser:         &orchestra.OutputParser{},
		schemaPath:     "schema.json",
		embeddedSchema: `{"type":"object"}`,
		mode:           "parallel",
	}.executeProvider(context.Background(), orchestra.ProviderConfig{
		Name:       "codex",
		Binary:     "codex",
		Args:       []string{"", "exec", "--json"},
		SchemaFlag: "--output-schema",
	})

	require.Nil(t, outcome.failed)
	assert.Equal(t, "pane", outcome.resp.ExecutedBackend)
	require.Equal(t, 2, pane.requestCount(), "initial request and reprompt must use the primary pane backend")
	pane.mu.Lock()
	defer pane.mu.Unlock()
	assert.Contains(t, pane.requests[0].Prompt, "Required JSON schema:")
	assert.Contains(t, pane.requests[1].Prompt, "Required JSON schema:")
}

func TestSpecReviewProviderBackendName_UsesPrimaryBackend(t *testing.T) {
	pane := &issue59ReviewBackend{name: "pane"}
	subprocess := &issue59ReviewBackend{name: "subprocess"}
	tests := []struct {
		name    string
		backend orchestra.ExecutionBackend
		want    string
	}{
		{name: "pane", backend: pane, want: "pane"},
		{name: "explicit subprocess", backend: subprocess, want: "subprocess"},
		{name: "missing", backend: nil, want: "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, specReviewProviderBackendName(tt.backend, orchestra.ProviderConfig{}))
		})
	}
}

// A routed backend names the route a provider resolves to, not the composite
// "base+route" label, so pre-execute outcomes match completed ones.
func TestSpecReviewProviderBackendName_ResolvesRoutedProvider(t *testing.T) {
	t.Parallel()
	routed := orchestra.NewRoutedBackend(
		&issue59ReviewBackend{name: "subprocess"},
		map[string]orchestra.ExecutionBackend{"omp": &issue59ReviewBackend{name: "omp"}},
	)
	assert.Equal(t, "omp", specReviewProviderBackendName(routed, orchestra.ProviderConfig{Backend: "omp"}))
	assert.Equal(t, "subprocess", specReviewProviderBackendName(routed, orchestra.ProviderConfig{}))
	assert.Equal(t, "acp", specReviewProviderBackendName(routed, orchestra.ProviderConfig{Backend: "acp"}))
}

type blockingReviewBackend struct{ name string }

func (b *blockingReviewBackend) Execute(ctx context.Context, _ orchestra.ProviderRequest) (*orchestra.ProviderResponse, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (b *blockingReviewBackend) Name() string { return b.name }

// Parent cancellation stamps every unfinished provider with its own backend:
// the receipt row for an omp provider must say executed_backend=omp even when
// the run was cut off before that backend returned.
func TestRunStructuredSpecReviewProvidersParallel_ParentCancelStampsProviderBackend(t *testing.T) {
	t.Parallel()
	routed := orchestra.NewRoutedBackend(
		&blockingReviewBackend{name: "subprocess"},
		map[string]orchestra.ExecutionBackend{"omp": &blockingReviewBackend{name: "omp"}},
	)
	cfg := orchestra.OrchestraConfig{
		TimeoutSeconds: 60,
		Providers: []orchestra.ProviderConfig{
			{Name: "claude", Backend: "omp", Model: "anthropic/claude-fable-5-1"},
			{Name: "codex", Binary: "codex"},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	outcomes := structuredSpecReviewRun{cfg: cfg, backend: routed, mode: "parallel"}.runProviders(ctx)
	require.Len(t, outcomes, 2)
	require.NotNil(t, outcomes[0].failed)
	assert.Equal(t, "omp", outcomes[0].failed.ExecutedBackend)
	assert.Equal(t, "omp", outcomes[0].resp.ExecutedBackend)
	assert.Equal(t, "timeout", outcomes[0].failed.FailureClass)
	assert.True(t, outcomes[0].resp.TimedOut)
	require.NotNil(t, outcomes[1].failed)
	assert.Equal(t, "subprocess", outcomes[1].failed.ExecutedBackend)
}

func TestExecuteStructuredSpecReviewProvider_UsesSelectedBackendForFailureDiagnostics(t *testing.T) {
	pane := &issue59ReviewBackend{name: "pane", err: errors.New("boom")}

	outcome := structuredSpecReviewRun{
		cfg:            orchestra.OrchestraConfig{TimeoutSeconds: 90, Prompt: "review"},
		backend:        pane,
		parser:         &orchestra.OutputParser{},
		schemaPath:     "schema.json",
		embeddedSchema: "{}",
		mode:           "parallel",
	}.executeProvider(context.Background(), orchestra.ProviderConfig{Name: "codex", Binary: "codex", Args: []string{"exec"}})

	require.NotNil(t, outcome.failed)
	assert.Equal(t, "pane", outcome.failed.CollectionMode)
	assert.Equal(t, "pane", outcome.resp.ExecutedBackend)
	assert.Equal(t, 1, pane.requestCount())
}

func TestApplySpecReviewExecutionTimeout_PreservesDefaultsAndInput(t *testing.T) {
	input := []orchestra.ProviderConfig{
		{Name: "codex", ExecutionTimeout: 420 * time.Second},
		{Name: "claude", ExecutionTimeout: 480 * time.Second},
		{Name: "gemini", ExecutionTimeout: 480 * time.Second},
	}
	wantInput := append([]orchestra.ProviderConfig(nil), input...)

	got := applySpecReviewExecutionTimeout(input, 0)

	assert.Equal(t, wantInput, got)
	assert.Equal(t, wantInput, input)
	assert.NotSame(t, &input[0], &got[0])
}

func TestApplySpecReviewExecutionTimeout_OverridesAllBudgetsWithoutMutation(t *testing.T) {
	input := []orchestra.ProviderConfig{
		{Name: "codex", ExecutionTimeout: 420 * time.Second},
		{Name: "claude", ExecutionTimeout: 480 * time.Second},
		{Name: "gemini", ExecutionTimeout: 480 * time.Second},
	}
	wantInput := append([]orchestra.ProviderConfig(nil), input...)

	got := applySpecReviewExecutionTimeout(input, 90)

	for _, provider := range got {
		assert.Equal(t, 90*time.Second, provider.ExecutionTimeout)
		assert.Equal(t, 180*time.Second, specReviewAttemptTimeoutBudget(provider, 240))
	}
	assert.Equal(t, 240, specReviewWatchdogSeconds(got, 240))
	assert.Equal(t, wantInput, input)
}
