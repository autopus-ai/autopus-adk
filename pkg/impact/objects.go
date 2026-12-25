package impact

import (
	"regexp"
	"strings"

	"github.com/insajin/autopus-adk/pkg/jstext"
)

// object is one object literal: the keys written at its own level.
type object struct {
	line   int
	keys   []string
	spread bool
	values bool // some key has a value written out
}

var objectKey = regexp.MustCompile(`^\s*(?:"([^"]+)"|'([^']+)'|([A-Za-z_$][\w$]*))\s*(?::|$)`)

// unpacked reports a pattern that takes a value apart: const { id } = x, or
// the parameter ({ id }) => ….
func unpacked(o object, after string) bool {
	after = strings.TrimLeft(after, " \t\r\n")
	return !o.values || strings.HasPrefix(after, "=") && !strings.HasPrefix(after, "==") && !strings.HasPrefix(after, "=>")
}

// objectKeys reads the object literals of a script or JSON file. A block of
// code read as an object has no keys that matter.
func objectKeys(src string) []object {
	type open struct {
		object
		curly bool
		part  strings.Builder
	}
	var out []object
	stack := []*open{{}}
	line := 1
	take := func(o *open) {
		part := o.part.String()
		o.part.Reset()
		if strings.HasPrefix(strings.TrimSpace(part), "...") {
			o.spread = true
		}
		if m := objectKey.FindStringSubmatch(part); m != nil {
			o.keys = append(o.keys, m[1]+m[2]+m[3])
			o.values = o.values || strings.HasSuffix(m[0], ":")
		}
	}
	jstext.Scan(src, func(i int, c byte, kind jstext.Kind) bool {
		if c == '\n' {
			line++
		}
		if kind == jstext.Comment {
			return true
		}
		top := stack[len(stack)-1]
		switch {
		case kind == jstext.Text:
			top.part.WriteByte(c)
		case c == '{' || c == '[' || c == '(':
			top.part.WriteByte(' ')
			stack = append(stack, &open{object: object{line: line}, curly: c == '{'})
		case c == '}' || c == ']' || c == ')':
			if len(stack) == 1 {
				return true
			}
			if top.curly {
				take(top)
				if len(top.keys) > 0 && !unpacked(top.object, src[i+1:]) {
					out = append(out, top.object)
				}
			}
			stack = stack[:len(stack)-1]
		case c == ',' && top.curly:
			take(top)
		default:
			top.part.WriteByte(c)
		}
		return true
	})
	return out
}
