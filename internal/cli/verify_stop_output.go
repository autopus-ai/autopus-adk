package cli

import "strings"

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

// shortCommand renders argv for a message, eliding a long middle such as a
// -run pattern of many test names.
func shortCommand(argv []string) string {
	const max = 300
	line := strings.Join(argv, " ")
	if len(line) <= max {
		return line
	}
	return strings.ToValidUTF8(line[:max/2], "") + " … " + strings.ToValidUTF8(line[len(line)-max/2:], "")
}
