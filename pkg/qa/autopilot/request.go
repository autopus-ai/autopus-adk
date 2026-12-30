package autopilot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/qa/agentexec"
	"github.com/insajin/autopus-adk/pkg/qa/intent"
)

// PrepareRequest turns --request into an intent before normal scenario generation.
// Repeated runs keep the original criteria and any answers already recorded.
func PrepareRequest(ctx context.Context, opts Options, request string, runner agentexec.AgentRunner) (string, error) {
	request = strings.TrimSpace(request)
	switch {
	case opts.SpecID != "" || opts.Resume:
		return "", &intent.Error{Code: intent.CodeIDInvalid, Message: "--request cannot be combined with a SPEC-ID or --resume"}
	case request == "":
		return "", &intent.Error{Code: intent.CodeRequestMissing, Message: "--request needs a non-empty request"}
	case len(request) > intent.MaxRequestBytes:
		return "", &intent.Error{Code: intent.CodeRequestTooBig, Message: fmt.Sprintf("--request exceeds %d bytes", intent.MaxRequestBytes)}
	}
	id := intent.DefaultID(request)
	dir := intent.Dir(".", id)
	project := filepath.Clean(opts.ProjectDir)
	files := []string{"request.md", "questions.json", "acceptance.md"}
	exists, err := existingRequest(project, dir, files, request)
	if err != nil {
		return "", err
	}
	if exists {
		return id, nil
	}

	// Generate away from the project. Even a file added while the agent was
	// running must survive publication. Publish acceptance.md last.
	stage, err := os.MkdirTemp("", "autopus-request-*")
	if err != nil {
		return "", err
	}
	// autopus:allow unsafe-write Remove only the private staging directory created above.
	defer func() { _ = os.RemoveAll(stage) }()
	_, err = intent.Run(ctx, intent.Options{
		ProjectDir: stage, Request: request, Target: opts.Agent, Timeout: opts.AgentTimeout, Runner: runner,
	})
	if err != nil {
		return "", err
	}
	for _, name := range files {
		rel := filepath.Join(dir, name)
		data, err := os.ReadFile(filepath.Join(stage, rel))
		if err != nil {
			return "", err
		}
		if err := checklist.CreateFile(project, filepath.ToSlash(rel), data); err != nil {
			return "", err
		}
	}
	return id, nil
}

// The short request hash is an index, not proof the stored request matches.
func existingRequest(project, dir string, files []string, request string) (bool, error) {
	if info, err := os.Lstat(project); err != nil || !info.IsDir() {
		return false, fmt.Errorf("%w: %s", checklist.ErrUnsafePath, project)
	}
	root, err := os.OpenRoot(project)
	if err != nil {
		return false, err
	}
	defer func() { _ = root.Close() }()
	if err := checklist.EnsureDirs(root, filepath.ToSlash(filepath.Dir(dir))); err != nil {
		return false, err
	}
	info, err := root.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.IsDir() {
		return false, fmt.Errorf("%w: %s", checklist.ErrUnsafePath, dir)
	}
	for _, name := range files {
		rel := filepath.Join(dir, name)
		if info, err := root.Lstat(rel); err != nil || !info.Mode().IsRegular() {
			return false, &intent.Error{Code: intent.CodeExists, Message: "incomplete or unsafe intent file: " + rel}
		}
	}
	data, err := root.ReadFile(filepath.Join(dir, "request.md"))
	if err != nil {
		return false, err
	}
	if string(data) != request+"\n" {
		return false, &intent.Error{Code: intent.CodeExists, Message: dir + " belongs to another request"}
	}
	return true, nil
}
