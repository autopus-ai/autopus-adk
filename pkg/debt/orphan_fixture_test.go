package debt

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Fixture files are test support: a component or helper declared only for a
// test to load is not half-wired product code. A real dead helper beside
// them is still reported (positive control).
func TestOrphans_FixtureFilesAreTestSupport(t *testing.T) {
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "scripts/qa/__fixtures__/cards/nested.tsx", "export function NestedCard() { return null }\n")
	write(t, root, "scripts/qa/__mocks__/net.ts", "export function mockFetch() {}\n")
	write(t, root, "scripts/qa/card.fixture.tsx", "export function FixtureCard() { return null }\n")
	write(t, root, "scripts/qa/size.fixtures.mjs", "export function buildBundleFixture() {}\n")
	write(t, root, "scripts/qa/runtime-fixture.mjs", "export function createRuntimeFixture() {}\n")
	write(t, root, "scripts/qa/runtime_fixture.go", "package qa\n\nfunc MakeFixture() {}\n")
	write(t, root, "scripts/qa/x.test-helpers.mjs", "export function lockFixture() {}\n")
	write(t, root, "scripts/qa/setup-test-support.mjs", "export function storageFixture() {}\n")
	write(t, root, "scripts/qa/node.test-fixture.mjs", "export function nodeFixture() {}\n")
	write(t, root, "scripts/qa/y.test-helper.mjs", "export function oneHelper() {}\n")
	write(t, root, "scripts/qa/db_test_helpers.go", "package qa\n\nfunc SeedDB() {}\n")
	write(t, root, "scripts/qa/fixtureless.ts", "export function deadProductHelper() {}\n")
	items, _, err := Orphans(context.Background(), root, nil)
	require.NoError(t, err)
	var got []string
	for _, it := range items {
		got = append(got, strings.SplitN(it.Text, ":", 2)[0])
	}
	assert.Equal(t, []string{"uncalled-code deadProductHelper"}, got)
}

// A mock or fixture that mirrors a product module's export names (the Jest
// __mocks__ convention) must not make the unused product export look called.
func TestOrphans_MockMirrorKeepsProductOrphan(t *testing.T) {
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "src/net.ts", "export function fetchUser() {}\n")
	write(t, root, "src/__mocks__/net.ts", "export function fetchUser() {}\n")
	write(t, root, "src/users/create.ts", "export function createUser() {}\n")
	write(t, root, "src/users/user.fixture.ts", "export function createUser() {}\n")
	items, _, err := Orphans(context.Background(), root, nil)
	require.NoError(t, err)
	var got []string
	for _, it := range items {
		got = append(got, it.File+" "+strings.SplitN(it.Text, ":", 2)[0])
	}
	assert.ElementsMatch(t, []string{"src/net.ts uncalled-code fetchUser", "src/users/create.ts uncalled-code createUser"}, got)
}
