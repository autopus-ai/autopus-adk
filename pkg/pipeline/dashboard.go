// Package pipeline provides pipeline state management types and persistence.
package pipeline

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// PhaseStatus represents the display status of a pipeline phase.
type PhaseStatus string

const (
	// PhasePending indicates the phase has not started.
	PhasePending PhaseStatus = "pending"
	// PhaseRunning indicates the phase is currently executing.
	PhaseRunning PhaseStatus = "running"
	// PhaseDone indicates the phase completed successfully.
	PhaseDone PhaseStatus = "done"
	// PhaseFailed indicates the phase encountered an error.
	PhaseFailed PhaseStatus = "failed"
	// PhaseSkipped indicates the phase was intentionally not dispatched.
	PhaseSkipped PhaseStatus = "skipped"
	// PhaseCancelled indicates execution was cancelled before completion.
	PhaseCancelled PhaseStatus = "cancelled"
)

// DashboardData holds all data needed to render a pipeline dashboard.
type DashboardData struct {
	Phases  map[string]PhaseStatus
	Agents  map[string]string // agent name -> status
	Blocker string
	Elapsed time.Duration
}

// @AX:NOTE [AUTO] @AX:REASON: magic constants — phase keys and display names define canonical rendering order; changes here must be coordinated with pipeline_dashboard.go phase map
var phaseOrder = []struct {
	key  string
	name string
}{
	{string(PhasePlan), "Planning"},
	{string(PhaseTestScaffold), "Test Scaffold"},
	{string(PhaseImplement), "Implementation"},
	{string(PhaseValidate), "Validation"},
	{string(PhaseReview), "Review"},
	// Legacy keys remain renderable for pre-v1 in-memory callers.
	{"phase1", "Planning"},
	{"phase1.5", "Test Scaffold"},
	{"phase2", "Implementation"},
	{"phase3", "Testing"},
	{"phase4", "Review"},
}

// @AX:NOTE [AUTO] @AX:REASON: magic constant — box width for dashboard rendering; changing affects all box-drawing alignment
const boxWidth = 38

// statusIcon returns a display icon for the given phase status.
func statusIcon(s PhaseStatus) string {
	switch s {
	case PhaseDone:
		return "\033[32m✓ done\033[0m"
	case PhaseRunning:
		return "\033[33m▶ running\033[0m"
	case PhaseFailed:
		return "\033[31m✗ failed\033[0m"
	case PhaseSkipped:
		return "\033[36m↷ skipped\033[0m"
	case PhaseCancelled:
		return "\033[31m■ cancelled\033[0m"
	default:
		return "\033[2m○ pending\033[0m"
	}
}

// RenderDashboard produces a box-drawing string representation of the pipeline dashboard.
func RenderDashboard(data DashboardData) string {
	var b strings.Builder
	frame := newDashboardFrame(boxWidth)
	frame.writeHead(&b, "Pipeline Dashboard", data.Phases, data.Agents)
	frame.writeTail(&b, data.Blocker, data.Elapsed)
	return b.String()
}

// dashboardFrame holds the box-drawing borders of a dashboard of one width.
type dashboardFrame struct {
	width         int
	top, sep, bot string
}

func newDashboardFrame(width int) dashboardFrame {
	return dashboardFrame{
		width: width,
		top:   "╔" + strings.Repeat("═", width) + "╗",
		sep:   "╠" + strings.Repeat("═", width) + "╣",
		bot:   "╚" + strings.Repeat("═", width) + "╝",
	}
}

// line renders text padded inside the frame's side borders.
func (f dashboardFrame) line(text string) string {
	return fmt.Sprintf("║  %-*s║", f.width-2, text)
}

// writeHead writes the title and the phases in fixed order, listing agents
// under a running phase when any are given.
func (f dashboardFrame) writeHead(b *strings.Builder, title string, phases map[string]PhaseStatus, agents map[string]string) {
	b.WriteString(f.top + "\n")
	b.WriteString(f.line(title) + "\n")
	b.WriteString(f.sep + "\n")
	for _, p := range phaseOrder {
		status, ok := phases[p.key]
		if !ok {
			continue
		}
		label := fmt.Sprintf("%s: %s", p.name, statusIcon(status))
		b.WriteString("║ " + label + "\n")
		if status == PhaseRunning && len(agents) > 0 {
			for _, name := range sortedKeys(agents) {
				line := fmt.Sprintf("  %s: %s (%s)", name, p.key, agents[name])
				b.WriteString("║" + line + "\n")
			}
		}
	}
}

// writeTail writes the blocker, when set, the elapsed time and the bottom border.
func (f dashboardFrame) writeTail(b *strings.Builder, blocker string, elapsed time.Duration) {
	if blocker != "" {
		b.WriteString(f.sep + "\n")
		b.WriteString(f.line("Blocker: "+blocker) + "\n")
	}
	b.WriteString(f.sep + "\n")
	b.WriteString(f.line("Elapsed: "+FormatElapsed(elapsed)) + "\n")
	b.WriteString(f.bot + "\n")
}

// FormatElapsed formats a duration into a human-readable string (e.g., "2m30s").
// Zero-value components are omitted.
func FormatElapsed(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60

	var parts []string
	if h > 0 {
		parts = append(parts, fmt.Sprintf("%dh", h))
	}
	if m > 0 {
		parts = append(parts, fmt.Sprintf("%dm", m))
	}
	if s > 0 {
		parts = append(parts, fmt.Sprintf("%ds", s))
	}
	if len(parts) == 0 {
		return "0s"
	}
	return strings.Join(parts, "")
}

// sortedKeys returns map keys in sorted order.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
