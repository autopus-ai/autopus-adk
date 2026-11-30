package detect

// The coding CLIs the harness supports go by three names: the platform id an
// autopus.yaml `platforms` entry and every adapter use, the provider name the
// orchestra, review and worker surfaces use, and the executable on PATH. This
// file owns all three; every other package spells them through these
// constants. A list that means only some platforms stays its own list, built
// from these names.

// Platform ids, as written in autopus.yaml `platforms`, then provider names,
// as the orchestra, review and worker surfaces key them. The gemini provider
// runs through the agy executable. One block, so the owner is one list.
const (
	PlatformClaudeCode     = "claude-code"
	PlatformCodex          = "codex"
	PlatformAntigravityCLI = "antigravity-cli"
	PlatformOpenCode       = "opencode"
	PlatformCursor         = "cursor"
	PlatformOMP            = "omp"
	// PlatformGeminiCLI is the legacy id of the antigravity-cli platform.
	PlatformGeminiCLI = "gemini-cli"

	ProviderClaude   = "claude"
	ProviderCodex    = "codex"
	ProviderGemini   = "gemini"
	ProviderOpenCode = "opencode"
	ProviderOMP      = "omp"
)

// Executable names of the coding CLIs on PATH.
const (
	BinaryClaude   = ProviderClaude
	BinaryCodex    = ProviderCodex
	BinaryAgy      = "agy"
	BinaryOpenCode = ProviderOpenCode
	BinaryCursor   = PlatformCursor
	BinaryOMP      = ProviderOMP
)

// SupportedPlatforms returns the platform ids the harness generates, in
// generation order. Cursor is detected on PATH but generates no harness.
func SupportedPlatforms() []string {
	return []string{PlatformClaudeCode, PlatformCodex, PlatformAntigravityCLI, PlatformOpenCode, PlatformOMP}
}
