package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/insajin/autopus-adk/pkg/qa/intent"
)

type qaIntentAnswerOptions struct {
	ProjectDir  string
	Recommended bool
	Asked       bool
	JSONOut     bool
	Format      string
}

// qaIntentAnswerPayload is the JSON data of an answer run.
type qaIntentAnswerPayload struct {
	ID        string            `json:"id"`
	Questions []intent.Question `json:"questions"`
	Open      []string          `json:"open"`
}

func newQAIntentAnswerCmd() *cobra.Command {
	var opts qaIntentAnswerOptions
	cmd := &cobra.Command{
		Use:   "answer <ID> [Q1=<n> ...]",
		Short: "Record the answers to an intent's questions",
		Long: "Records which option was chosen for each question in questions.json. Options are numbered " +
			"from 1, as `auto qa intent` prints them. Each answer records who chose it: user when the command " +
			"runs at an interactive terminal, or when --asked says the person chose these options in the " +
			"question tool and the agent is relaying them; agent otherwise (an agent picking for the person). " +
			"--recommended answers every question still open with its recommended option and records that nobody " +
			"chose it. Scenario generation reads the answers; `auto qa go` will not generate while a question is " +
			"open unless --auto is given.",
		Args:          cobra.MinimumNArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runQAIntentAnswer(cmd, args[0], args[1:], opts)
		},
	}
	cmd.Flags().BoolVar(&opts.Recommended, "recommended", false, "Answer every open question with its recommended option")
	cmd.Flags().BoolVar(&opts.Asked, "asked", false, "The person chose these options (asked in the question tool); record them as the user's")
	cmd.Flags().StringVar(&opts.ProjectDir, "project-dir", ".", "Project directory")
	addJSONFlags(cmd, &opts.JSONOut, &opts.Format)
	return cmd
}

func runQAIntentAnswer(cmd *cobra.Command, id string, pairs []string, opts qaIntentAnswerOptions) error {
	jsonMode, err := resolveJSONMode(opts.JSONOut, opts.Format)
	if err != nil {
		return err
	}
	fail := func(cause error) error {
		if jsonMode {
			return writeJSONResultAndExit(cmd, jsonStatusError, cause, intent.ErrorCode(cause), nil, nil, nil)
		}
		return cause
	}
	picks, err := parseQAIntentPicks(pairs)
	if err != nil {
		return fail(err)
	}
	if len(picks) == 0 && !opts.Recommended {
		return fail(&intent.Error{Code: intent.CodeAnswerInvalid, Message: "give answers such as Q1=2, or --recommended"})
	}
	var questions []intent.Question
	if len(picks) > 0 {
		if questions, err = intent.Answer(opts.ProjectDir, id, picks, qaIntentAnswerer(cmd, opts.Asked)); err != nil {
			return fail(err)
		}
	}
	if opts.Recommended {
		if questions, err = intent.AnswerRecommended(opts.ProjectDir, id); err != nil {
			return fail(err)
		}
	}
	payload := qaIntentAnswerPayload{ID: id, Questions: questions, Open: []string{}}
	for _, q := range intent.Open(questions) {
		payload.Open = append(payload.Open, q.ID)
	}
	if jsonMode {
		return writeJSONResult(cmd, jsonStatusOK, payload, nil, nil)
	}
	writeQAIntentAnswerText(cmd.OutOrStdout(), payload, opts.ProjectDir)
	return nil
}

// qaIntentAnswerer records who picked the answers: the person when the
// process's own stdin is an interactive terminal or the agent relays the
// person's choice with --asked, an agent otherwise. An agent choosing for the
// person must not be recorded as the person's decision. Like every hook-side
// check this is not a security boundary: --asked is the agent's own claim, and
// it keeps an honest agent's picks from reading as the person's.
func qaIntentAnswerer(cmd *cobra.Command, asked bool) string {
	if asked {
		return intent.AnsweredByUser
	}
	if f, ok := cmd.InOrStdin().(*os.File); ok && f == os.Stdin && composeTTYProbe() {
		return intent.AnsweredByUser
	}
	return intent.AnsweredByAgent
}

// parseQAIntentPicks reads Q1=2 pairs into zero-based option indexes.
func parseQAIntentPicks(pairs []string) (map[string]int, error) {
	picks := map[string]int{}
	for _, pair := range pairs {
		qid, value, ok := strings.Cut(pair, "=")
		n, err := strconv.Atoi(value)
		if !ok || strings.TrimSpace(qid) == "" || err != nil {
			return nil, &intent.Error{Code: intent.CodeAnswerInvalid, Message: fmt.Sprintf("%q is not Q<id>=<option number>", pair)}
		}
		picks[strings.TrimSpace(qid)] = n - 1
	}
	return picks, nil
}

func writeQAIntentAnswerText(out io.Writer, payload qaIntentAnswerPayload, projectDir string) {
	for _, q := range payload.Questions {
		answer := "open"
		if q.Answer != nil {
			answer = fmt.Sprintf("%d. %s (%s)", *q.Answer+1, q.Options[*q.Answer], q.AnsweredBy)
		}
		fmt.Fprintf(out, "  %s (%s) %s\n", q.ID, q.Criterion, answer)
	}
	if len(payload.Open) > 0 {
		fmt.Fprintf(out, "still open: %s\n", strings.Join(payload.Open, ", "))
		return
	}
	fmt.Fprintf(out, "next: auto qa go %s --project-dir %s\n", payload.ID, projectDir)
}
