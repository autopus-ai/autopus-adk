package codex

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/config"
	"github.com/insajin/autopus-adk/templates"
)

const codexConfigRelPath = ".codex/config.toml"

// prepareConfigFile returns the project-scoped Codex config mapping without writing to disk.
func (a *Adapter) prepareConfigFile(cfg *config.HarnessConfig) ([]adapter.FileMapping, error) {
	return a.prepareConfigFileWithManifest(cfg, nil)
}

func (a *Adapter) prepareConfigFileWithManifest(
	cfg *config.HarnessConfig,
	oldManifest *adapter.Manifest,
) ([]adapter.FileMapping, error) {
	tmplContent, err := templates.FS.ReadFile("codex/config.toml.tmpl")
	if err != nil {
		return nil, fmt.Errorf("codex config 템플릿 읽기 실패: %w", err)
	}

	rendered, err := a.engine.RenderString(string(tmplContent), a.codexRenderData(cfg))
	if err != nil {
		return nil, fmt.Errorf("codex config 템플릿 렌더링 실패: %w", err)
	}
	return a.mergeConfigMapping(cfg, oldManifest, rendered)
}

// PreviewConfig merges the preview into the real project input in memory.
// Rendering into an empty directory alone cannot detect a broken local config.
func PreviewConfig(root string, cfg *config.HarnessConfig, manifest *adapter.Manifest, files []adapter.FileMapping) error {
	for i, file := range files {
		if file.TargetPath != codexConfigRelPath {
			continue
		}
		target, err := adapter.SafeWorkspacePath(root, filepath.FromSlash(codexConfigRelPath))
		if err != nil {
			return err
		}
		// A directory collision belongs to the transaction's write checks.
		if fi, err := os.Stat(target); os.IsNotExist(err) || err == nil && fi.IsDir() {
			return nil
		}
		mappings, err := NewWithRoot(root).mergeConfigMapping(cfg, manifest, string(file.Content))
		if err != nil {
			return err
		}
		files[i] = mappings[0]
		break
	}
	return nil
}

func (a *Adapter) mergeConfigMapping(cfg *config.HarnessConfig, oldManifest *adapter.Manifest, rendered string) ([]adapter.FileMapping, error) {
	targetPath, err := adapter.SafeWorkspacePath(a.root, filepath.FromSlash(codexConfigRelPath))
	if err != nil {
		if action := codexReaAction(cfg); action == config.ReaMCPAdd || action == config.ReaMCPRemove {
			return nil, fmt.Errorf("REA MCP 쓰기 거부 %s: %w", codexConfigRelPath, err)
		}
		return nil, err
	}
	existing, readErr := os.ReadFile(targetPath)
	if readErr == nil {
		existing = repairCodexConfig(existing, oldManifest)
		legacyPolicy := cfg == nil || cfg.Quality.SupervisorModelPolicy == ""
		preservation := codexModelSettingsToPreserve(existing, oldManifest, legacyPolicy)
		rendered, err = mergeCodexConfig(string(existing), rendered)
		if err != nil {
			return nil, fmt.Errorf("cannot safely repair %s: %w", codexConfigRelPath, err)
		}
		rendered = preserveUserCodexModelSettings(rendered, preservation)
	} else if !os.IsNotExist(readErr) {
		return nil, fmt.Errorf("existing Codex config 읽기 실패: %w", readErr)
	}
	if rendered, err = a.applyCodexReaMCP(rendered, codexReaAction(cfg)); err != nil {
		return nil, err
	}

	if err := validateCodexTOMLStructure(rendered); err != nil {
		return nil, fmt.Errorf("invalid final %s: %w", codexConfigRelPath, err)
	}

	if err := validateCodexSyntax(existing); err != nil {
		return nil, err
	}
	if err := validateCodexSyntax([]byte(rendered)); err != nil {
		return nil, err
	}
	return []adapter.FileMapping{{
		TargetPath:      codexConfigRelPath,
		OverwritePolicy: adapter.OverwriteMerge,
		Checksum:        checksum(rendered),
		Content:         []byte(rendered),
	}}, nil
}
