// Package verifyci binds a local Go verification plan to trusted CI evidence.
package verifyci

// WorkflowTrust comes from a repository owner's private Git configuration.
type WorkflowTrust struct {
	Repository     string   `json:"repository"`
	Workflow       string   `json:"workflow"`
	Branch         string   `json:"branch"`
	Checks         []string `json:"checks"`
	WorkflowSHA256 string   `json:"workflow_sha256"`
}

// VerifiedRun names a single attempt on a specific Git tree.
type VerifiedRun struct {
	ID, Attempt int64
	SHA, Tree   string
}

// Schema identifies the CI producer's complete, successful Go package evidence.
const Schema = "autopus.stop-go.v1"

type GoTestReceipt struct {
	Schema      string   `json:"schema"`
	Repository  string   `json:"repository"`
	SHA         string   `json:"sha"`
	Tree        string   `json:"tree"`
	Environment string   `json:"environment"`
	RunID       int64    `json:"run_id"`
	Attempt     int64    `json:"attempt"`
	Packages    []string `json:"packages"`
}
