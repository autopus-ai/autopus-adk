// Package detect는 코딩 CLI 바이너리와 의존성의 설치 여부를 감지한다.
package detect

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/insajin/autopus-adk/pkg/processprobe"
)

// Platform is a detected coding CLI.
type Platform struct {
	Name    string // claude-code, codex, antigravity-cli, etc.
	Binary  string // executable binary name
	Version string // detected version
}

// knownCLIs lists supported coding CLIs.
var knownCLIs = []struct {
	name       string
	binary     string
	versionArg string
}{
	{PlatformClaudeCode, BinaryClaude, "--version"},
	{PlatformCodex, BinaryCodex, "--version"},
	{PlatformAntigravityCLI, BinaryAgy, "--version"},
	{PlatformOpenCode, BinaryOpenCode, "--version"},
	{PlatformCursor, BinaryCursor, "--version"},
	{PlatformOMP, BinaryOMP, "--version"},
}

// cliVersionTimeout은 CLI가 --version에 응답할 상한이다. 배수 유예는 이 패키지가
// 정하지 않는다 - processprobe.DefaultWaitDelay가 유일한 소유자다.
//
// 리터럴이 아니라 유예에서 도출하는 이유: 프로브는 종료 후 배수에 유예만큼을
// 쓸 수 있어, 유예가 오르면 리터럴 상한의 실제 응답 여유가 조용히 줄어든다
// (250ms→2s로 올렸을 때 5초 리터럴의 여유가 4.75초→3초). 더하기로 적으면
// 유예와 무관하게 응답 예산이 유지된다. antigravity 플러그인 프로브도 같은 형태다.
const cliVersionTimeout = processprobe.DefaultWaitDelay + 5*time.Second

// DetectPlatforms는 PATH에서 코딩 CLI를 감지한다.
func DetectPlatforms() []Platform {
	var platforms []Platform
	for _, cli := range knownCLIs {
		version, ok := detectPlatformVersion(cli.name, cli.binary, cli.versionArg)
		if !ok {
			continue
		}
		platforms = append(platforms, Platform{
			Name:    cli.name,
			Binary:  cli.binary,
			Version: version,
		})
	}
	return platforms
}

func detectPlatformVersion(name, binary, versionArg string) (string, bool) {
	if name == PlatformOMP {
		return ProbeOMPIdentity(context.Background(), binary)
	}
	return detectBinary(binary, versionArg)
}

// @AX:ANCHOR [AUTO]: Do not rename or change the signature of IsInstalled
// @AX:REASON: Called by 6+ consumers — doctor, doctor_fix, spec_review, verify, orchestra, detect internals
// IsInstalled는 특정 바이너리의 설치 여부를 확인한다.
func IsInstalled(binary string) bool {
	_, err := exec.LookPath(binary)
	return err == nil
}

func detectBinary(binary, versionArg string) (string, bool) {
	return detectBinaryWithLimits(binary, versionArg, cliVersionTimeout, processprobe.DefaultWaitDelay)
}

func detectBinaryWithLimits(binary, versionArg string, timeout, waitDelay time.Duration) (string, bool) {
	path, err := exec.LookPath(binary)
	if err != nil {
		return "", false
	}
	// Timeout prevents hang when a CLI doesn't respond to --version
	// (e.g., opens GUI or waits for input on Windows).
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, versionArg)
	cmd.WaitDelay = waitDelay
	out, err := processprobe.Output(cmd)
	if err != nil {
		return "unknown", true
	}
	return strings.TrimSpace(string(out)), true
}

// OrchestraProvider represents an orchestra provider and its install status.
type OrchestraProvider struct {
	Name      string // claude, codex, gemini
	Binary    string // binary name to look up
	Installed bool   // whether the binary is in PATH
}

// @AX:NOTE [AUTO]: Fixed set of 3 orchestra providers — expand here when adding a new provider binary
// knownOrchestraProviders lists the known orchestra provider binaries.
var knownOrchestraProviders = []struct {
	name   string
	binary string
}{
	{ProviderClaude, BinaryClaude},
	{ProviderCodex, BinaryCodex},
	{ProviderGemini, BinaryAgy},
}

// DetectOrchestraProviders checks which orchestra provider binaries are installed.
func DetectOrchestraProviders() []OrchestraProvider {
	var providers []OrchestraProvider
	for _, p := range knownOrchestraProviders {
		providers = append(providers, OrchestraProvider{
			Name:      p.name,
			Binary:    p.binary,
			Installed: IsInstalled(p.binary),
		})
	}
	return providers
}

// InstalledOrchestraProviders returns only the installed orchestra providers.
func InstalledOrchestraProviders() []string {
	var names []string
	for _, p := range DetectOrchestraProviders() {
		if p.Installed {
			names = append(names, p.Name)
		}
	}
	return names
}

// Dependency describes an external tool dependency.
type Dependency struct {
	Name            string
	Binary          string
	InstallCmd      string
	InstallViaShell bool // run InstallCmd through the OS shell for pipes/redirects
	Required        bool // true means required, false means recommended
	Description     string
	DependsOn       string // dependency name that must be installed first
	PostInstallCmd  string // command to run after install (e.g., browser download)
}

