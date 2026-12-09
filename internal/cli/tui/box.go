package tui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/lipgloss"
)

// ResultBox prints a summary result box (e.g., doctor diagnosis).
func ResultBox(w io.Writer, passed bool, message string) {
	if passed {
		resultBox(w, ColorSuccess, SuccessLabelStyle.Render("✓"), SuccessLabelStyle.Render("PASS"), message)
		return
	}
	resultBox(w, ColorError, ErrorLabelStyle.Render("✗"), ErrorLabelStyle.Render("FAIL"), message)
}

// WarnResultBox prints the summary box for a report whose lines hold
// warnings but no failure.
func WarnResultBox(w io.Writer, message string) {
	resultBox(w, ColorWarning, WarningLabelStyle.Render("⚠"), WarningLabelStyle.Render("WARN"), message)
}

func resultBox(w io.Writer, border lipgloss.Color, icon, label, message string) {
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(0, 1).
		Width(bannerWidth)

	body := fmt.Sprintf("%s %s  %s", icon, label, message)
	fmt.Fprintln(w, style.Render(body))
}
