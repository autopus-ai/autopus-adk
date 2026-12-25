package design

import (
	"strings"

	"gopkg.in/yaml.v3"
)

type designFrontmatter struct {
	SourceOfTruth pathList `yaml:"source_of_truth"`
}

// pathList is a list of paths, or one path written without a list.
type pathList []string

func (p *pathList) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode && n.Tag == "!!str" {
		*p = pathList{n.Value}
		return nil
	}
	var list []string
	err := n.Decode(&list)
	*p = list
	return err
}

func parseSourceOfTruth(content string) []string {
	if !strings.HasPrefix(content, "---\n") {
		return nil
	}
	rest := strings.TrimPrefix(content, "---\n")
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return nil
	}
	var fm designFrontmatter
	if err := yaml.Unmarshal([]byte(rest[:end]), &fm); err != nil {
		return nil
	}
	return fm.SourceOfTruth
}
