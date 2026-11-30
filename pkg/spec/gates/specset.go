package gates

// The four documents of a SPEC set. Packages below pkg/spec (pkg/promptlayer,
// pkg/pipeline) name them too, so they live in this dependency-free package
// rather than in pkg/spec.
const (
	SpecDocName       = "spec.md"
	PlanDocName       = "plan.md"
	AcceptanceDocName = "acceptance.md"
	ResearchDocName   = "research.md"
)

// SpecSetDocuments returns the four SPEC set documents in their canonical
// order: spec, plan, acceptance, research. Fingerprints and snapshot hashes
// cover them in this order, so it must not change.
func SpecSetDocuments() []string {
	return []string{SpecDocName, PlanDocName, AcceptanceDocName, ResearchDocName}
}

// AuxiliaryDocuments returns the documents beside spec.md in the order a
// review prompt presents them: plan, research, acceptance.
func AuxiliaryDocuments() []string {
	return []string{PlanDocName, ResearchDocName, AcceptanceDocName}
}

// ReviewPromptDocuments returns spec.md followed by the auxiliary documents,
// the order a review prompt carries the whole set in.
func ReviewPromptDocuments() []string {
	return append([]string{SpecDocName}, AuxiliaryDocuments()...)
}
