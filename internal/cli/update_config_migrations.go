package cli

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/config"
)

// persistUpdateConfigMigrations writes the config migrations that auto update
// applies before it renders platform files. A migration saves through
// config.Save, whose schema has no retired orchestra key. A file that needs
// none still loses its retired keys (SPEC-PANERM-001 REQ-10), and its retired
// plan and brainstorm command defaults, but through a raw rewrite that keeps
// comments, env placeholders, and reserved blocks, which config.Save would
// drop. Either way the removed keys are named once.
func persistUpdateConfigMigrations(out io.Writer, dir string, cfg *config.HarnessConfig, designConfigMissing bool) error {
	// Before the orchestra migration, which would append new providers to
	// the retired entries and make them look edited.
	stale := config.PruneRetiredOrchestraCommands(cfg)
	before := cfg.Orchestra
	before.Providers = maps.Clone(before.Providers)
	before.Commands = maps.Clone(before.Commands)
	orchestraMigrated, err := config.MigrateOrchestraConfig(cfg)
	if err != nil {
		return fmt.Errorf("orchestra 마이그레이션 실패: %w", err)
	}
	var removed []string
	if edits := providerMigrationEdits(before, cfg.Orchestra); len(edits) > 0 && !(designConfigMissing && cfg.Design.Enabled) {
		removed, err = persistProviderEdits(dir, stale, edits)
		if err != nil {
			return err
		}
	} else if orchestraMigrated || (designConfigMissing && cfg.Design.Enabled) {
		removed = append(retiredConfigKeysInFile(dir), stale...)
		if err := config.Save(dir, cfg); err != nil {
			return fmt.Errorf("마이그레이션 설정 저장 실패: %w", err)
		}
	} else if removed, err = pruneConfigFileKeys(dir, stale); err != nil {
		return fmt.Errorf("retired key cleanup failed: %w", err)
	}
	writeRemovedConfigKeys(out, removed, stale)
	return nil
}

// writeRemovedConfigKeys names the retired orchestra keys and, on a line of
// its own, the retired command defaults a run removed.
func writeRemovedConfigKeys(out io.Writer, removed, stale []string) {
	var retired, commands []string
	for _, path := range removed {
		if slices.Contains(stale, path) {
			commands = append(commands, path)
		} else {
			retired = append(retired, path)
		}
	}
	if len(retired) > 0 {
		fmt.Fprintf(out, "  - removed retired keys from autopus.yaml: %s\n", terminalSafe(strings.Join(retired, ", ")))
	}
	if len(commands) > 0 {
		fmt.Fprintf(out, "  - removed retired orchestra command defaults from autopus.yaml: %s\n", strings.Join(commands, ", "))
	}
}

// providerMigrationEdits isolates changes limited to native provider flags
// and ownership. A full schema save would discard comments and extensions.
func providerMigrationEdits(before, after config.OrchestraConf) []reviewTarget {
	var targets []reviewTarget
	for _, name := range []string{"claude", "codex"} {
		old, ok := before.Providers[name]
		entry, found := after.Providers[name]
		if !ok || !found {
			continue
		}
		if !slices.Equal(old.Args, entry.Args) && len(old.Args) > 0 {
			targets = append(targets, reviewTarget{path: []string{"orchestra", "providers", name, "args"}, isList: true, list: entry.Args})
			old.Args = entry.Args
		}
		if old.ModelPolicy != entry.ModelPolicy {
			targets = append(targets, reviewTarget{path: []string{"orchestra", "providers", name, "model_policy"}, value: entry.ModelPolicy})
			old.ModelPolicy = entry.ModelPolicy
		}
		before.Providers[name] = old
	}
	if !reflect.DeepEqual(before, after) {
		return nil
	}
	return targets
}

// Use the same verified splice as explicit review settings. A refusal must
// leave the entire original document in place, including its retired keys.
func persistProviderEdits(dir string, stale []string, targets []reviewTarget) ([]string, error) {
	path := filepath.Join(dir, "autopus.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	source, removed, err := pruneConfigKeys(data, stale)
	if err != nil {
		return nil, err
	}
	edited, targets, err := spliceReviewTargets(source, targets)
	if err != nil {
		return nil, err
	}
	if err := verifyReviewLineEdit(source, edited, targets); err != nil {
		return nil, err
	}
	return removed, atomicWriteQualityConfig(path, edited)
}