// IsNpmBased reports whether this dependency is installed via npm.
// @AX:NOTE [AUTO] public method with single call site; add test coverage for non-npm prefix cases
func (d Dependency) IsNpmBased() bool {
	return strings.HasPrefix(d.InstallCmd, "npm ")
}

// FullModeDeps는 Full 모드의 의존성 목록이다.
var FullModeDeps = []Dependency{
	// Core tools
	{Name: "git", Binary: "git", InstallCmd: platformInstallCmd("git"), Required: true, Description: "Version control"},
	{Name: "node", Binary: "node", InstallCmd: platformInstallCmd("node"), Required: true, Description: "Node.js runtime (npm packages, Playwright)"},
	{Name: "go", Binary: "go", InstallCmd: platformInstallCmd("go"), Required: false, Description: "Go toolchain (for Go projects)"},
	{Name: "python", Binary: pythonBinary(), InstallCmd: platformInstallCmd("python"), Required: false, Description: "Python runtime (for Python projects)"},
	// AI coding CLIs
	{Name: "claude", Binary: "claude", InstallCmd: "npm i -g @anthropic-ai/claude-code", Required: true, Description: "Claude Code CLI", DependsOn: "node"},
	{Name: "codex", Binary: "codex", InstallCmd: "npm i -g @openai/codex", Required: true, Description: "OpenAI Codex CLI", DependsOn: "node"},
	{Name: "antigravity", Binary: "agy", InstallCmd: antigravityInstallCmd(), InstallViaShell: true, Required: true, Description: "Google Antigravity CLI"},
	// Dev tools
	{Name: "ast-grep", Binary: "sg", InstallCmd: "npm i -g @ast-grep/cli", Required: true, Description: "Structural code search", DependsOn: "node"},
	{Name: "playwright", Binary: "playwright", InstallCmd: "npm i -g playwright", Required: false, Description: "E2E testing + screenshots", DependsOn: "node", PostInstallCmd: "npx playwright install chromium"},
	{Name: "agent-browser", Binary: "agent-browser", InstallCmd: "npm i -g agent-browser", Required: true, Description: "Web browsing", DependsOn: "node"},
	{Name: "gh", Binary: "gh", InstallCmd: platformInstallCmd("gh"), Required: true, Description: "GitHub CLI"},
}

// pythonBinary returns the python binary name for the current OS.
func pythonBinary() string {
	if runtime.GOOS == "windows" {
		return "python"
	}
	return "python3"
}

// platformInstallCmd returns the install command appropriate for the current OS.
func platformInstallCmd(name string) string {
	switch runtime.GOOS {
	case "darwin":
		return darwinInstallCmd(name)
	case "linux":
		return linuxInstallCmd(name)
	case "windows":
		return windowsInstallCmd(name)
	default:
		return ""
	}
}

// wingetFlags keep winget non-interactive:
// --accept-source-agreements --accept-package-agreements prevent an interactive
// hang, and --disable-interactivity suppresses prompts (winget 1.6+).
const wingetFlags = " --accept-source-agreements --accept-package-agreements --disable-interactivity"

// installCommands are one tool's install commands per OS.
type installCommands struct{ darwin, linux, windows string }

// toolInstallCommands maps a tool name to how each OS installs it.
var toolInstallCommands = map[string]installCommands{
	"git": {
		darwin:  "brew install git",
		linux:   "sudo apt-get install -y git",
		windows: "winget install Git.Git" + wingetFlags,
	},
	"node": {
		darwin:  "brew install node",
		linux:   "sudo apt-get install -y nodejs npm",
		windows: "winget install OpenJS.NodeJS.LTS" + wingetFlags,
	},
	"go": {
		darwin:  "brew install go",
		linux:   "sudo snap install go --classic",
		windows: "winget install GoLang.Go" + wingetFlags,
	},
	"python": {
		darwin:  "brew install python",
		linux:   "sudo apt-get install -y python3 python3-pip",
		windows: "winget install Python.Python.3.12" + wingetFlags,
	},
	"gh": {
		darwin:  "brew install gh",
		linux:   "sudo apt-get install -y gh",
		windows: "winget install GitHub.cli" + wingetFlags,
	},
}

func darwinInstallCmd(name string) string { return toolInstallCommands[name].darwin }

func linuxInstallCmd(name string) string { return toolInstallCommands[name].linux }

func windowsInstallCmd(name string) string { return toolInstallCommands[name].windows }

func antigravityInstallCmd() string {
	if runtime.GOOS == "windows" {
		return "irm https://antigravity.google/cli/install.ps1 | iex"
	}
	return "curl -fsSL https://antigravity.google/cli/install.sh | bash"
}

// CheckDependencies는 의존성 상태를 확인한다.
func CheckDependencies(deps []Dependency) []DependencyStatus {
	var statuses []DependencyStatus
	for _, d := range deps {
		statuses = append(statuses, DependencyStatus{
			Dependency: d,
			Installed:  IsInstalled(d.Binary),
		})
	}
	return statuses
}

// DependencyStatus는 의존성 상태이다.
type DependencyStatus struct {
	Dependency
	Installed bool
}
