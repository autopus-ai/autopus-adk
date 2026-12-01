package projctx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/insajin/autopus-adk/pkg/adapter"
	"github.com/insajin/autopus-adk/pkg/harnessfb"
)

// Other platforms read the index from their own always-loaded surface:
// Codex and OpenCode from AGENTS.md, Antigravity from GEMINI.md (the root
// documents the adapters manage between AUTOPUS markers), OMP from an
// alwaysApply rule in .omp/rules.
const (
	contextBegin = "<!-- AUTOPUS:CONTEXT:BEGIN -->"
	contextEnd   = "<!-- AUTOPUS:CONTEXT:END -->"
	// OMPRuleFile is the OMP rule; files without the autopus- prefix in
	// .omp/rules are left alone by `auto update`.
	OMPRuleFile = ".omp/rules/project-context.md"
)

// rootDocs are the root documents that carry the index block.
var rootDocs = []string{"AGENTS.md", "GEMINI.md"}

const ompHeader = `---
description: Index of this project's context facts (auto context); read a fact's file when your change touches it
alwaysApply: true
---

`

// syncPlatforms brings the other platforms' surfaces of one work tree in
// line with its facts. A root document gets the index block only when an
// adapter manages it (it has the AUTOPUS markers), and only the repository
// facts: it is committed. The OMP rule is written only where OMP is set up
// (.omp exists) and, like the Claude rule, owns itself by its marker. docs
// false leaves the committed root documents alone.
func syncPlatforms(worktree string, repo, machine []Fact, docs bool) error {
	lines := ""
	if len(repo) > 0 {
		lines = "## Project context\n\nFacts that change what you do in this repository (`auto context`); read a fact's file before acting on it.\n\n" +
			indexLines(repo, FactsDir+"/")
	}
	var errs []string
	for _, doc := range rootDocs {
		if !docs {
			break
		}
		if err := syncDocBlock(worktree, doc, lines); err != nil {
			errs = append(errs, doc+": "+err.Error())
		}
	}
	if info, err := os.Lstat(filepath.Join(worktree, ".omp")); err == nil && info.IsDir() {
		content := ruleBody(worktree, OMPRuleFile, repo, machine)
		if content != "" {
			content = ompHeader + content
		}
		if err := harnessfb.SyncOwnedRule(worktree, OMPRuleFile, "", content); err != nil {
			errs = append(errs, OMPRuleFile+": "+err.Error())
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// syncDocBlock writes lines into doc's context block, right after the
// adapter's section, or removes the block when lines is empty. A block a
// person edited (its marker no longer matches) is left as it is.
func syncDocBlock(worktree, doc, lines string) error {
	data, err := harnessfb.ReadFile(worktree, doc)
	if err != nil {
		return nil // no root document (or not a regular file): nothing to do
	}
	text := string(data)
	end := strings.Index(text, adapter.MarkerEnd)
	managed := strings.Contains(text, adapter.MarkerBegin) && end >= 0
	var block string
	if lines != "" {
		block = contextBegin + "\n" + harnessfb.Mark(lines) + contextEnd
	}
	next := text
	if b := strings.Index(text, contextBegin); b >= 0 {
		e := strings.Index(text[b:], contextEnd)
		if e < 0 {
			return nil // a broken block: a person's to fix
		}
		inner := strings.TrimPrefix(text[b+len(contextBegin):b+e], "\n")
		if !harnessfb.Marked(inner) {
			return nil
		}
		after := text[b+e+len(contextEnd):]
		if block == "" {
			next = strings.TrimSuffix(text[:b], "\n\n") + after // undo the insertion below
		} else {
			next = text[:b] + block + after
		}
	} else if block != "" && managed {
		// A new block goes only into a document an adapter manages; an
		// existing block of ours is kept in step even after the adapter's
		// section is gone (a platform removed).
		cut := end + len(adapter.MarkerEnd)
		next = text[:cut] + "\n\n" + block + text[cut:]
	}
	if next == text {
		return nil
	}
	return harnessfb.WriteFile(worktree, doc, []byte(next))
}
