package content

// Claude Code tool names: the portable vocabulary a source agent's `tools`
// field and a settings allowlist are written in. Every platform projection
// maps from these names; a list of only some of them stays its own list,
// built from these constants.
const (
	ToolRead      = "Read"
	ToolWrite     = "Write"
	ToolEdit      = "Edit"
	ToolMultiEdit = "MultiEdit"
	ToolGrep      = "Grep"
	ToolGlob      = "Glob"
	ToolBash      = "Bash"
	ToolWebSearch = "WebSearch"
	ToolWebFetch  = "WebFetch"
	ToolTodoWrite = "TodoWrite"
	// ToolWriteFile and ToolApplyPatch are other hosts' edit spellings a
	// source may carry; they are not Claude Code tools.
	ToolWriteFile  = "WriteFile"
	ToolApplyPatch = "ApplyPatch"

	// Orchestration tools.
	ToolAgent           = "Agent"
	ToolAskUserQuestion = "AskUserQuestion"
	ToolTaskCreate      = "TaskCreate"
	ToolTaskGet         = "TaskGet"
	ToolTaskList        = "TaskList"
	ToolTaskUpdate      = "TaskUpdate"
	ToolTeamCreate      = "TeamCreate"
	ToolTeamDelete      = "TeamDelete"
	ToolSendMessage     = "SendMessage"
	ToolWorkflow        = "Workflow"
	ToolToolSearch      = "ToolSearch"
)
