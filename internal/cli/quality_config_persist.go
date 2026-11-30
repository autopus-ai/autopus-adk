package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/insajin/autopus-adk/pkg/config"
)

// persistQualityEdit applies edit to autopus.yaml while preserving the rest of
// the document, or writes cfg whole when the file does not exist yet. The edit
// must change only field and must validate against cfg before the atomic
// write; skipUnchanged leaves an unchanged file untouched.
func persistQualityEdit(
	dir string,
	cfg *config.HarnessConfig,
	field string,
	skipUnchanged bool,
	edit func([]byte) ([]byte, error),
) error {
	path := filepath.Join(dir, "autopus.yaml")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		data, marshalErr := yaml.Marshal(cfg)
		if marshalErr != nil {
			return fmt.Errorf("marshal config: %w", marshalErr)
		}
		if writeErr := atomicWriteQualityConfig(path, data); writeErr != nil {
			return fmt.Errorf("write config: %w", writeErr)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	// The retired orchestra keys never ride along (SPEC-PANERM-001 REQ-10).
	if data, _, err = pruneRetiredConfig(data); err != nil {
		return err
	}

	updated, err := edit(data)
	if err != nil {
		return err
	}
	if err := verifyQualityLineEdit(data, updated, field); err != nil {
		return err
	}
	if err := validateQualityYAML(updated, cfg); err != nil {
		return err
	}
	if skipUnchanged && bytes.Equal(data, updated) {
		return nil
	}
	if err := atomicWriteQualityConfig(path, updated); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// parseQualitySection parses autopus.yaml and returns the quality key and
// value nodes of its root mapping; both are nil when the section is absent.
func parseQualitySection(data []byte) (*yaml.Node, *yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, nil, fmt.Errorf("parse config: %w", err)
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("config root must be a YAML mapping")
	}
	qualityKey, quality := yamlMappingPair(doc.Content[0], "quality")
	return qualityKey, quality, nil
}
