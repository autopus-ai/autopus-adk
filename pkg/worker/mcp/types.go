package mcp

// ProgressReport represents a progress update sent via the MCP report_progress tool.
type ProgressReport struct {
	TaskID  string         `json:"task_id"`
	Phase   string         `json:"phase"`
	Status  string         `json:"status"`
	Details map[string]any `json:"details,omitempty"`
}
