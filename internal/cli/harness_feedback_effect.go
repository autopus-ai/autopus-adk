package cli

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Keep the comparison anchored to each approval, including those older
// than the general report window. Apply the same platform filter to both.
func harnessEffects(root string, platform ...string) ([]harnessfb.Effect, error) {
	cands, err := harnessfb.LoadCandidates(root)
	if err != nil {
		return nil, err
	}
	approved := harnessfb.Approved(root, cands)
	if len(approved) == 0 {
		return nil, nil
	}
	// Read from before the earliest approval, so an old rule keeps the
	// sessions it is compared against.
	since := harnessNow()
	for _, c := range approved {
		if c.Decided != nil && c.Decided.Before(since) {
			since = *c.Decided
		}
	}
	sessions, err := harnessfb.LoadSessions(root, since.Add(-harnessfb.EffectBaseline))
	if err != nil {
		return nil, err
	}
	if len(platform) > 0 {
		sessions = filterHarnessPlatform(sessions, platform[0])
	}
	return harnessfb.MeasuredEffects(root, sessions, approved)
}

func printHarnessEffects(w io.Writer, effects []harnessfb.Effect) {
	if len(effects) == 0 {
		return
	}
	fmt.Fprintln(w, "\n승인한 규칙의 효과 (승인 전 30일 → 승인 후 전체, 확인된 오탐 제외)")
	for _, e := range effects {
		if e.Cause != "" {
			fmt.Fprintf(w, "  원인 %s · 원인을 명시한 세션 기준\n", controlFree(e.Cause))
		}
		minutes := ""
		if e.Before.Sessions > 0 && e.After.Sessions > 0 && (e.Before.Seconds > 0 || e.After.Seconds > 0) {
			minutes = fmt.Sprintf(", 세션당 %.1f분 → %.1f분", e.Before.PerSession()/60, e.After.PerSession()/60)
		}
		fmt.Fprintf(w, "- %s (%s): 나온 세션 %s → %s%s — %s (전 %d개, 후 %d개 세션)\n",
			controlFree(e.ID), controlFree(e.Pattern), sessionRate(e.Before), sessionRate(e.After), minutes, e.Verdict, e.Before.Sessions, e.After.Sessions)
		fmt.Fprintf(w, "  재발 신호 세션 %d/%d → %d/%d", e.Before.Hits, e.Before.Sessions, e.After.Hits, e.After.Sessions)
		if e.CaseChange != nil {
			fmt.Fprintf(w, ", 발생 %d건 → %d건 (%+d건)", e.Before.Cases, e.After.Cases, *e.CaseChange)
		}
		if e.FalsePositiveRate == nil {
			fmt.Fprintln(w, " · 오탐률 측정 불가 (판정 표본 없음)")
		} else {
			fmt.Fprintf(w, " · 오탐 %d/%d (%.1f%%)\n", e.FalsePositives, e.Assessed, (*e.FalsePositiveRate)*100)
		}
		for _, a := range e.Assessments {
			fmt.Fprintf(w, "    %s %s — %s\n", controlFree(a.SessionID), a.Verdict, controlFree(a.Evidence))
		}
		for _, r := range e.Recommendations {
			fmt.Fprintf(w, "  정리 제안 (사람 승인 필요) %s\n", r.Reason)
		}
	}
}

func sessionRate(w harnessfb.Window) string {
	if w.Sessions == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.0f%%", 100*w.Rate())
}

// controlFree drops control characters, so recorded text cannot move the
// terminal's cursor or change its colors.
func controlFree(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}
