package detect

// WebPackage is one npm package the harness recognizes in a package.json,
// with what each consumer needs to know about it. Every list of web
// frameworks derives from WebPackages; add a package here, not in a caller.
type WebPackage struct {
	// Name is the dependency key in package.json.
	Name string
	// Display is the framework name the setup scanner lists; empty when it
	// does not list the package. The scanner's historical keys "nestjs" and
	// "angular" are kept as they were matched.
	Display string
	// RendersUI: its components render screens, so a .js/.ts file under
	// routes/ or pages/ of that package is a screen (the UX gate).
	RendersUI bool
	// TestRunner drives a browser for tests.
	TestRunner bool
	// Bundler builds or serves the app (vite) or is a meta-framework doing it
	// (next, nuxt).
	Bundler bool
	// BrowserSignal: QA treats it as evidence of a browser-facing project.
	BrowserSignal bool
	// Backend is a server framework.
	Backend bool
}

// WebPackages is the registry.
var WebPackages = []WebPackage{
	{Name: "react", Display: "React", RendersUI: true, BrowserSignal: true},
	{Name: "react-dom", RendersUI: true},
	{Name: "next", Display: "Next.js", RendersUI: true, Bundler: true, BrowserSignal: true},
	{Name: "vue", Display: "Vue", RendersUI: true, BrowserSignal: true},
	{Name: "nuxt", RendersUI: true, Bundler: true, BrowserSignal: true},
	{Name: "svelte", RendersUI: true, BrowserSignal: true},
	{Name: "@sveltejs/kit", RendersUI: true, Bundler: true},
	{Name: "@angular/core", RendersUI: true},
	{Name: "angular", Display: "Angular"},
	{Name: "solid-js", RendersUI: true},
	{Name: "preact", RendersUI: true},
	{Name: "react-native", RendersUI: true},
	{Name: "expo", RendersUI: true},
	{Name: "astro", RendersUI: true, Bundler: true},
	{Name: "@remix-run/react", RendersUI: true},
	{Name: "react-router", RendersUI: true},
	{Name: "react-router-dom", RendersUI: true},
	{Name: "@tanstack/react-router", RendersUI: true},
	{Name: "lit", RendersUI: true},
	{Name: "@builder.io/qwik", RendersUI: true},
	{Name: "vite", Bundler: true, BrowserSignal: true},
	{Name: "@playwright/test", TestRunner: true, BrowserSignal: true},
	{Name: "playwright", TestRunner: true, BrowserSignal: true},
	{Name: "express", Display: "Express", Backend: true},
	{Name: "nestjs", Display: "NestJS", Backend: true},
}

// WebPackagesWhere returns the registry entries keep accepts, in registry
// order.
func WebPackagesWhere(keep func(WebPackage) bool) []WebPackage {
	var out []WebPackage
	for _, p := range WebPackages {
		if keep(p) {
			out = append(out, p)
		}
	}
	return out
}

// WebPackageNames returns the names of the entries keep accepts.
func WebPackageNames(keep func(WebPackage) bool) []string {
	var out []string
	for _, p := range WebPackagesWhere(keep) {
		out = append(out, p.Name)
	}
	return out
}
