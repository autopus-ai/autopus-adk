package content

import (
	"fmt"
	"strings"
)

// IntentRule defines a single intent routing rule.
type IntentRule struct {
	// Pattern is the matching pattern (regular expression).
	Pattern string
	// TargetSkill is the target skill name (mutually exclusive with TargetAgent).
	TargetSkill string
	// TargetAgent is the target agent name (mutually exclusive with TargetSkill).
	TargetAgent string
	// Priority is the rule evaluation order; higher values are evaluated first.
	Priority int
}

// DefaultRules returns the built-in set of intent routing rules.
func DefaultRules() []IntentRule {
	return []IntentRule{
		{Pattern: `plan.*feature|기능.*기획|feature.*plan`, TargetSkill: "planning", Priority: 10},
		{Pattern: `debug.*error|error.*fix|버그.*수정|수정.*버그`, TargetAgent: "debugger", Priority: 20},
		{Pattern: `test.*write|write.*test|테스트.*작성|작성.*테스트`, TargetSkill: "tdd", Priority: 15},
		{Pattern: `architect.*design|design.*arch|아키텍처.*설계`, TargetAgent: "architect", Priority: 18},
		{Pattern: `security.*audit|audit.*security|보안.*감사`, TargetAgent: "security-auditor", Priority: 25},
		{Pattern: `review.*code|code.*review|코드.*리뷰`, TargetAgent: "reviewer", Priority: 12},
		{Pattern: `brainstorm|아이디어.*발산|발산.*아이디어`, TargetSkill: "brainstorming", Priority: 8},
		{Pattern: `commit.*message|커밋.*메시지`, TargetSkill: "lore-commit", Priority: 14},
		{Pattern: `refactor.*code|코드.*리팩토링`, TargetSkill: "ast-refactoring", Priority: 11},
		{Pattern: `search.*context|컨텍스트.*검색`, TargetSkill: "context-search", Priority: 9},
		{Pattern: `spec.*작성|spec.*생성|SPEC.*write|SPEC.*create|스펙.*작성`, TargetAgent: "spec-writer", Priority: 16},
		{Pattern: `spec.*review|spec.*리뷰|SPEC.*리뷰|리뷰.*게이트|review.*gate`, TargetSkill: "spec-review", Priority: 17},
		{Pattern: `비용|cost|얼마|how.*much`, TargetSkill: "telemetry-cost", Priority: 22},
		{Pattern: `텔레메트리|telemetry|파이프라인.*결과|pipeline.*result`, TargetSkill: "telemetry-summary", Priority: 21},
		{Pattern: `비교|compare|지난번|이전`, TargetSkill: "telemetry-compare", Priority: 19},
	}
}

// GenerateSkillActivationInstruction produces a supplementary instruction block
// that lists the auto-activated skills and their triggers for inclusion in
// the harness system prompt. Returns an empty string when results is empty.
func GenerateSkillActivationInstruction(results []ActivationResult) string {
	if len(results) == 0 {
		return ""
	}

	var sb strings.Builder

	sb.WriteString("## Auto-Activated Skills\n\n")
	sb.WriteString("The following skills were automatically activated based on context:\n\n")

	for _, r := range results {
		sb.WriteString(fmt.Sprintf("- **%s** — %s (source: %s)\n", r.Skill.Name, r.Reason, r.Source))
	}

	sb.WriteString("\nLoaded skill instructions follow below.")

	return sb.String()
}
