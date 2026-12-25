package impact

import (
	"fmt"
	"testing"

	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/stretchr/testify/require"
)

// A field added to an API response and used by one screen: the plan names
// the specs that open the screen and the mock that lacks the field.
func TestImpactNamesTheBrowserSpecsAndTheStaleMock(t *testing.T) {
	r := repo(t, map[string]string{
		"go.mod":                   "module example.org/app\n\ngo 1.23\n",
		"api/contact.go":           "package api\n\ntype Contact struct {\n\tID string `json:\"id\"`\n\tName string `json:\"name\"`\n\tPhone string `json:\"phone\"`\n}\n",
		"web/package.json":         `{"scripts":{"test":"vitest"}}`,
		"web/tsconfig.json":        `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`,
		"web/playwright.config.ts": "export default { testDir: './e2e' }\n",
		"web/src/lib/contact.ts":   "export interface Contact {\n  id: string\n  name: string\n  phone: string\n}\n",
		"web/src/app/(main)/contacts/[id]/page.tsx": "import { Card } from '@/ui/card'\nexport default Card\n",
		"web/src/app/billing/page.tsx":              "export default function Billing() {}\n",
		"web/src/ui/card.tsx":                       "import type { Contact } from '../lib/contact'\nexport const Card = (c: Contact) => c.name\n",
		"web/src/ui/card.test.ts":                   "import './card'\n",
		"web/e2e/contact.spec.ts":                   "import { test } from '@playwright/test'\ntest('x', async ({ page }) => { await page.goto(`/contacts/${id}?tab=1`) })\n",
		"web/e2e/billing.spec.ts":                   "import { test } from '@playwright/test'\ntest('x', async ({ page }) => { await page.goto('/billing') })\n",
		"web/e2e/mocked.spec.ts":                    "import { contact } from './fixtures/contact.mjs'\ntest('x', () => contact)\n",
		"web/e2e/fixtures/contact.mjs":              "// a contact\nexport const contact = {\n  id: '1', name: 'A', phone: \"0{,\",\n}\n",
		"web/e2e/fixtures/other.mjs":                "export const other = { id: '1', total: 3, lines: [] }\n",
	})
	write(t, r.AbsPath, "api/contact.go", "package api\n\ntype Contact struct {\n\tID string `json:\"id\"`\n\tName string `json:\"name\"`\n\tPhone string `json:\"phone\"`\n\tOptOut bool `json:\"opt_out\"`\n}\n")
	write(t, r.AbsPath, "web/src/ui/card.tsx", "import type { Contact } from '../lib/contact'\nexport const Card = (c: Contact) => c.opt_out ? '' : c.name\n")
	out, err := Analyze(t.Context(), []setup.RepoComponent{r}, "")
	require.NoError(t, err)
	p := out[0]
	var specs []string
	for _, s := range p.Specs {
		specs = append(specs, s.File)
	}
	require.ElementsMatch(t, []string{"web/e2e/contact.spec.ts", "web/e2e/mocked.spec.ts"}, specs)
	require.Len(t, p.StaleMocks, 1)
	require.Equal(t, StaleMock{File: "web/e2e/fixtures/contact.mjs", Line: 2, Type: "Contact", At: "api/contact.go:3", Field: "opt_out"}, p.StaleMocks[0])
	steps := p.BrowserSteps()
	require.Len(t, steps, 1)
	require.Subset(t, steps[0].Argv, []string{"playwright", "test", "e2e/contact.spec.ts", "e2e/mocked.spec.ts"})
	require.ElementsMatch(t, []string{"api/contact.go", "web/src/ui/card.tsx", "web/src/ui/card.test.ts",
		"web/src/app/(main)/contacts/[id]/page.tsx", "web/e2e/mocked.spec.ts"}, p.Direct)

	// Bringing the mock along clears the warning, not the specs.
	write(t, r.AbsPath, "web/e2e/fixtures/contact.mjs", "export const contact = {\n  id: '1', name: 'A', phone: '0', opt_out: false,\n}\n")
	out, err = Analyze(t.Context(), []setup.RepoComponent{r}, "")
	require.NoError(t, err)
	require.Empty(t, out[0].StaleMocks)
	require.Len(t, out[0].Specs, 2)
}

func TestRoutePattern(t *testing.T) {
	for _, tc := range []struct {
		route, url string
		below      bool
		want       bool
	}{
		{"/a/[id]", "/a/1", false, true}, {"/a/[id]", "/ko/a/1", false, true}, {"/a/[id]", "/a/1/b", false, false},
		{"/a", "/a/1/b", true, true}, {"/", "/", false, true}, {"/", "/a", false, false}, {"/", "/a", true, true},
		{"/docs/[...slug]", "/docs/a/b", false, true}, {"/docs/[...slug]", "/docs", false, false}, {"/docs/[[...slug]]", "/docs", false, true},
		{"/api/x/:id", "/api/x/9", false, true}, {"/api/x/{id}", "/api/y/9", false, false},
	} {
		require.Equal(t, tc.want, routePattern(tc.route, tc.below).MatchString(tc.url), "%+v", tc)
	}
}

// Editing a handler's body names no path on the edited line; the route it is
// registered for does.
func TestImpactFindsTheRouteOfAnEditedHandler(t *testing.T) {
	const handler = "package contacts\n\nfunc List() int { return %d }\n\nfunc Purge() int { return 1 }\n"
	r := repo(t, map[string]string{
		"go.mod":               "module example.org/app\n\ngo 1.23\n",
		"contacts/list.go":     fmt.Sprintf(handler, 1),
		"server/routes.go":     "package server\n\nimport \"example.org/app/contacts\"\n\nfunc Routes(r R) {\n\tr.GET(\"/api/contacts/:id\", contacts.List)\n\tr.POST(\"/api/purge\", contacts.Purge)\n}\n",
		"playwright.config.ts": "export default { testDir: 'e2e' }\n",
		"e2e/list.spec.ts":     "test('x', ({ request }) => request.get('/api/contacts/7'))\n",
		"e2e/purge.spec.ts":    "test('x', ({ request }) => request.post('/api/purge'))\n",
	})
	write(t, r.AbsPath, "contacts/list.go", fmt.Sprintf(handler, 2))
	out, err := Analyze(t.Context(), []setup.RepoComponent{r}, "")
	require.NoError(t, err)
	require.Len(t, out[0].Specs, 1, "%v", out[0].Specs)
	require.Equal(t, "e2e/list.spec.ts", out[0].Specs[0].File)
	require.Contains(t, out[0].Direct, "e2e/list.spec.ts")
}
