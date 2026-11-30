package scaffold

// The fast-lane stacks. internal/cli's canary reads the same names and
// markers, so they are exported here rather than copied there.
const (
	StackGo     = "go"
	StackNode   = "node"
	StackPython = "python"
	StackRust   = "rust"
)

// FastLaneStackOrder returns the emission order of fast-lane starters. Order is
// pinned rather than derived from directory reads so repeated `auto qa init` runs
// on one repo declare the same packs in the same sequence; the release gate diffs
// declared packs, and a shuffling set would read as configuration drift. Canary
// stdout is captured as QAMESH evidence in the same order.
func FastLaneStackOrder() []string {
	return []string{StackGo, StackNode, StackPython, StackRust}
}

var fastLaneStackOrder = FastLaneStackOrder()

// dominantStackOrder resolves projectSignals.Stack, the single-stack view kept for
// consumers that must pick one answer (QA target scoring, CI workflow rendering).
// Node precedes Go on purpose: it reproduces exactly the winner the previous
// last-write-wins detection produced for every stack combination, so adding fast
// lanes for the other stacks present cannot shift target scores or rendered
// workflow steps. Changing this order is a behaviour change, not a cleanup.
var dominantStackOrder = []string{StackNode, StackGo, StackPython, StackRust}

// stackMarkers are the files whose presence signals each stack.
var stackMarkers = map[string][]string{
	StackGo:     {"go.mod"},
	StackNode:   {"package.json"},
	StackPython: {"pyproject.toml", "requirements.txt", "pytest.ini"},
	StackRust:   {"Cargo.toml"},
}

// DetectStacks reports, in FastLaneStackOrder, every stack with a marker for
// which present (given a slash-separated path relative to the project) is
// true. Callers decide what present means, such as "a regular file".
func DetectStacks(present func(rel string) bool) []string {
	stacks := make([]string, 0, len(stackMarkers))
	for _, stack := range fastLaneStackOrder {
		for _, marker := range stackMarkers[stack] {
			if present(marker) {
				stacks = append(stacks, stack)
				break
			}
		}
	}
	return stacks
}

// detectStacks reports every stack whose marker files are present. Earlier
// versions stopped at the first (really: the last) match, which is why a repo
// could own a green `go test ./...` and still declare no fast lane.
func detectStacks(projectDir string) []string {
	return DetectStacks(func(rel string) bool { return exists(projectDir, rel) })
}

func dominantStack(stacks []string) string {
	for _, candidate := range dominantStackOrder {
		if containsStack(stacks, candidate) {
			return candidate
		}
	}
	return ""
}

func containsStack(stacks []string, want string) bool {
	for _, stack := range stacks {
		if stack == want {
			return true
		}
	}
	return false
}

// fastStarters emits one fast-lane starter per detected stack.
//
// A polyglot repo used to get at most one: detection kept a single stack and
// package.json overwrote go.mod, so a Node package with no runnable test signal
// (no `test` script, no vitest, no jest, no `build` script) contributed nothing
// and silently suppressed the Go fast lane too. `fast` is a `must` lane in the
// default prelaunch profile, so the repo landed on `setup_gap:
// missing-journey-pack` and `auto qa release` returned gate `blocked` despite a
// green `go test ./...`. `auto qa plan` hid the defect because it scores compiled
// candidates, while the release gate requires declared packs.
//
// Multiple packs on one lane are supported: run.Execute iterates every selected
// pack, so no cross-pack dedup belongs here.
func fastStarters(signals projectSignals) []starterFile {
	starters := make([]starterFile, 0, len(signals.Stacks))
	// Iterate the canonical order instead of signals.Stacks so ordering holds even
	// when a caller assembles signals by hand.
	for _, stack := range fastLaneStackOrder {
		if !containsStack(signals.Stacks, stack) {
			continue
		}
		if starter, ok := stackFastStarter(stack, signals); ok {
			starters = append(starters, starter)
		}
	}
	return starters
}

func stackFastStarter(stack string, signals projectSignals) (starterFile, bool) {
	switch stack {
	case "go":
		return journeyStarter("go-fast", "Go fast test lane", "cli", []string{"fast"}, "go-test", []string{"go", "test", "./..."}, "Go module detected"), true
	case "node":
		return nodeFastStarter(signals)
	case "python":
		return journeyStarter("python-fast", "Python fast test lane", "cli", []string{"fast"}, "pytest", []string{"python", "-m", "pytest"}, "Python test signals detected"), true
	case "rust":
		return journeyStarter("rust-fast", "Rust fast test lane", "cli", []string{"fast"}, "cargo-test", []string{"cargo", "test"}, "Cargo project detected"), true
	default:
		return starterFile{}, false
	}
}

// nodeFastStarter keeps its internal precedence (test script, vitest, jest, build
// script). Returning false now only drops the Node lane; the other detected
// stacks still contribute their own starters.
func nodeFastStarter(signals projectSignals) (starterFile, bool) {
	pm := nodeCommand(signals.PackageManager)
	if hasScript(signals.Package, "test") {
		return journeyStarter("node-fast", "Node fast test lane", "package", []string{"fast"}, "node-script", []string{pm, "test"}, "package.json test script detected"), true
	}
	if hasFileSignal("vitest", signals.Package) {
		return journeyStarter("vitest-fast", "Vitest fast test lane", "frontend", []string{"fast"}, "vitest", jsRunnerArgv(pm, "vitest", "run"), "Vitest signals detected"), true
	}
	if hasDependency(signals.Package, "jest") {
		return journeyStarter("jest-fast", "Jest fast test lane", "frontend", []string{"fast"}, "jest", jsRunnerArgv(pm, "jest"), "Jest dependency detected"), true
	}
	if hasScript(signals.Package, "build") {
		return journeyStarter("node-build-fast", "Node build fast lane", "package", []string{"fast"}, "node-script", []string{pm, "run", "build"}, "package.json build script detected"), true
	}
	return starterFile{}, false
}
