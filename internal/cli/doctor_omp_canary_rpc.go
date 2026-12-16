package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/pkg/pipeline"
)

const canarySelector = "canary/local-probe"

// No project files or credentials are passed to this provider. The only
// accepted request is the next nonce-bound synthetic user turn.
type canaryProvider struct {
	mu       sync.Mutex
	prompt   string
	answer   string
	calls    int
	rejected bool
}

func (p *canaryProvider) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var request struct {
		Model    string
		Messages []struct {
			Role    string
			Content json.RawMessage
		}
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
	if err != nil || r.Method != "POST" || r.URL.RequestURI() != "/v1/chat/completions" ||
		r.Header.Get("Authorization") != "" || r.Header.Get("X-Api-Key") != "" ||
		json.Unmarshal(body, &request) != nil || request.Model != "local-probe" || len(request.Messages) == 0 || p.prompt == "" {
		p.rejected = true
		w.WriteHeader(http.StatusForbidden)
		return
	}
	last := request.Messages[len(request.Messages)-1]
	if last.Role != "user" || !canaryPromptMatches(last.Content, p.prompt) {
		p.rejected = true
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	p.calls++
	p.prompt = ""
	w.Header().Set("Content-Type", "text/event-stream")
	fmt.Fprintf(w, `data: {"id":"chatcmpl-probe","object":"chat.completion.chunk","created":1,"model":"local-probe","choices":[{"index":0,"delta":{"role":"assistant","content":%q}}]}

data: {"id":"chatcmpl-probe","object":"chat.completion.chunk","created":1,"model":"local-probe","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":4096,"completion_tokens":16,"total_tokens":4112}}

data: [DONE]

`, p.answer)
}

func canaryPromptMatches(content json.RawMessage, want string) bool {
	var plain string
	if json.Unmarshal(content, &plain) == nil {
		return plain == want
	}
	var blocks []struct{ Type, Text string }
	if json.Unmarshal(content, &blocks) != nil {
		return false
	}
	for _, b := range blocks {
		if b.Type == "text" && b.Text == want {
			return true
		}
	}
	return false
}

func runOMPCanaryRPC(ctx context.Context, backend pipelineOMPBackendConfig, version string, policy WorkflowContextEffectivePolicy) (result WorkflowContextRuntimeReceipt, resultErr error) {
	base, err := os.MkdirTemp("", "autopus-omp-canary-")
	if err != nil {
		return result, err
	}
	// autopus:allow unsafe-write Only the private directory created above is removed.
	defer func() { resultErr = errors.Join(resultErr, os.RemoveAll(base)) }()
	backend.ProjectDir = filepath.Join(base, "project")
	backend.RuntimeBase = base
	backend.MaxTime = 60 * time.Second
	backend.ModelContextWindow = 128000
	backend.PhaseModels = map[pipeline.PhaseID]string{pipeline.PhasePlan: canarySelector}
	if err := os.Mkdir(backend.ProjectDir, 0700); err != nil {
		return result, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return result, err
	}
	provider := &canaryProvider{}
	server := &http.Server{Handler: provider, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	defer func() {
		resultErr = errors.Join(resultErr, server.Close())
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			resultErr = errors.Join(resultErr, err)
		}
	}()
	nonce, err := newWorkflowContextRunNonceHash()
	if err != nil {
		return result, err
	}
	binding := WorkflowContextBridgeBinding{
		SchemaVersion: workflowContextBridgeSchemaVersion, NonceHash: nonce,
		BindingHash: workflowContextRuntimeHash("binding:" + nonce), OptionsHash: canaryOptionsDigest(backend.executableID, policy),
		SessionHash: workflowContextRuntimeHash("session:" + nonce),
	}
	active := pipelineOMPActiveProcessConfig{backend: backend, binding: binding, localCanary: true,
		endpoint: "http://" + listener.Addr().String(), candidate: pipelineOMPManagedActiveCandidate{Provider: "canary", Model: "local-probe"}}
	process, err := startPipelineOMPActiveProcess(ctx, active)
	if err != nil {
		return result, err
	}
	defer func() { resultErr = errors.Join(resultErr, process.Close()) }()
	overlay := workflowContextProductOverlayBody(false, workflowContextProductOverlayMethodOrder)
	hash := workflowContextProductOverlayHash(overlay)
	overlayPath := filepath.Join(process.runtimeRoot, "context-product.yml")
	if err := verifyWorkflowContextProductOverlay(overlayPath, overlay, hash); err != nil {
		return result, err
	}
	protocol := newPipelineOMPRPCProtocol(process)
	protocol.declaredContextWindow = backend.ModelContextWindow
	session, err := protocol.initializeManaged(ctx, canarySelector)
	if err != nil {
		return result, err
	}
	evidence, err := provider.exercise(ctx, protocol, binding, session)
	if err != nil {
		return result, err
	}
	if err := verifyWorkflowContextProductOverlay(overlayPath, overlay, hash); err != nil {
		return result, err
	}
	if err := process.Close(); err != nil {
		return result, err
	}
	if _, err := os.Lstat(process.runtimeRoot); !os.IsNotExist(err) {
		return result, errors.New("OMP runtime cleanup unproved")
	}
	provider.mu.Lock()
	defer provider.mu.Unlock()
	if provider.rejected || provider.calls != evidence.Sequence {
		return result, errors.New("unexpected OMP provider activity")
	}
	return canaryReceipt(version, policy, binding, hash, evidence), nil
}

func (p *canaryProvider) exercise(ctx context.Context, protocol *pipelineOMPRPCProtocol, binding WorkflowContextBridgeBinding, session string) (pipelineOMPActiveCallReceipt, error) {
	var empty pipelineOMPActiveCallReceipt
	canonical := "Autopus local context check " + binding.NonceHash
	for turn := 1; turn <= 12; turn++ {
		prompt := fmt.Sprintf("%s turn %d", canonical, turn)
		if turn <= 9 {
			prompt += " " + strings.Repeat("Synthetic completed history for local compaction. ", 256)
		}
		answer := workflowContextRuntimeHash(prompt)
		// Only arm the local endpoint when the managed protocol admits this turn.
		prepare := func() (string, error) {
			p.mu.Lock()
			defer p.mu.Unlock()
			if p.rejected || p.calls != turn-1 || p.prompt != "" {
				return "", errors.New("OMP admission order mismatch")
			}
			p.prompt, p.answer = prompt, answer
			return prompt, nil
		}
		output, e, err := protocol.executeManaged(ctx, canarySelector, binding, session, turn > 9, prepare)
		if err != nil {
			return empty, fmt.Errorf("OMP canary turn %d: %w", turn, err)
		}
		if output != answer || !e.SameProcess || !e.SameSession || !e.TerminalIdle || e.SessionID != session {
			return empty, errors.New("OMP canary response mismatch")
		}
		if e.CompactionCycles == 1 && e.PreCompactionACKs == 1 && e.PostCompactionACKs == 1 && e.CanonicalReadmissions == 1 && e.EphemeralReadmissions == 1 {
			e.Sequence = turn
			return e, nil
		}
	}
	return empty, errors.New("OMP did not complete a verified compaction")
}

func canaryReceipt(version string, policy WorkflowContextEffectivePolicy, b WorkflowContextBridgeBinding, overlay string, e pipelineOMPActiveCallReceipt) WorkflowContextRuntimeReceipt {
	r := newWorkflowContextRuntimeReceipt(WorkflowContextRuntimeRequest{Policy: policy, RootClass: policy.RuntimeRootPolicy})
	r.TaskID, r.SpecID, r.Phase, r.SessionID = installedCanaryTask, "OMP", "canary", b.SessionHash[7:]
	r.BindingHash = b.BindingHash
	r.SnapshotHash = workflowContextRuntimeHash("Autopus local context check " + b.NonceHash)
	r.PromptManifestHash = workflowContextRuntimeHash(fmt.Sprintf("Autopus local context check %s turn %d", b.NonceHash, e.Sequence))
	r.Outcome, r.ExactMatch = WorkflowContextOutcomeAdmitted, true
	r.Mode.PreviousHistoryMode = config.OMPContextHistoryOff
	r.Mode.EffectiveHistoryMode = policy.HistoryMode
	r.Mode.OverlayHash, r.Mode.ReadbackHash = overlay, overlay
	r.PhaseSequence = []string{"checkpointed", "compacted", "rehydrated", "admitted"}
	r.Cleanup = WorkflowContextCleanupReceipt{Attempted: true, Verified: true, Reason: "verified"}
	r.Lifecycle = WorkflowContextLifecycleReceipt{RequiredCompactionCycles: 1, PreCompactionACKs: e.PreCompactionACKs, PostCompactionACKs: e.PostCompactionACKs, CanonicalReadmissions: e.CanonicalReadmissions, EphemeralReadmissions: e.EphemeralReadmissions, ProviderTurns: e.Sequence, SameProcess: e.SameProcess, SameSession: e.SameSession, ProviderObserved: true}
	r.Capabilities = WorkflowContextCapabilities{Version: version, ExecutableIdentity: true, SettingsSchema: true, OverlayReadback: true, PreCompactionEvent: true, PostCompactionEvent: true, CanonicalInjection: true, AdmissionBlocking: true, NoSession: true, IsolatedTaskRoot: true, CleanupReadback: true, AuthNoneLoopback: true, ProbeSource: installedCanaryTask, CheckedAt: time.Now().UTC()}
	return r
}
