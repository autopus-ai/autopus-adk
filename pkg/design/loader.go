package design

import (
	"os"
	"path/filepath"
	"strings"
)

// designFile is the design file every project may have.
const designFile = "DESIGN.md"

// @AX:ANCHOR [AUTO]: Public design context loader used by design CLI, review prompt, and verify flow.
// @AX:REASON: It owns safe source resolution, skip semantics, and summary construction before prompt injection.
func LoadContext(root string, opts Options) (Context, error) {
	if !opts.Enabled {
		return Context{SkipReason: SkipDisabled}, nil
	}
	maxLines := opts.MaxContextLines
	if maxLines <= 0 {
		maxLines = DefaultMaxContextLines
	}

	var diagnostics []Diagnostic
	for _, configured := range opts.Paths {
		data, rel, diag := readDesignPath(root, configured)
		if diag != nil {
			diagnostics = append(diagnostics, *diag)
			continue
		}
		refs := []string{designFile}
		if rel == designFile {
			refs = parseSourceOfTruth(string(data))
		}
		ctx := compose(root, rel, string(data), refs, maxLines)
		ctx.Diagnostics = append(diagnostics, ctx.Diagnostics...)
		return ctx, nil
	}

	designAbs, diag := ResolveDesignPath(root, designFile)
	if diag == nil {
		data, diag := readLocalDesignFile(root, designAbs)
		if diag != nil {
			diagnostics = append(diagnostics, *diag)
			data = nil
		}
		if data != nil {
			ctx := compose(root, relPath(root, designAbs), string(data), parseSourceOfTruth(string(data)), maxLines)
			ctx.Diagnostics = append(diagnostics, ctx.Diagnostics...)
			return ctx, nil
		}
	}
	if diag != nil && diag.Category != CategoryMissingPath {
		diagnostics = append(diagnostics, *diag)
	}

	// @AX:NOTE [AUTO]: Fallback path is the canonical project design knowledge location.
	data, rel, fdiag := readDesignPath(root, ".autopus/project/design.md")
	if fdiag == nil {
		ctx := compose(root, rel, string(data), nil, maxLines)
		ctx.Diagnostics = diagnostics
		return ctx, nil
	}
	if fdiag.Category != CategoryMissingPath {
		diagnostics = append(diagnostics, *fdiag)
	}
	return Context{Diagnostics: diagnostics, SkipReason: SkipMissing}, nil
}

func isPromptReadableSourceRef(path string) bool {
	if hasGlobMeta(path) {
		return false
	}
	return allowedDesignExts[strings.ToLower(filepath.Ext(path))]
}

// compose is the design file at path, then the first readable one of refs.
// The design file states what holds now, so it always comes first and gets
// at least half of the lines; the other references are only named. Where the
// configuration names another design file, DESIGN.md is its reference, and
// its principles hold when that file has none.
func compose(root, path, content string, refs []string, maxLines int) Context {
	ctx := Context{Found: true, SourcePath: path, MaxLines: maxLines}
	refPath, reference := "", ""
	var unread []Omission
	seen := map[string]bool{path: true}
	for _, ref := range refs {
		if !isPromptReadableSourceRef(ref) {
			continue
		}
		data, rel, diag := readDesignPath(root, ref)
		if diag != nil {
			if path == designFile || diag.Category != CategoryMissingPath {
				ctx.Diagnostics = append(ctx.Diagnostics, *diag)
			}
			continue
		}
		if seen[rel] {
			continue
		}
		seen[rel] = true
		if refPath == "" {
			refPath, reference = rel, string(data)
		} else {
			unread = append(unread, Omission{Path: rel, Sections: []string{"the whole file"}})
		}
	}
	if path == designFile {
		ctx.BaselinePath = refPath
	}
	if ctx.Principles = strings.Join(summarize(content, 0, true).principles, "\n"); ctx.Principles != "" {
		ctx.PrinciplesPath = path
	}
	keep := ctx.Principles == "" && refPath == designFile
	limit := maxLines
	if refPath != "" {
		limit = max(maxLines-maxLines/2, maxLines-summarize(reference, maxLines, keep).size())
	}
	own := summarize(content, limit, true)
	ctx.add(path, own)
	ctx.Summary = own.text()
	if refPath != "" {
		ref := summarize(reference, max(maxLines-own.size(), 0), keep)
		if keep && len(ref.principles) > 0 {
			ctx.Principles, ctx.PrinciplesPath = strings.Join(ref.principles, "\n"), refPath
		}
		if ref.size() > 0 {
			ctx.Summary += "\n\nReference: " + refPath + "\n\n" + ref.text()
		}
		ctx.add(refPath, ref)
	}
	ctx.Omitted = append(ctx.Omitted, unread...)
	return ctx
}

func (c *Context) add(path string, s summary) {
	if len(s.omitted) > 0 {
		c.Omitted = append(c.Omitted, Omission{Path: path, Sections: s.omitted})
	}
}

func readDesignPath(root, path string) (data []byte, rel string, diag *Diagnostic) {
	abs, diag := ResolveDesignPath(root, path)
	if diag != nil {
		return nil, "", diag
	}
	data, diag = readLocalDesignFile(root, abs)
	return data, relPath(root, abs), diag
}

func readLocalDesignFile(root, abs string) ([]byte, *Diagnostic) {
	unreadable := &Diagnostic{Path: relPath(root, abs), Category: CategoryUnreadable, Message: "the file cannot be read"}
	info, err := os.Stat(abs)
	if err != nil || !info.Mode().IsRegular() {
		return nil, unreadable
	}
	if info.Size() > MaxLocalContextBytes {
		return nil, &Diagnostic{Path: relPath(root, abs), Category: CategoryBodyTooLarge, Message: "design context exceeds local byte limit"}
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, unreadable
	}
	sanitized := sanitizeImportContent(string(data))
	if sanitized.Rejected {
		return nil, &Diagnostic{Path: relPath(root, abs), Category: CategoryUnsafeContent, Message: strings.Join(sanitized.Reasons, ",")}
	}
	return []byte(normalizeText(sanitized.Content)), nil
}

// normalizeText drops a byte order mark and carriage returns, which hide
// front matter and headings from the line patterns.
func normalizeText(s string) string {
	return strings.ReplaceAll(strings.TrimPrefix(s, "\ufeff"), "\r\n", "\n")
}
