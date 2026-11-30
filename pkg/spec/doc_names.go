package spec

import "github.com/insajin/autopus-adk/pkg/spec/gates"

// Document names of a SPEC directory. The four set documents are owned by
// pkg/spec/gates so packages below pkg/spec can name them too.
const (
	specDocName       = gates.SpecDocName
	planDocName       = gates.PlanDocName
	acceptanceDocName = gates.AcceptanceDocName
	researchDocName   = gates.ResearchDocName

	// ReviewDocName is the review report a review writes into a SPEC directory.
	ReviewDocName = "review.md"
	// FindingsFileName is the structured findings sidecar beside the report.
	FindingsFileName = "review-findings.json"
)
