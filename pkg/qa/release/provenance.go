package release

import (
	"strings"

	qarun "github.com/insajin/autopus-adk/pkg/qa/run"
)

func planSourceRefs(projectDir string, plan Plan) []string {
	refs := []string{}
	for _, pack := range plan.JourneyPacks {
		refs = appendUniqueStrings(refs, sourceRefForSpec(projectDir, pack.SourceSpec))
	}
	for _, gap := range plan.SetupGaps {
		refs = appendUniqueStrings(refs, sourceRefForSpec(projectDir, gap.OwnerSpec))
	}
	if len(refs) == 0 {
		refs = append(refs, sourceRefForSpec(projectDir, "SPEC-QAMESH-004"))
	}
	return refs
}

func sourceRefForSpec(projectDir, spec string) string {
	if strings.TrimSpace(spec) == "" {
		spec = "SPEC-QAMESH-004"
	}
	return "qamesh://source/" + qarun.WorkspaceRefFor(projectDir).RepoID + "/specs/" + qarun.SourceRefSegment(spec)
}

func appendUniqueStrings(base []string, values ...string) []string {
	seen := make(map[string]struct{}, len(base)+len(values))
	out := make([]string, 0, len(base)+len(values))
	for _, value := range append(base, values...) {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
