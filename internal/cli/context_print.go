package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/insajin/autopus-adk/pkg/projctx"
)

func scopeLabel(s projctx.Scope) string {
	if s == projctx.ScopeMachine {
		return "머신 전용"
	}
	return "repo"
}

// printFact prints one fact: id, scope, claim, evidence and check. Text read
// from the repository or a command's output is made printable first.
func printFact(w io.Writer, f projctx.Fact) {
	fmt.Fprintf(w, "- %s [%s, %s]\n  %s\n", f.ID, scopeLabel(f.Scope), f.Source, intakePrintable(f.Claim))
	for _, e := range f.Evidence {
		fmt.Fprintf(w, "  증거: %s\n", intakePrintable(e))
	}
	if f.Check != "" {
		fmt.Fprintf(w, "  검사: %s\n", intakePrintable(f.Check))
	}
	if f.Rung != "" {
		fmt.Fprintf(w, "  오를 수 있는 칸: %s — %s\n", rungLabel(f.Rung), intakePrintable(f.How))
	}
	if f.CheckFailed != "" {
		fmt.Fprintf(w, "  검사 실패: %s\n", intakePrintable(f.CheckFailed))
	}
	if f.Admitted != "" {
		fmt.Fprintf(w, "  들어간 경로: %s\n", admittedLabel(f.Admitted))
	}
}

func admittedLabel(by string) string {
	switch by {
	case projctx.AdmittedByProbe:
		return "다른 probe 실행에서 다시 관찰됨"
	case projctx.AdmittedByCmd:
		return "cmd 검사 통과 (--allow-cmd)"
	}
	return "사람 승인"
}

func printFactGroup(w io.Writer, title string, facts []projctx.Fact) {
	fmt.Fprintf(w, "%s: %d개\n", title, len(facts))
	for _, f := range facts {
		printFact(w, f)
	}
	fmt.Fprintln(w)
}

// printContextRun prints a scan's or probe's notes and proposals, and what
// recording did with them.
func printContextRun(w io.Writer, notes []string, proposals []projctx.Fact, rec *projctx.RecordResult, recorded bool) {
	for _, n := range notes {
		fmt.Fprintf(w, "알림: %s\n", n)
	}
	fmt.Fprintf(w, "사실 제안 %d개\n", len(proposals))
	for _, f := range proposals {
		printFact(w, f)
	}
	switch {
	case !recorded:
		fmt.Fprintln(w, "\n제안을 기록하지 않았습니다 (--no-record 또는 git 저장소 밖).")
	case rec != nil:
		for _, d := range rec.Admitted {
			fmt.Fprintf(w, "\n%s: 사람 승인 없이 들어갔습니다 (probe 실행 %d번째에서 다시 관찰됨) → %s", d.Fact.ID, len(d.Fact.Runs), d.Where)
		}
		printWarnings(w, rec.Warnings)
		fmt.Fprintf(w, "\n대기 제안으로 기록 %d개", len(rec.Recorded))
		if len(rec.Known) > 0 {
			fmt.Fprintf(w, ", 이미 들어간 사실 %d개", len(rec.Known))
		}
		if len(rec.Rejected) > 0 {
			fmt.Fprintf(w, ", 전에 거절한 제안 %d개 제외 (%s)", len(rec.Rejected), strings.Join(rec.Rejected, ", "))
		}
		if len(rec.Dropped) > 0 {
			fmt.Fprintf(w, ", 더 이상 성립하지 않는 제안 %d개 삭제", len(rec.Dropped))
		}
		fmt.Fprintf(w, ".\n%s은 바뀌지 않았습니다. `auto context approve|reject <id>`로 결정하거나 `auto context check`로 검사를 돌리세요.\n", projctx.FactsDir)
	}
}

func printProbeSteps(w io.Writer, res projctx.ProbeResult) {
	fmt.Fprintf(w, "\n관찰한 검증 (Stop hook 예산 %s)\n", res.Budget)
	for _, s := range res.Steps {
		fmt.Fprintf(w, "- %s: %s, %s\n", s.Name, intakePrintable(s.Command), contextStepResult(s))
	}
	if failed := res.FailedSteps(); len(failed) > 0 {
		fmt.Fprintf(w, "검증 명령이 실패했습니다: %s\n", strings.Join(failed, ", "))
		for _, s := range res.Steps {
			if s.Failed() {
				for _, line := range s.Tail {
					fmt.Fprintf(w, "    %s\n", intakePrintable(line))
				}
			}
		}
	}
	if res.TimedOut {
		fmt.Fprintln(w, "시간 제한에 걸려 끝까지 돌지 못했습니다; 그때까지 관찰한 내용으로 제안합니다.")
	}
	fmt.Fprintln(w)
}

func contextStepResult(s projctx.StepRun) string {
	switch {
	case s.Skipped:
		return "건너뜀 (" + s.Error + ")"
	case s.Error != "":
		return fmt.Sprintf("실패 (%s, %s)", s.Error, s.Elapsed.Round(1e7))
	}
	return fmt.Sprintf("통과 (%s)", s.Elapsed.Round(1e7))
}

func printWarnings(w io.Writer, warnings []string) {
	for _, m := range warnings {
		fmt.Fprintf(w, "\n경고: %s", intakePrintable(m))
	}
}

func printDecision(w io.Writer, action string, d projctx.DecideResult) {
	defer func() {
		printWarnings(w, d.Warnings)
		if len(d.Warnings) > 0 {
			fmt.Fprintln(w)
		}
	}()
	switch {
	case action == "reject" && d.Where == "":
		fmt.Fprintf(w, "%s 제안을 거절했습니다. %s에는 아무것도 쓰지 않았습니다.\n", d.Fact.ID, projctx.FactsDir)
	case action == "reject":
		fmt.Fprintf(w, "%s를 뺐습니다: %s\n", d.Fact.ID, d.Where)
	case d.Machine:
		fmt.Fprintf(w, "%s는 머신 전용 사실이라 repo가 아닌 이 머신에만 저장했습니다: %s\n", d.Fact.ID, d.Where)
	default:
		fmt.Fprintf(w, "%s를 승인했습니다: %s (색인 %s)\n", d.Fact.ID, d.Where, projctx.IndexFile)
	}
}

func printCheckReport(w io.Writer, rep projctx.CheckReport) {
	labels := map[string]string{projctx.ResultAdmitted: "cmd 검사 통과로 들어감 (사람 승인 없음)",
		projctx.ResultCheckFailed: "검사 실패, 들어가지 않음", projctx.ResultAwaits: "대기 (검사로는 들어가지 않음)",
		projctx.ResultNotRun: "실행 안 함", projctx.ResultOK: "여전히 성립", projctx.ResultStale: "더 이상 성립하지 않음 (stale)",
		projctx.ResultRetired: "함정이 사라져 은퇴함 (칸이 올라감)"}
	for _, o := range rep.Outcomes {
		fmt.Fprintf(w, "- %s [%s] %s: %s\n", o.ID, o.Where, labels[o.Result], intakePrintable(o.Detail))
	}
	printWarnings(w, rep.Warnings)
	if len(rep.Warnings) > 0 {
		fmt.Fprintln(w)
	}
	if len(rep.Unchecked) > 0 {
		fmt.Fprintf(w, "검사가 없는 사실 %d개 (날짜 붙은 증거만 있음): %s\n", len(rep.Unchecked), strings.Join(rep.Unchecked, ", "))
	}
	if len(rep.Outcomes) == 0 && len(rep.Unchecked) == 0 {
		fmt.Fprintln(w, "검사할 사실이 없습니다.")
	}
}
