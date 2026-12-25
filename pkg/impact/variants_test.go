package impact

import (
	"testing"

	"github.com/insajin/autopus-adk/pkg/setup"
	"github.com/stretchr/testify/require"
)

const opens = "import { test } from '@playwright/test'\ntest('x', async ({ page }) => { await page.goto('/orders') })\n"

// How real projects lay out Playwright and TypeScript: each case edits one
// file and lists the specs that must come out.
func TestSpecSelectionAcrossLayouts(t *testing.T) {
	const page = "export default function Orders() { return 1 }\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		edit  string
		want  []string
	}{
		{"second project testDir under a commented one", map[string]string{
			"playwright.config.ts": "export default { // testDir: './old',\n projects: [{ testDir: './smoke' }, { testDir: './full' }] }\n",
			"app/orders/page.tsx":  page, "full/a.spec.ts": opens, "smoke/b.spec.ts": "test('y', () => {})\n",
		}, "app/orders/page.tsx", []string{"full/a.spec.ts"}},
		{"testMatch", map[string]string{
			"playwright.config.ts": "export default { testDir: 'e2e', testMatch: '**/*.e2e.ts' }\n",
			"app/orders/page.tsx":  page, "e2e/a.e2e.ts": opens,
		}, "app/orders/page.tsx", []string{"e2e/a.e2e.ts"}},
		{"no testDir, test from a fixture file", map[string]string{
			"playwright.config.ts": "export default {}\n",
			"app/orders/page.tsx":  page, "e2e/fixtures.ts": "export { test } from '@playwright/test'\n",
			"e2e/a.spec.ts": "import { test } from './fixtures'\ntest('x', ({ page }) => page.goto('/orders'))\n", "src/unit.test.ts": "const a = '/orders'\n",
		}, "app/orders/page.tsx", []string{"e2e/a.spec.ts"}},
		{"page object behind a fixture", map[string]string{
			"playwright.config.ts": "export default { testDir: 'e2e' }\n",
			"e2e/pages/orders.ts":  "export const orders = 1\n", "e2e/fixtures.ts": "import { orders } from './pages/orders'\nexport const x = orders\n",
			"e2e/a.spec.ts": "import { x } from './fixtures'\n", "e2e/b.spec.ts": "test('y', () => {})\n",
		}, "e2e/pages/orders.ts", []string{"e2e/a.spec.ts"}},
		{"aliases from baseUrl, a second target, an exact name", map[string]string{
			"playwright.config.ts": "export default { testDir: 'e2e' }\n",
			"tsconfig.json":        `{"compilerOptions":{"baseUrl":"src","paths":{"~ui/*":["gen/*","ui/*"],"@button":["ui/button.tsx"]}}}`,
			"src/ui/button.tsx":    "export const Button = 1\n", "src/ui/card.tsx": "import { Button } from '@button'\nexport const Card = Button\n",
			"app/orders/page.tsx": "import { Card } from '~ui/card'\nexport default Card\n", "e2e/a.spec.ts": opens,
		}, "src/ui/button.tsx", []string{"e2e/a.spec.ts"}},
		{"another app's page with the same URL", map[string]string{
			"apps/web/package.json": "{}", "apps/web/playwright.config.ts": "export default { testDir: 'e2e' }\n",
			"apps/web/app/orders/page.tsx": page, "apps/web/e2e/a.spec.ts": opens,
			"apps/admin/package.json": "{}", "apps/admin/playwright.config.ts": "export default { testDir: 'e2e' }\n",
			"apps/admin/app/orders/page.tsx": page, "apps/admin/e2e/b.spec.ts": opens,
		}, "apps/admin/app/orders/page.tsx", []string{"apps/admin/e2e/b.spec.ts"}},
		{"route handler in a route group", map[string]string{
			"playwright.config.ts": "export default { testDir: 'e2e' }\n", "app/(v1)/api/orders/[id]/route.ts": "export const GET = 1\n",
			"e2e/a.spec.ts": "test('x', ({ request }) => request.get('/api/orders/3'))\n", "e2e/b.spec.ts": opens,
		}, "app/(v1)/api/orders/[id]/route.ts", []string{"e2e/a.spec.ts"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := repo(t, tc.files)
			write(t, r.AbsPath, tc.edit, tc.files[tc.edit]+"// edited\n")
			out, err := Analyze(t.Context(), []setup.RepoComponent{r}, "")
			require.NoError(t, err)
			var got []string
			for _, s := range out[0].Specs {
				got = append(got, s.File)
			}
			require.ElementsMatch(t, tc.want, got)
		})
	}
}

func TestStaleMockForms(t *testing.T) {
	const mock = "export const o = { id: 1, total: 2, currency: 'krw' }\n"
	for _, tc := range []struct {
		name, before, after, mock string
		stale                     bool
	}{
		{"generic with a default", "interface Order<T = unknown> { id: T; total: number; currency: string }", "interface Order<T = unknown> { id: T; total: number; currency: string; tax: number }", mock, true},
		{"intersection", "type Order = Base & {\n id: 1\n total: 1\n currency: 1\n}", "type Order = Base & {\n id: 1\n total: 1\n currency: 1\n tax: 1\n}", mock, true},
		{"wrapped, quoted keys", "type Order = Readonly<{ 'id': 1; 'total': 1; 'currency': 1 }>", "type Order = Readonly<{ 'id': 1; 'total': 1; 'currency': 1; 'tax': 1 }>", mock, true},
		{"after a route pattern", "interface Order { id: 1; total: 1; currency: 1 }", "interface Order { id: 1; total: 1; currency: 1; tax: 1 }",
			"page.route(/\\/api\\/orders\\//, r => r.fulfill({ json: { id: 1, total: 2, currency: 'krw' } }))\n", true},
		{"optional field", "interface Order { id: 1; total: 1; currency: 1 }", "interface Order { id: 1; total: 1; currency: 1; tax?: 1 }", mock, false},
		{"method", "interface Order { id: 1; total: 1; currency: 1 }", "interface Order { id: 1; total: 1; currency: 1; tax(): number }", mock, false},
		{"destructured", "interface Order { id: 1; total: 1; currency: 1 }", "interface Order { id: 1; total: 1; currency: 1; tax: 1 }",
			"const { id, total, currency } = await res.json()\nconst { id: a, total: b, currency: c } = x\nconst f = ({ id, total, currency }) => id\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := repo(t, map[string]string{"src/order.ts": "export " + tc.before + "\n", "e2e/mock.ts": tc.mock})
			write(t, r.AbsPath, "src/order.ts", "export "+tc.after+"\n")
			got := StaleMocks(t.Context(), r.AbsPath, "HEAD", []string{"src/order.ts"})
			if !tc.stale {
				require.Empty(t, got)
				return
			}
			require.Len(t, got, 1)
			require.Equal(t, "tax", got[0].Field)
		})
	}
}
