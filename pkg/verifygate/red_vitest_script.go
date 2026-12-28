package verifygate

import (
	"regexp"
	"strings"

	"github.com/insajin/autopus-adk/pkg/diskgate"
)

var (
	npmScriptName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.:-]*$`)
	assignment    = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*=`)
	shellWords    = regexp.MustCompile(`^(?:[A-Za-z0-9_./:=@,+*?%& \t-]|'[^']*'|"[^"]*")+$`)
)

// Only literal npm setup steps joined by && can precede Vitest. Never
// reconstruct a command: the package manager runs its own script and
// appends the file filters and reporter arguments to the final command.
func vitestCommand(script string) ([]string, bool) {
	if !shellWords.MatchString(script) || strings.ContainsAny(script, ";|<>#\r\n$\x60\\") {
		return nil, false
	}
	var words []string
	for _, token := range diskgate.Lex(script) {
		if token.Op {
			if token.Text != "&&" || len(words) != 3 || words[0] != "npm" || words[1] != "run" || !npmScriptName.MatchString(words[2]) {
				return nil, false
			}
			words = nil
			continue
		}
		if len(words) == 0 && assignment.MatchString(token.Text) {
			continue
		}
		words = append(words, token.Text)
	}
	if len(words) == 0 {
		return nil, false
	}
	switch words[0] {
	case "vitest", "./node_modules/.bin/vitest", "node_modules/.bin/vitest":
	default:
		return nil, false
	}
	for _, w := range words[1:] {
		if w == "--" || strings.HasPrefix(w, "--outputFile") || strings.HasPrefix(w, "--reporter") {
			return nil, false
		}
	}
	return words, true
}

var (
	vitestColor = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	domMismatch = regexp.MustCompile(`^Error: expect\(element\)\.(?:not\.)?(?:toHaveAccessibleName|toHaveAccessibleDescription|toHaveTextContent|toHaveAttribute|toHaveClass|toHaveValue|toHaveDisplayValue|toHaveRole|toHaveAccessibleErrorMessage)\([^\n]*\)\n\nExpected (?:element|the element) [^\n]+:\n`)
)

func vitestAssertion(message string) bool {
	m := strings.TrimSpace(vitestColor.ReplaceAllString(message, ""))
	if strings.HasPrefix(m, "AssertionError:") || strings.HasPrefix(m, "AssertionError [") || strings.HasPrefix(m, "TestingLibraryElementError:") {
		return true
	}
	// Matcher misuse (wrong type, null, etc.) also begins with Error: expect.
	// Only a rendered expected/received mismatch counts.
	return domMismatch.MatchString(m) && strings.Contains(m, "\nReceived:\n")
}
