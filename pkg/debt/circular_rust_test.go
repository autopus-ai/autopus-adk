package debt

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const rustProducts = `const C: char = '{';
const D: u8 = b'"';
const S: &str = r#"say "hi"#;
const B: &[u8] = br##" " } /* "##;
const fn codes() -> &'static [u8] { &[1, 2] }
fn known(x: u8) -> bool { codes().contains(&x) }
pub const fn evidence_contract(gate: u8) -> (&'static str, bool) {
    match gate { 0 => ("none", false), _ => ("ready", true) }
}
fn ready(e: (&str, bool)) -> bool { e == evidence_contract(1) }
`
const rustTests = `use super::*;
#[test] fn known_codes() { for x in codes() { assert!(known(*x)); } }
#[test] fn gate() { let fixture = evidence_contract(1); assert!(ready(fixture)); }
#[test] fn literal() { assert!(ready(("ready", true))); }
#[cfg(test)]
mod nested {
    use super::*;
    #[test] fn codes_again() { assert!(known(codes()[0])); }
}
`

func TestCircular_RustModules(t *testing.T) {
	for _, tc := range []struct{ file, decl, child string }{
		{"src/lib.rs", "#[cfg(test)]\n#[allow(dead_code)]\nmod tests {\n" + rustTests + "}\n", ""},
		{"src/lib.rs", "#[cfg(test)] mod tests;", "src/tests.rs"},
		{"src/lib.rs", "#[cfg(test)] #[path = \"cases.rs\"] mod tests;", "src/cases.rs"},
		{"src/gates.rs", "#[cfg(test)] mod cases;", "src/gates/cases/mod.rs"},
	} {
		files := map[string]string{tc.file: rustProducts + tc.decl}
		want := []string{"src/lib.rs:15", "src/lib.rs:16", "src/lib.rs:21"}
		if tc.child != "" {
			files[tc.child] = rustTests
			want = []string{tc.child + ":2", tc.child + ":3", tc.child + ":8"}
		}
		if tc.file == "src/gates.rs" {
			files["src/lib.rs"] = "mod gates;"
		}
		files["tests/unlinked.rs"] = rustTests
		root := lintRepo(t, files)
		assert.ElementsMatch(t, want, lintItems(t, root, KindCircular), tc.decl)
	}
}

func TestCircular_RustFixtureHelper(t *testing.T) {
	root := lintRepo(t, map[string]string{
		"src/lib.rs":       "mod evaluator; mod first_use;",
		"src/evaluator.rs": rustProducts,
		"src/first_use.rs": `#[cfg(test)] #[path = "first_use_tests.rs"] mod tests;`,
		"src/first_use_tests.rs": `use super::super::evaluator::evidence_contract;
struct RecordingProbe;
impl RecordingProbe {
 fn probe(&self, gate: u8) -> (&'static str,bool) {
    let (contract, digest) = evidence_contract(gate);
    (contract,digest)
 }
}
#[test] fn literal() { assert_eq!(RecordingProbe.probe(1), ("ready", true)); }`,
	})
	assert.Equal(t, []string{"src/first_use_tests.rs:5"}, lintItems(t, root, KindCircular))
}

func TestCircular_RustRuntimeState(t *testing.T) {
	root := lintRepo(t, map[string]string{"src/lib.rs": `use std::sync::Mutex;
static STATE: Mutex<Vec<u8>> = Mutex::new(vec![]);
const IDS: &[u8] = &[1, 2];
fn seen(x: u8) -> bool { STATE.lock().unwrap().contains(&x) }
fn valid(x: u8) -> bool { IDS.contains(&x) }
#[cfg(test)] mod tests {
 use super::*;
 #[test] fn state() { let ids = STATE.lock().unwrap().clone(); for x in ids { assert!(seen(x)); } }
 #[test] fn table() { for x in IDS { assert!(valid(*x)); } }
}`})
	assert.Equal(t, []string{"src/lib.rs:9"}, lintItems(t, root, KindCircular))
}
