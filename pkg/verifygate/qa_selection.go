package verifygate

import (
	"context"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
)

// QASelection reports how much of the suite runs. Unverified names inputs
// for which no explicit coverage is known, even when the full suite passes.
type QASelection struct {
	HighRisk   bool     `json:"high_risk"`
	Surface    bool     `json:"user_surface"`
	Mapped     bool     `json:"mapped"`
	Reason     string   `json:"reason"`
	Total      int      `json:"total"`
	Selected   int      `json:"selected"`
	Unverified []string `json:"unverified,omitempty"`
	// Include indexes the exec jobs in their original order. Nil means all.
	Include []bool `json:"-"`
}

// ChangedQA rechecks the live tree instead of trusting a path list from
// another command. Removed and renamed inputs can hide the affected feature.
func ChangedQA(ctx context.Context, root string, paths [][]string) QASelection {
	top, changed, ok := StopChanges(ctx, root)
	if !ok || headCommit(ctx, root) == "" {
		return allQA(paths, "unverified change base")
	}
	dir, err := filepath.EvalSymlinks(root)
	if err != nil || dir != top {
		return allQA(paths, "unverified project root")
	}
	return selectQA(top, changed, paths)
}

func allQA(paths [][]string, reason string) QASelection {
	return QASelection{Total: len(paths), Selected: len(paths), Reason: reason}
}

func selectQA(root string, changed []string, paths [][]string) QASelection {
	if len(changed) == 0 {
		return allQA(paths, "no changed inputs")
	}
	result := allQA(paths, "all cases apply")
	result.HighRisk = QARisk(changed)
	result.Surface = QASurface(changed)
	for _, file := range changed {
		if !regularQAInput(root, file) {
			result.Unverified = append(result.Unverified, file)
		}
	}
	if len(result.Unverified) > 0 {
		result.Reason = "deleted, renamed or unavailable inputs"
		return result
	}
	include := make([]bool, len(paths))
	covered := make(map[string]string)
	for i, rules := range paths {
		include[i] = len(rules) == 0
		for _, rule := range rules {
			if !validQAPath(root, rule) {
				result.Reason = "invalid or stale mapping"
				result.Unverified = changed
				return result
			}
			for _, file := range changed {
				if rule != file && !(strings.HasSuffix(rule, "/") && strings.HasPrefix(file, rule)) {
					continue
				}
				if prior := covered[file]; prior != "" && prior != rule {
					result.Reason = "overlapping mappings"
					result.Unverified = changed
					return result
				}
				covered[file] = rule
				include[i] = true
			}
		}
	}
	for _, file := range changed {
		if covered[file] == "" {
			result.Unverified = append(result.Unverified, file)
		}
	}
	result.Mapped = len(result.Unverified) == 0
	switch {
	case result.HighRisk:
		result.Reason = "high risk"
	case len(result.Unverified) > 0:
		result.Reason = "unmapped input"
	default:
		for _, f := range changed {
			if sharedQAInput(f) {
				result.Reason = "shared input"
				return result
			}
		}
		selected := 0
		for _, ok := range include {
			if ok {
				selected++
			}
		}
		if selected < len(paths) {
			result.Selected = selected
			result.Include = include
			result.Reason = "mapped changes and always-run cases"
		}
	}
	return result
}

func regularQAInput(root, file string) bool {
	info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(file)))
	return err == nil && info.Mode().IsRegular()
}

func validQAPath(root, rule string) bool {
	rel := strings.TrimSuffix(rule, "/")
	if rel == "." || !fs.ValidPath(rel) || strings.ContainsAny(rel, "\\:*?[]") || strings.TrimSpace(rule) != rule {
		return false
	}
	full, err := adapter.SafeWorkspacePath(root, filepath.FromSlash(rel))
	if err != nil {
		return false
	}
	info, err := os.Lstat(full)
	if err != nil {
		return false
	}
	if strings.HasSuffix(rule, "/") {
		return info.IsDir()
	}
	return info.Mode().IsRegular()
}

func sharedQAInput(file string) bool {
	if !IsSource(file) {
		return true
	}
	switch path.Base(file) {
	case "build.rs", "conftest.py", "__init__.py":
		return true
	}
	return qaPathMatch([]string{file}, func(word string) bool {
		switch word {
		case "shared", "common", "contracts", "schema", "config", "migrations", "middleware", "generated":
			return true
		}
		return false
	})
}
