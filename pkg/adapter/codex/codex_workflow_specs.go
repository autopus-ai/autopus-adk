package codex

import (
	"fmt"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

type workflowSpec = adapter.WorkflowSpec

// workflowSpecs routes from the Codex router, which renders itself.
var workflowSpecs = adapter.WorkflowSpecs(adapter.WorkflowSpec{
	Name:        "auto",
	Description: "Autopus 명령 라우터 — review/qa/secure/verify/test/sync/update/doctor 서브커맨드를 해석합니다",
})

// allWorkflowNames lists the installed workflows followed by the ones the
// verification harness retired, for cleanups that must recognize both.
func allWorkflowNames() []string {
	names := make([]string, 0, len(workflowSpecs)+len(adapter.RetiredWorkflowRoutes))
	for _, spec := range workflowSpecs {
		names = append(names, spec.Name)
	}
	return append(names, adapter.RetiredWorkflowRoutes...)
}

func routerSubcommandCount() int {
	return len(workflowSpecs) - 1
}

func routerSupportedFlows() string {
	var builder strings.Builder
	for _, spec := range workflowSpecs {
		if spec.Name == "auto" {
			continue
		}
		fmt.Fprintf(&builder, "- `%s`: %s\n", strings.TrimPrefix(spec.Name, "auto-"), spec.Description)
	}
	return strings.TrimRight(builder.String(), "\n")
}

func routerDetailSkills() string {
	names := make([]string, 0, routerSubcommandCount())
	for _, spec := range workflowSpecs {
		if spec.Name == "auto" {
			continue
		}
		names = append(names, fmt.Sprintf("`$%s`", codexNativeSkillName(spec.Name)))
	}
	return strings.Join(names, ", ")
}
