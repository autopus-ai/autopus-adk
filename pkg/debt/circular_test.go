package debt

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The four shapes of #483 in Rust: a test that walks the list the mapping
// reads (AC-1), and one whose fixture comes from the contract function the
// judgment calls (AC-2). The literal tests beside them are the controls
// (AC-5): the same product, checked against values the test writes itself.
const rustCircular = `pub const CODES: &[&str] = &["denied", "expired"];

pub fn known(code: &str) -> bool {
    CODES.contains(&code)
}

pub fn evidence_contract() -> Vec<&'static str> {
    vec!["build", "tests"]
}

pub fn ready(evidence: &[&str]) -> bool {
    evidence_contract().iter().all(|e| evidence.contains(e))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_code_is_known() {
        for code in CODES {
            assert!(known(code));
        }
    }

    #[test]
    fn ready_with_the_contract() {
        let fixture = evidence_contract();
        assert!(ready(&fixture));
    }

    #[test]
    fn literal_codes_are_known() {
        for code in ["denied", "expired"] {
            assert!(known(code), "code {}", code);
        }
        assert!(!known("other"));
    }

    #[test]
    fn ready_with_a_literal_fixture() {
        assert!(ready(&["build", "tests"]));
    }
}
`

func TestCircular_Rust(t *testing.T) {
	root := lintRepo(t, map[string]string{"src/lib.rs": rustCircular})
	// Lines of the assertions in every_code_is_known and ready_with_the_contract.
	assert.ElementsMatch(t, []string{"src/lib.rs:22", "src/lib.rs:29"}, lintItems(t, root, KindCircular))
}

const goProduct = `package codes

var Codes = []string{"denied", "expired"}

func Known(code string) bool {
	for _, c := range Codes {
		if c == code {
			return true
		}
	}
	return false
}

func Default() string { return Codes[0] }
`

const goTests = `package codes

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEveryCodeIsKnown(t *testing.T) {
	for _, c := range Codes {
		assert.True(t, Known(c))
	}
}

func TestDefault(t *testing.T) {
	want := Codes[0]
	if got := Default(); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestLiteralCodes(t *testing.T) {
	for _, c := range []string{"denied", "expired"} {
		assert.True(t, Known(c))
	}
	assert.Equal(t, "denied", Default())
}
`

func TestCircular_Go(t *testing.T) {
	root := lintRepo(t, map[string]string{"codes/codes.go": goProduct, "codes/codes_test.go": goTests})
	assert.ElementsMatch(t, []string{"codes/codes_test.go:11", "codes/codes_test.go:17"}, lintItems(t, root, KindCircular))
}

const tsProduct = `export const CODES = ['denied', 'expired'];

export function known(code: string): boolean {
  return CODES.includes(code);
}

export const label = (code: string) => {
  return CODES.indexOf(code) >= 0 ? code : 'unknown';
};
`

const tsTests = `import { CODES, known, label as describe_ } from './codes';

it('knows every code', () => {
  CODES.forEach((c) => {
    expect(known(c)).toBe(true);
  });
});

it.each(CODES)('labels %s', (c) => {
  expect(describe_(c)).toBe(c);
});

test('knows the literal codes', () => {
  for (const c of ['denied', 'expired']) {
    expect(known(c)).toBe(true);
  }
  expect(describe_('other')).toBe('unknown');
});
`

func TestCircular_TypeScript(t *testing.T) {
	root := lintRepo(t, map[string]string{"web/codes.ts": tsProduct, "web/codes.test.ts": tsTests})
	assert.ElementsMatch(t, []string{"web/codes.test.ts:5", "web/codes.test.ts:10"}, lintItems(t, root, KindCircular))
}

// A circular-test candidate is a report: it never counts as new against a
// baseline and never blocks (AC-6, AC-7).
func TestCircular_NeverBlocks(t *testing.T) {
	root := lintRepo(t, map[string]string{"src/lib.rs": rustCircular})
	items := lintItems(t, root, KindCircular)
	assert.NotEmpty(t, items, "positive control: the candidates are found")
	all, err := ScanWith(context.Background(), root, Options{})
	require.NoError(t, err)
	block, warn := Blocking(all)
	for _, it := range append(block, warn...) {
		assert.NotEqual(t, KindCircular, it.Kind)
	}
	kept, _, _ := recorded(all)
	for _, it := range kept {
		assert.NotEqual(t, KindCircular, it.Kind, "a report is measured each time, not recorded")
	}
}

// A mirror row pinned by a circular parity test is marked on that test's
// candidate (AC-9); pinned by a test with its own literal, nothing is said
// (AC-8). Either way the row stays valid and nothing blocks.
func TestCircular_PinnedByMarksTheRow(t *testing.T) {
	ctx := context.Background()
	root := mirrorProject(t)
	got, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	mirrors := kindItems(got, KindMirror)
	require.Len(t, mirrors, 2)
	write(t, root, "backend/fields.go", "package backend\n\nvar UserFields = []string{\"email\", \"id\", \"name\", \"role\"}\n\n"+
		"func HasField(f string) bool {\n\tfor _, x := range UserFields {\n\t\tif x == f {\n\t\t\treturn true\n\t\t}\n\t}\n\treturn false\n}\n")
	parity := "package backend\n\nimport (\n\t\"testing\"\n\n\t\"github.com/stretchr/testify/assert\"\n)\n\n" +
		"func TestUserParity(t *testing.T) {\n\tfor _, f := range %s {\n\t\tassert.True(t, HasField(f))\n\t}\n}\n"
	write(t, root, "backend/fields_test.go", fmt.Sprintf(parity, "UserFields"))
	write(t, root, FalsePositivesPath, fpRow(mirrors[0], "pinned-by: TestUserParity")+fpRow(mirrors[1], "pinned-by: TestUserParity"))
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, declItems(got), "the rows stay valid")
	circ := kindItems(got, KindCircular)
	require.Len(t, circ, 1)
	assert.Contains(t, circ[0].Text, "pinned-by test of "+FalsePositivesPath)
	block, _ := Blocking(got)
	for _, it := range block {
		assert.NotEqual(t, KindCircular, it.Kind)
	}

	write(t, root, "backend/fields_test.go", fmt.Sprintf(parity, `[]string{"email", "id", "name", "role"}`))
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindItems(got, KindCircular), "a parity test with its own literal pins the row")
	assert.Empty(t, declItems(got))
}

// A circular-test row holds no file, so a moved test keeps it; a row whose
// test is fixed is reported for removal but blocks nothing (review finding).
func TestCircular_DeclarationRows(t *testing.T) {
	ctx := context.Background()
	root := lintRepo(t, map[string]string{"src/lib.rs": rustCircular})
	got, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	circ := kindItems(got, KindCircular)
	require.Len(t, circ, 2)
	write(t, root, FalsePositivesPath, fpRow(circ[0], "walks the codes on purpose")+fpRow(circ[1], "the contract is the fixture"))
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindItems(got, KindCircular), "both are declared")
	assert.Empty(t, declItems(got))

	require.NoError(t, os.Rename(filepath.Join(root, "src/lib.rs"), filepath.Join(root, "src/codes.rs")))
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindItems(got, KindCircular), "a moved file keeps its rows")

	write(t, root, "src/codes.rs", "pub fn none() {}\n")
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	stale := kindItems(got, KindCircular)
	require.Len(t, stale, 2, "stale rows are reported")
	assert.Contains(t, stale[0].Text, "remove the row")
	assert.Empty(t, declItems(got))
	block, _ := Blocking(got)
	assert.Empty(t, block, "a stale circular row blocks nothing")
}
