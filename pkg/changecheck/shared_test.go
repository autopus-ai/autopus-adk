package changecheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/insajin/autopus-adk/pkg/config"
)

var dialog = []config.SharedComponent{{Path: "src/ui/dialog.tsx",
	Replaces: []string{"@radix-ui/react-dialog", "@mui/material#Dialog"}}}

func bypassed(t *testing.T, dir string) []string {
	t.Helper()
	out := []string{}
	for _, it := range Bypasses(t.Context(), dir, "HEAD", dialog) {
		out = append(out, it.String())
	}
	return out
}

func TestNewFileAroundASharedComponentIsFound(t *testing.T) {
	radix := " shared-component @radix-ui/react-dialog is used directly; use src/ui/dialog.tsx"
	mui := " shared-component @mui/material#Dialog is used directly; use src/ui/dialog.tsx"
	for name, c := range map[string]struct{ file, src, want string }{
		"namespace":        {"src/a.tsx", "import * as D from '@radix-ui/react-dialog'\n", ":1" + radix},
		"several lines":    {"src/a.tsx", "import {\n  Root,\n  Content,\n} from \"@radix-ui/react-dialog\";\n", ":1" + radix},
		"lazy import":      {"src/a.tsx", "const D = lazy(() => import('@radix-ui/react-dialog'))\n", ":1" + radix},
		"re-export":        {"src/a.ts", "export { Root } from '@radix-ui/react-dialog'\n", ":1" + radix},
		"vue":              {"src/a.vue", "<template><p>don't</p></template>\n<script setup lang=\"ts\">\nimport { Root } from '@radix-ui/react-dialog'\n</script>\n", ":3" + radix},
		"named export":     {"src/a.tsx", "import { Button, Dialog as D } from '@mui/material'\n", ":1" + mui},
		"module path":      {"src/a.tsx", "import Dialog from '@mui/material/Dialog'\n", ":1" + mui},
		"namespace export": {"src/a.tsx", "import * as M from '@mui/material'\nexport const A = () => <M.Dialog open />\n", ":1" + mui},
		"required export":  {"src/a.js", "const { Dialog } = require('@mui/material')\n", ":1" + mui},

		"default named type*":   {"src/a.tsx", "import typeahead, { Root } from '@radix-ui/react-dialog'\n", ":1" + radix},
		"in a ternary":          {"src/a.tsx", "const p = x ? null : import('@radix-ui/react-dialog').then(use)\n", ":1" + radix},
		"unpacked from alias":   {"src/a.tsx", "import * as M from '@mui/material'\nconst { Dialog } = M\n", ":1" + mui},
		"default import":        {"src/a.tsx", "import Mui from '@mui/material'\nexport const A = () => <Mui.Dialog/>\n", ":1" + mui},
		"then":                  {"src/a.tsx", "const D = lazy(() => import('@mui/material').then(({ Dialog }) => ({ default: Dialog })))\n", ":1" + mui},
		"index file":            {"src/a.tsx", "import Dialog from '@mui/material/Dialog/index.js'\n", ":1" + mui},
		"everything passed on":  {"src/a.ts", "export * from '@mui/material'\n", ":1" + mui},
		"another module path":   {"src/a.tsx", "import Button from '@mui/material/Button/index.js'\n", ""},
		"type positions":        {"src/a.ts", "export type P = import('@radix-ui/react-dialog').DialogProps\nlet q: import('@radix-ui/react-dialog').DialogProps\nlet r: typeof import('@radix-ui/react-dialog')\n", ""},
		"another object's name": {"src/a.tsx", "import * as M from '@mui/material'\nexport const A = (p) => <M.Button>{p.Dialog}</M.Button>\n", ""},

		"shared component used": {"src/a.tsx", "import { Dialog } from './ui/dialog'\n", ""},
		"the component itself":  {"src/ui/dialog.tsx", "import * as D from '@radix-ui/react-dialog'\n", ""},
		"another export":        {"src/a.tsx", "import { Button, DialogTitle } from '@mui/material'\n", ""},
		"namespace without it":  {"src/a.tsx", "import * as M from '@mui/material'\nexport const A = () => <M.Button />\n", ""},
		"longer module name":    {"src/a.tsx", "import { X } from '@radix-ui/react-dialog-extra'\n", ""},
		"types":                 {"src/a.tsx", "import type { DialogProps } from '@radix-ui/react-dialog'\nimport { type A } from '@radix-ui/react-dialog'\n", ""},
		"comment and string":    {"src/a.tsx", "// import { Root } from '@radix-ui/react-dialog'\nconst s = \"import { Root } from '@radix-ui/react-dialog'\"\n", ""},
		"test file":             {"src/a.test.tsx", "import * as D from '@radix-ui/react-dialog'\n", ""},
		"allowed":               {"src/a.tsx", "// autopus:allow shared-component needs a non-modal layer\nimport * as D from '@radix-ui/react-dialog'\n", ""},
		"allowed on the line":   {"src/a.tsx", "import * as D from '@radix-ui/react-dialog' // autopus:allow shared-component spike\n", ""},
		"allowed, no reason":    {"src/a.tsx", "/* autopus:allow shared-component */\nimport * as D from '@radix-ui/react-dialog'\n", ":2" + radix},
		"allowed the line before": {"src/a.tsx", "import x from 'x' // autopus:allow shared-component for x\nimport * as D from '@radix-ui/react-dialog'\n",
			":2" + radix},
	} {
		t.Run(name, func(t *testing.T) {
			dir := repo(t, map[string]string{"README.md": "x\n"})
			put(t, dir, map[string]string{c.file: c.src})
			want := []string{}
			if c.want != "" {
				want = append(want, c.file+c.want)
			}
			require.Equal(t, want, bypassed(t, dir))
		})
	}
}

func TestOldBypassStaysAllowed(t *testing.T) {
	body := "import * as D from '@radix-ui/react-dialog'\n" + strings.Repeat("export const filler = 'the same text in both files'\n", 20)
	dir := repo(t, map[string]string{"src/old.tsx": body, "src/moved.tsx": body + "// moved\n"})
	put(t, dir, map[string]string{"src/old.tsx": strings.Replace(body, "* as D", "{ Root, Content }", 1)})
	out, err := exec.Command("git", "-C", dir, "mv", "src/moved.tsx", "src/renamed.tsx").CombinedOutput()
	require.NoError(t, err, string(out))
	require.Empty(t, bypassed(t, dir))

	// A plain move leaves a deletion and an untracked file.
	require.NoError(t, os.Rename(filepath.Join(dir, "src/old.tsx"), filepath.Join(dir, "src/plain.tsx")))
	require.Empty(t, bypassed(t, dir))

	// Controls: a new file is still found, and one deleted file excuses one.
	put(t, dir, map[string]string{"src/plain2.tsx": body})
	require.Len(t, bypassed(t, dir), 1)
}
