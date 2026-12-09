package cli

import (
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

// A turn can also end on a promise with no command behind it: "I'll merge
// once the worker reports", "빌드가 끝나면 확인하겠습니다". When nothing is in
// flight and nothing is scheduled, nothing keeps that promise: a worker that
// waits on this session, or a run the session never watched, leaves it idle
// until the user asks. Measured on two weeks of transcripts (2026-11-24 to
// 2026-12-08), turn ends with no waiter whose next message came from the
// user were a "still working?" nudge 32% of the time after such a promise,
// against 17% without one; the pattern finds about half of those nudges.

// promisePattern matches a promise to act when something outside the turn
// happens: waiting on it, or a first-person future after a condition on it.
// A dot inside a token (v0.57.1, main.go) does not end the clause.
var promisePattern = regexp.MustCompile(`(?i)` +
	`기다리(?:고 있(?:습니다|어요)|는 중(?:입니다|이에요)|겠습니다|겠어요)|대기(?:하고 있(?:습니다|어요)| 중(?:입니다|이에요))` +
	`|(?:되|오|나오|들어오|끝나|마치|통과하|완료되|올라오|돌아오|도착하|병합되|머지되|배포되|게시되|푸시되|보고하|받으)(?:면|는 대로)[ ,](?:[^.\n?]|\.\S){0,60}?(?:겠습니다|겠어요|게요)` +
	`|\bwaiting (?:for|on)\b` +
	`|\b(?:I|we)(?:'ll| will)\b(?:[^.\n?]|\.\S){0,60}\b(?:once|as soon as|when|after)\b` +
	`|\b(?:once|as soon as|when (?:it|the|they|that|this))\b(?:[^.\n?]|\.\S){0,80}\b(?:I|we)(?:'ll| will)\b`)

// guessEnding marks a 겠습니다 that guesses rather than promises
// ("필요 없겠습니다", "좋겠습니다").
var guessEnding = regexp.MustCompile(`(?:없|되|좋|같|보이|야 하)겠(?:습니다|어요)$`)

// userCondition marks a promise that waits on the user: ending the turn to
// let them answer is the right stop, not a stall.
var userCondition = regexp.MustCompile(`(?i)주시면|주세요|해 주|하시면|알려 주|여쭌|(?:답변|답|결정|의견)을? 기다리` +
	`|tell me|let me know|if you|(?:once|when) you|you (?:say|choose|decide)|(?:waiting (?:for|on)|hear back from) you(?:r)?\b`)

// clauseEnds are the marks that close the clause a promise is judged in.
const clauseEnds = ".?!\n;—"

// pendingPromise returns the first promise in the message whose clause
// does not wait on the user, or "".
func pendingPromise(message string) string {
	promise, _ := pendingPromiseClause(message)
	return promise
}

// pendingPromiseClause is pendingPromise with the clause the promise stands
// in, which names what it waits on ("Waiting for the Railway deploy").
func pendingPromiseClause(message string) (promise, clause string) {
	for _, at := range promisePattern.FindAllStringIndex(message, -1) {
		start := 0
		if i := strings.LastIndexAny(message[:at[0]], clauseEnds); i >= 0 {
			_, width := utf8.DecodeRuneInString(message[i:])
			start = i + width
		}
		end := len(message)
		if i := strings.IndexAny(message[at[1]:], clauseEnds); i >= 0 {
			end = at[1] + i
		}
		match := message[at[0]:at[1]]
		if !userCondition.MatchString(message[start:end]) && !guessEnding.MatchString(match) {
			return strings.TrimSpace(match), strings.TrimSpace(message[start:end])
		}
	}
	return "", ""
}

// readableClaudeTranscript reports whether the stop came with a Claude Code
// transcript the gate can read. Codex (turn_id), omp, OpenCode and agy hand
// over none: there the gate cannot see what is in flight, so it does not
// judge a promise.
func readableClaudeTranscript(in stopHookInput) bool {
	if in.TurnID != "" || in.TranscriptPath == "" {
		return false
	}
	f, err := os.Open(in.TranscriptPath)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

func promiseReason(promise string) string {
	return "This turn ends on a promise (\"" + promise + "\"), and nothing is left to wake you when it comes due: " +
		"no background task, subagent, monitor or scheduled wakeup is in flight. A worker or session you wait on may itself be waiting on you. " +
		"If you will act on it, leave a waiter before ending the turn: the Monitor tool with an until-loop on the real condition and a deadline, " +
		"or, when another agent or session is to report, a background shell `sleep 1800` as a fallback that wakes you to check on it. " +
		"If you will not follow up, say so in one line and name what the user should check next. " +
		"Set AUTOPUS_WAITER_STOP=off to disable this check."
}
