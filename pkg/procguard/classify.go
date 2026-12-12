package procguard

import (
	"maps"
	"slices"

	"github.com/insajin/autopus-adk/pkg/diskgate"
)

// Verdict is what Classify found. Match names the refused form, such as
// "pkill" or "kill $(pgrep …)", and is empty when Deny is false.
type Verdict struct {
	Deny  bool
	Match string
}

// killers end processes; reached through xargs, find -exec or parallel they
// take their targets from the input.
var killers = []string{"kill", "pkill", "killall"}

// scope is what a command is read with: the variables set from a finder in
// the same command line, the wrapper that feeds it operands ("" for none),
// and the nesting depth of `sh -c` scripts.
type scope struct {
	tainted map[string]string
	feeder  string
	depth   int
}

// Classify reports whether line ends processes it may not own: pkill or
// killall; kill of a pid from pgrep, pidof, ps, lsof or fuser, directly or
// through a variable set from one in the same line; kill 0 or of a negative
// pid (a process group); kill fed by xargs, find -exec or parallel; and the
// same inside `sh -c`, eval, wrappers such as env or sudo, subshells and
// substitutions. kill of a literal pid, of "$pid", of $!, of
// "$(cat pidfile)", kill -0 and kill -l are allowed.
func Classify(line string) Verdict {
	return classifyScript(line, scope{tainted: map[string]string{}})
}

func classifyScript(line string, s scope) Verdict {
	cmds := parseLine(line)
	tainted := maps.Clone(s.tainted)
	taint(cmds, tainted, s.depth)
	s.tainted = tainted
	return classifyCommands(cmds, s)
}

func classifyCommands(cmds []command, s scope) Verdict {
	for k, c := range cmds {
		if v := classifyCommand(c.words, s); v.Deny {
			return v
		}
		if v := classifyStdinScript(cmds, k, s); v.Deny {
			return v
		}
		inner := scope{tainted: s.tainted, depth: s.depth}
		for _, w := range c.words {
			if w.sub {
				if v := classifyCommands(w.subs, inner); v.Deny {
					return v
				}
			}
		}
	}
	return Verdict{}
}

func classifyCommand(words []word, s scope) Verdict {
	rest, feeder := strip(words)
	if len(rest) == 0 {
		return Verdict{}
	}
	if feeder != "" {
		s.feeder = feeder
	}
	n, args := name(rest[0]), rest[1:]
	switch {
	case feeder != "" && slices.Contains(killers, n):
		// xargs appends its input to whatever operands kill already has.
		return deny(feeder + " " + n)
	case n == "pkill" || n == "killall":
		return deny(n)
	case n == "kill":
		return classifyKill(args, s)
	case n == "parallel":
		for _, a := range args {
			if slices.Contains(killers, name(a)) {
				return deny("parallel " + name(a))
			}
		}
	case n == "find":
		return classifyFind(args, s)
	case n == "trap":
		if script, ok := trapAction(args); ok && s.depth < maxDepth {
			return classifyScript(script, scope{tainted: s.tainted, feeder: s.feeder, depth: s.depth + 1})
		}
	case diskgate.IsShell(n) || n == "eval":
		if script, ok := scriptOf(n, args); ok && s.depth < maxDepth {
			return classifyScript(script, scope{tainted: s.tainted, feeder: s.feeder, depth: s.depth + 1})
		}
	}
	return Verdict{}
}

// findActions run a command per file find selects.
var findActions = []string{"-exec", "-execdir", "-ok", "-okdir"}

// classifyFind denies kill run by find for the paths or pids it selects,
// and reads any other command it runs as fed by find.
func classifyFind(args []word, s scope) Verdict {
	for k := 0; k < len(args); k++ {
		if args[k].sub || !slices.Contains(findActions, args[k].text) || k+1 >= len(args) {
			continue
		}
		end := k + 1
		for end < len(args) && args[end].text != ";" && args[end].text != "+" {
			end++
		}
		if n := name(args[k+1]); slices.Contains(killers, n) {
			return deny("find " + args[k].text + " " + n)
		}
		fed := scope{tainted: s.tainted, feeder: "find " + args[k].text, depth: s.depth}
		if v := classifyCommand(args[k+1:end], fed); v.Deny {
			return v
		}
		k = end
	}
	return Verdict{}
}

func deny(match string) Verdict { return Verdict{Deny: true, Match: match} }
