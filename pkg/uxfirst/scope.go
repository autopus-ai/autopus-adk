package uxfirst

import (
	"path"
	"slices"
	"strings"

	"github.com/insajin/autopus-adk/pkg/checklist"
	"github.com/insajin/autopus-adk/pkg/spec/gates"
)

// Directories whose UI files are screens in most frameworks.
var screenDirs = []string{"screens", "pages", "views", "routes"}

// Directories of UI building blocks, layouts and test support, beside the
// test directories gates.IsTestPath already knows (matched ignoring case;
// a directory ending in Tests, such as AppUITests, is test code too).
// Ignored output directories (node_modules, dist) never show up as new
// files in git status.
var nonScreenDirs = []string{"components", "component", "stories", "__mocks__", "androidTest", "layouts", "partials",
	"spec", "e2e", "cypress", "playwright", "fixtures", "__fixtures__", "integration_test"}

// Next.js app router files beside page.* that are not screens.
var nextSpecial = []string{"layout", "loading", "error", "not-found", "template", "default", "route", "head",
	"global-error", "middleware", "instrumentation"}

// Server-side template extensions; a new one under a screen directory is a page.
var templateExts = []string{".html", ".erb", ".haml", ".slim", ".hbs", ".ejs", ".pug", ".twig", ".jinja", ".njk", ".liquid",
	".mustache", ".jsp"}

// IsScreen reports whether the project-relative file is a screen. Globs,
// when given, replace the framework defaults; tests, stories and other
// non-screen files are excluded either way. webUI answers whether a .js or
// .ts file belongs to a package with a UI framework.
func IsScreen(file string, globs []string, webUI func(string) bool) bool {
	file = path.Clean(strings.TrimPrefix(file, "./"))
	if notScreen(file) {
		return false
	}
	if len(globs) > 0 {
		return slices.ContainsFunc(globs, func(g string) bool { return checklist.MatchGlob(g, file) })
	}
	return defaultScreen(file, webUI)
}

func notScreen(file string) bool {
	base := path.Base(file)
	lower := strings.ToLower(base)
	// A leading underscore marks partials and Next.js _app/_document, but a
	// React Router flat route module (_index.tsx) is a screen.
	if (strings.HasPrefix(base, "_") && !hasDir(file, "routes")) || strings.HasPrefix(base, ".") || strings.HasSuffix(lower, ".d.ts") {
		return true
	}
	if testOrStory(file) {
		return true
	}
	return slices.ContainsFunc(dirs(file), func(d string) bool {
		return strings.HasSuffix(d, "Tests") || slices.ContainsFunc(nonScreenDirs, func(n string) bool { return strings.EqualFold(n, d) })
	})
}

// testOrStory reports a file that shows or checks UI without being any.
func testOrStory(file string) bool {
	if gates.IsTestPath(file) {
		return true
	}
	base := path.Base(file)
	lower := strings.ToLower(base)
	for _, mark := range []string{".stories.", ".story.", ".e2e."} {
		if strings.Contains(lower, mark) {
			return true
		}
	}
	for _, suffix := range []string{"Test.kt", "Tests.kt", "Test.swift", "Tests.swift", "Preview.swift", "Previews.swift"} {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}
	return false
}

func dirs(file string) []string {
	d := path.Dir(file)
	if d == "." {
		return nil
	}
	return strings.Split(d, "/")
}

// hasDir reports a directory named one of names, ignoring case (Pages/,
// Screens/ and pages/ are the same convention).
func hasDir(file string, names ...string) bool {
	return slices.ContainsFunc(dirs(file), func(d string) bool {
		return slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, d) })
	})
}

func defaultScreen(file string, webUI func(string) bool) bool {
	base := path.Base(file)
	ext := strings.ToLower(path.Ext(base))
	stem := strings.TrimSuffix(base, path.Ext(base))
	switch ext {
	case ".svelte":
		if strings.HasPrefix(base, "+") {
			return base == "+page.svelte" // SvelteKit: +layout, +error are not screens
		}
		return hasDir(file, screenDirs...)
	case ".vue":
		return hasDir(file, screenDirs...)
	case ".dart":
		return strings.HasSuffix(base, "_screen.dart") || strings.HasSuffix(base, "_page.dart") || hasDir(file, "screens", "pages")
	case ".swift":
		return strings.HasSuffix(stem, "Screen") || (hasDir(file, "screens") && strings.HasSuffix(stem, "View"))
	case ".kt":
		return strings.HasSuffix(stem, "Screen") || hasDir(file, "screens")
	case ".tsx", ".jsx", ".astro":
		return webScreen(file, stem)
	case ".js", ".ts", ".mjs", ".mdx":
		return webScreen(file, stem) && webUI != nil && webUI(file)
	}
	if slices.Contains(templateExts, ext) || strings.HasSuffix(strings.ToLower(base), ".blade.php") {
		return hasDir(file, "views", "pages", "screens")
	}
	return false
}

// webScreen applies the Next.js, React Router and directory conventions.
func webScreen(file, stem string) bool {
	if strings.HasPrefix(stem, "+") {
		return false // SvelteKit +page.ts and friends are load functions
	}
	if hasDir(file, "app") && !hasDir(file, screenDirs...) {
		// Next.js app router: only page.* is a screen.
		return stem == "page"
	}
	if slices.Contains(nextSpecial, stem) {
		return false
	}
	if strings.Contains("/"+file, "/pages/api/") || strings.Contains("/"+file, "/routes/api/") {
		return false
	}
	return hasDir(file, screenDirs...)
}

// IsUIFile is the wider set an explicitly started record without screen
// globs puts in scope: any file of a UI language or stylesheet.
func IsUIFile(file string) bool {
	if notScreen(file) {
		return false
	}
	switch strings.ToLower(path.Ext(file)) {
	case ".tsx", ".jsx", ".vue", ".svelte", ".astro", ".css", ".scss", ".sass", ".less", ".dart", ".html":
		return true
	}
	return false
}
