// Package codex implements the Codex platform adapter.
package codex

import (
	"context"
	"fmt"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
	tmpl "github.com/insajin/autopus-adk/pkg/template"
)

const (
	adapterName = "codex"
	cliBinary   = "codex"
	adapterVer  = "1.0.0"
)

// Adapter is the Codex platform adapter.
type Adapter struct {
	root   string
	engine *tmpl.Engine

	codexVersionProbed bool
	codexVersion       string

	pluginBaseVersion *string
}

// Option customizes a Codex adapter.
type Option func(*Adapter)

// WithModelCatalog remains source-compatible with existing evaluation
// drivers. A catalog must not change the generated agent's session model.
func WithModelCatalog(_ []byte) Option { return func(*Adapter) {} }

// WithCLIVersion pins the `codex --version` response instead of probing the
// CLI. An empty version marks the release as probed but unreadable, which is
// how the generation path expresses "namespace chosen from documentation".
func WithCLIVersion(version string) Option {
	return func(a *Adapter) {
		a.codexVersionProbed = true
		a.codexVersion = version
	}
}

// WithPluginBaseVersion pins the generator version the plugin manifest takes
// its semver base from, instead of the version this binary was built with. A
// hermetic evaluation uses it so every build of one source tree produces the
// same surface; the value is normalized exactly like a build version.
func WithPluginBaseVersion(generatorVersion string) Option {
	return func(a *Adapter) {
		a.pluginBaseVersion = &generatorVersion
	}
}

// New creates an adapter rooted at the current directory.
func New() *Adapter {
	return NewWithRoot(".")
}

// NewWithRoot creates an adapter rooted at the specified path.
func NewWithRoot(root string, options ...Option) *Adapter {
	a := &Adapter{root: root, engine: tmpl.New()}
	adapter.ApplyOptions(a, options)
	return a
}

func (a *Adapter) Name() string      { return adapterName }
func (a *Adapter) Version() string   { return adapterVer }
func (a *Adapter) CLIBinary() string { return cliBinary }

// SupportsHooks returns true. Codex supports hooks via .codex/hooks.json.
func (a *Adapter) SupportsHooks() bool { return true }

// Detect checks whether the codex binary is installed in PATH.
func (a *Adapter) Detect(_ context.Context) (bool, error) {
	return adapter.DetectBinary(cliBinary)
}

// Update and Generate use one transaction, including user-owned settings.
func (a *Adapter) Update(ctx context.Context, cfg *config.HarnessConfig) (*adapter.PlatformFiles, error) {
	return a.Generate(ctx, cfg)
}

// Generate prepares all Codex mappings before applying one transaction.
func (a *Adapter) Generate(ctx context.Context, cfg *config.HarnessConfig) (*adapter.PlatformFiles, error) {
	a.prepareCodexVersion(ctx)
	oldManifest, err := adapter.LoadManifest(a.root, adapterName)
	if err != nil {
		return nil, fmt.Errorf("매니페스트 로드 실패: %w", err)
	}
	newFiles, err := a.prepareFilesWithManifest(cfg, oldManifest)
	if err != nil {
		return nil, err
	}
	plan, files, err := a.buildUpdateTransactionPlan(cfg, oldManifest, newFiles)
	if err != nil {
		return nil, err
	}
	if _, err := adapter.ApplyTransaction(a.root, adapterName, plan); err != nil {
		return nil, err
	}
	return files, nil
}

func checksum(s string) string { return adapter.Checksum(s) }

func codexOwnsRootDoc(cfg *config.HarnessConfig) bool {
	return cfg == nil || !containsPlatform(cfg.Platforms, "opencode")
}

func filterCodexManifestFiles(cfg *config.HarnessConfig, pf *adapter.PlatformFiles) *adapter.PlatformFiles {
	if pf == nil || codexOwnsRootDoc(cfg) {
		return pf
	}
	filtered := make([]adapter.FileMapping, 0, len(pf.Files))
	for _, file := range pf.Files {
		if file.TargetPath != "AGENTS.md" {
			filtered = append(filtered, file)
		}
	}
	return &adapter.PlatformFiles{Files: filtered, Checksum: pf.Checksum}
}
