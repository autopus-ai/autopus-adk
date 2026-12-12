package procguard

import (
	"regexp"
	"strings"
)

// varRe matches a word that starts with a parameter expansion: $name,
// ${name}, ${name[@]} and the like.
var varRe = regexp.MustCompile(`^\$\{?([A-Za-z_][A-Za-z0-9_]*)`)

// classifyKill reads kill's options the way the bash and zsh builtins do:
// -l or -L lists signals; one signal spec (-SIG, -N, -s SIG or -n N) may
// come first, then `--`; every later word is a pid operand, so a `-N` there
// is a process group.
func classifyKill(args []word, s scope) Verdict {
	i, signal := 0, ""
	if len(args) > 0 && !args[0].sub {
		switch a := args[0].text; {
		case a == "-l" || a == "-L":
			return Verdict{}
		case a == "-s" || a == "-n":
			i = 2
			if len(args) > 1 {
				signal = args[1].text
			}
		case a == "--":
		case strings.HasPrefix(a, "-"):
			i, signal = 1, strings.TrimPrefix(a[1:], "SIG")
		}
	}
	if i < len(args) && !args[i].sub && args[i].text == "--" {
		i++
	}
	if signal == "0" {
		// Signal 0 only asks whether the process exists.
		return Verdict{}
	}
	operands := args[min(i, len(args)):]
	if len(operands) == 0 && s.feeder != "" {
		return deny(s.feeder + " kill")
	}
	for _, op := range operands {
		if v := classifyOperand(op, s); v.Deny {
			return v
		}
	}
	return Verdict{}
}

// classifyOperand denies a pid operand that may name another session's
// process.
func classifyOperand(op word, s scope) Verdict {
	if f := findInWord(op, s.depth); f != "" {
		return deny("kill $(" + f + " …)")
	}
	t := op.text
	switch {
	case op.sub:
		// A substitution that runs no finder, such as $(cat pidfile).
		if s.feeder != "" {
			return deny(s.feeder + " kill")
		}
		return Verdict{}
	case t == "0":
		return deny("kill 0")
	case strings.HasPrefix(t, "-"):
		return deny("kill " + t)
	case isDigits(t) || strings.HasPrefix(t, "%"):
		return Verdict{}
	}
	if m := varRe.FindStringSubmatch(t); m != nil {
		if f, ok := s.tainted[m[1]]; ok {
			return deny("kill $" + m[1] + " (set from " + f + ")")
		}
	}
	if s.feeder != "" {
		// xargs, find or parallel fills this operand from its input.
		return deny(s.feeder + " kill")
	}
	return Verdict{}
}

func isDigits(t string) bool {
	return t != "" && strings.Trim(t, "0123456789") == ""
}
