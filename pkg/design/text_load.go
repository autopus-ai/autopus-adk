package design

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

const (
	// A screen has grown when it shows at least growthChars more characters
	// and at least growthPercent more than before: a renamed button or a
	// fixture's longer name is not worth a report.
	growthChars   = 40
	growthPercent = 50
	maxTextBytes  = 4 << 20
)

// ErrNothingCompared means no screen was captured both before and after, so
// the report proves nothing about growth.
var ErrNothingCompared = errors.New("no screen has a .txt capture in both directories: capture the same names before and after")

// ScreenText is how many characters a screen shows, spaces aside; -1 is a
// screen that was not captured.
type ScreenText struct {
	Screen string `json:"screen"`
	Before int    `json:"before"`
	After  int    `json:"after"`
	Grown  bool   `json:"grown"`
}

type TextLoad struct {
	Screens []ScreenText `json:"screens"`
}

// CompareText counts the visible text saved as <screen>.txt in two
// directories. Without before it only counts.
func CompareText(before, after string) (TextLoad, error) {
	now, err := textCounts(after)
	if err != nil {
		return TextLoad{}, err
	}
	if len(now) == 0 {
		return TextLoad{}, fmt.Errorf("%s holds no .txt capture", after)
	}
	old := map[string]int{}
	if before != "" {
		if old, err = textCounts(before); err != nil {
			return TextLoad{}, err
		}
	}
	names := map[string]bool{}
	var out TextLoad
	compared := false
	for _, set := range []map[string]int{old, now} {
		for name := range set {
			if names[name] {
				continue
			}
			names[name] = true
			s := ScreenText{Screen: name, Before: -1, After: -1}
			if n, ok := old[name]; ok {
				s.Before = n
			}
			if n, ok := now[name]; ok {
				s.After = n
			}
			if s.Before >= 0 && s.After >= 0 {
				compared = true
				more := s.After - s.Before
				s.Grown = more >= growthChars && more*100 >= s.Before*growthPercent
			}
			out.Screens = append(out.Screens, s)
		}
	}
	slices.SortFunc(out.Screens, func(a, b ScreenText) int { return strings.Compare(a.Screen, b.Screen) })
	if before != "" && !compared {
		return out, ErrNothingCompared
	}
	return out, nil
}

func textCounts(dir string) (map[string]int, error) {
	out := map[string]int{}
	err := filepath.WalkDir(dir, func(file string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, file)
		name, isText := strings.CutSuffix(filepath.ToSlash(rel), ".txt")
		if !isText || !e.Type().IsRegular() {
			return nil
		}
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(f, maxTextBytes+1))
		_ = f.Close()
		if err != nil {
			return err
		}
		if len(data) > maxTextBytes {
			return fmt.Errorf("%s is larger than %d bytes", rel, maxTextBytes)
		}
		for _, r := range string(data) {
			if !unicode.IsSpace(r) {
				out[name]++
			}
		}
		if _, ok := out[name]; !ok {
			out[name] = 0
		}
		return nil
	})
	return out, err
}

func (t TextLoad) Markdown() string {
	var sb strings.Builder
	sb.WriteString("## Visible Text\n\n| Screen | Before | After | Change |\n|---|---:|---:|---|\n")
	count := func(n int) string {
		if n < 0 {
			return "-"
		}
		return fmt.Sprint(n)
	}
	grown := 0
	for _, s := range t.Screens {
		change := ""
		switch {
		case s.Before < 0:
			change = "not captured before"
		case s.After < 0:
			change = "not captured after"
		default:
			change = fmt.Sprintf("%+d", s.After-s.Before)
			if s.Grown {
				grown++
				change += " **grew**"
			}
		}
		fmt.Fprintf(&sb, "| %s | %s | %s | %s |\n", strings.ReplaceAll(s.Screen, "|", "\\|"), count(s.Before), count(s.After), change)
	}
	if grown > 0 {
		fmt.Fprintf(&sb, "\n%d screen(s) show much more text than before. Replace sentences with numbers, states or controls, move rules behind \"?\" or \"Details\", or say why the text must show.\n", grown)
	}
	return sb.String()
}

func (t TextLoad) JSON() ([]byte, error) {
	data, err := json.MarshalIndent(t, "", "  ")
	return append(data, '\n'), err
}
