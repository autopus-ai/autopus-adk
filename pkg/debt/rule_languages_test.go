package debt

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const pythonDecision = `def allowed(qty: int) -> bool:
    return qty >= 2 and qty < 15

def can_ship(n: int):
    return n>=2 and n<15

def boundary(n: int): return n>=2 and n<=15
def different(n: float): return n>=2 and n<15
def dynamic(n: int): return n>=2 and n<limit()
def trivial(n: int): return n>=2
def short(n: int): return n>=2
def log(f): return f
@log
def wrapped(n: int): return n>=2 and n<15
text = """
def fake(n: int): return n>=2 and n<15
"""
`

const typeScriptDecision = `export function allowed(qty: number): boolean {
    return qty >= 2 && qty < 15;
}
export const can_ship = (n: number) => n>=2 && n<15;
const boundary = (n: number) => n>=2 && n<=15;
const limit = () => 12;
const dynamic = (n: number) => n>=2 && n<limit();
const trivial = (n: number) => n>=2;
const short = (n: number) => n>=2;
/*
function fake(n: number) { return n>=2 && n<15; }
*/
function nested() {
function other(n: number) { return n>=2 && n<15; }
}
`

const rustDecision = `pub fn allowed(qty: i32) -> bool {
    qty >= 2 && qty < 15
}
pub fn can_ship(n: i32) -> bool { return n>=2 && n<15; }
fn boundary(n: i32) -> bool { n>=2 && n<=15 }
fn different(n: u32) -> bool { n>=2 && n<15 }
fn limit() -> i32 { 12 }
fn dynamic(n: i32) -> bool { n>=2 && n<limit() }
fn trivial(n: i32) -> bool { n>=2 }
fn short(n: i32) -> bool { n>=2 }
#[cfg(test)]
fn internal(n: i32) -> bool { n>=2 && n<15 }
#[cfg(test)]
mod tests {
fn fake(n: i32) -> bool { n>=2 && n<15 }
}
const TEXT: &str = r#"
fn sample(n: i32) -> bool { n>=2 && n<15 }
"#;
`

func TestRuleLanguages(t *testing.T) {
	root := lintRepo(t, map[string]string{
		"app.py": pythonDecision, "web.ts": typeScriptDecision, "lib.rs": rustDecision,
		"other/page.ts": "export const other = (n: number) => n >= 2 && n < 15;\n",
	})
	scan := func() []Item {
		items, err := Scan(t.Context(), root, 0)
		require.NoError(t, err)
		var rules []Item
		for _, it := range items {
			if it.Kind == "duplicate-rule" {
				rules = append(rules, it)
			}
		}
		return rules
	}
	found := scan()
	require.Equal(t, []string{"app.py", "lib.rs", "web.ts"}, kindsOf(found, "duplicate-rule"))
	for _, it := range found {
		assert.Equal(t, []string{"allowed", "can_ship"}, it.Members)
		assert.Equal(t, 1, it.Line)
		assert.Equal(t, []string{it.File + ":4"}, it.Also)
	}
	legacy := Baseline{Version: 5}
	assert.Empty(t, New(found, legacy))
	newRules := Unknown(found, legacy, func(it Item) bool { return it.File == "lib.rs" })
	assert.Equal(t, []string{"lib.rs"}, kindsOf(newRules, "duplicate-rule"))
	_, _, err := WriteBaseline(root, found, false)
	require.NoError(t, err)
	base, err := LoadBaseline(root)
	require.NoError(t, err)
	assert.Empty(t, New(scan(), base))
	write(t, root, "batch.py", "def batch(i: int): return i>=2 and i<15\n")
	fresh := New(scan(), base)
	require.Equal(t, []string{"app.py"}, kindsOf(fresh, "duplicate-rule"))
	row := fmt.Sprintf("%s\tapp.py:1\tbatch.py:1\tindependent customer policies\n", EscapeKey(DeclKey(fresh[0])))
	write(t, root, FalsePositivesPath, row)
	assert.Equal(t, []string{"lib.rs", "web.ts"}, kindsOf(scan(), "duplicate-rule"))
}

func TestRuleLiteralAndScope(t *testing.T) {
	root := lintRepo(t, map[string]string{
		"access.ts": `const canRead = (role: string) => role === 'owner' || role === 'staff'
const canWrite = (name: string) => name==='owner'||name==='staff'
const canList = (name: string) => name==='owner'||name==='admin';
function automatic(role: string) {
    return
    role === 'owner' || role === 'staff';
}
`,
		"policy.py": "def can_read(role: str): return role == 'owner' or role == 'staff'\n",
		"lib.rs":    "pub fn can_read(role: &str) -> bool { role == \"owner\" || role == \"staff\" }\n#[cfg(test)]\nmod checks;\n",
		"checks.rs": "pub fn can_write(role: &str) -> bool { role == \"owner\" || role == \"staff\" }\n",
	})
	items, err := Scan(t.Context(), root, 0)
	require.NoError(t, err)
	require.Equal(t, []string{"access.ts"}, kindsOf(items, "duplicate-rule"))
	for _, it := range items {
		if it.Kind == "duplicate-rule" {
			assert.Equal(t, []string{"canRead", "canWrite"}, it.Members)
		}
	}
}
