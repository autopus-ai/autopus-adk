package claude

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/insajin/autopus-adk/pkg/config"
	pkgcontent "github.com/insajin/autopus-adk/pkg/content"
	"gopkg.in/yaml.v3"
)

var legacyClaudeSkillReference = regexp.MustCompile(`\.claude/skills/autopus/([A-Za-z0-9_-]+)\.md`)

// normalizeClaudeContent projects embedded content onto Claude's native
// frontmatter and path contracts.
func normalizeClaudeContent(cfg *config.HarnessConfig, subDir, filename string, data []byte) []byte {
	content := rewriteClaudeSkillReferences(string(data))
	switch subDir {
	case "skills":
		return []byte(normalizeClaudeSkillFrontmatter(content))
	case "agents":
		normalized := pkgcontent.NormalizeAgentReferences(content, "claude-code")
		normalized = pkgcontent.FilterDeclaredSkills(normalized, "claude", cfg)
		return []byte(applyClaudeAgentProfile(cfg, filename, rewriteClaudeSkillReferences(normalized)))
	default:
		return []byte(content)
	}
}

func rewriteClaudeSkillReferences(content string) string {
	return legacyClaudeSkillReference.ReplaceAllString(content, `.claude/skills/$1/SKILL.md`)
}

func normalizeClaudeSkillFrontmatter(content string) string {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || lines[0] != "---" {
		return content
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if lines[i] == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return content
	}
	var metadata struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
	}
	if err := yaml.Unmarshal([]byte(strings.Join(lines[1:end], "\n")), &metadata); err != nil ||
		strings.TrimSpace(metadata.Name) == "" {
		return content
	}
	body := strings.Join(lines[end+1:], "\n")
	return fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n%s",
		strconv.Quote(metadata.Name), strconv.Quote(strings.TrimSpace(metadata.Description)), body)
}

// applyClaudeAgentProfile removes authored tier and effort defaults from
// generated agent frontmatter. The rest of each definition stays unchanged.
func applyClaudeAgentProfile(cfg *config.HarnessConfig, filename, content string) string {
	if cfg == nil {
		return content
	}
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || lines[0] != "---" {
		return content
	}
	end := slices.Index(lines[1:], "---") + 1
	if end == 0 {
		return content
	}
	agent := config.NormalizeAgentName(strings.TrimSuffix(filename, ".md"))
	model, effort := cfg.Quality.ClaudeAgentProfile(agent, "")
	if agent == config.AgentReviewer {
		model, effort = cfg.ClaudeReviewerProfile()
	}
	head := []string{"---"}
	found := false
	for _, line := range lines[1:end] {
		switch {
		case strings.HasPrefix(line, "model:"):
			if !found {
				head = append(head, "model: "+model)
				if effort != "" {
					head = append(head, "effort: "+effort)
				}
			}
			found = true
		case strings.HasPrefix(line, "effort:"):
			continue
		default:
			head = append(head, line)
		}
	}
	if !found {
		return content
	}
	lines = append(head, lines[end:]...)
	return strings.Join(lines, "\n")
}
