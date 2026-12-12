package debt

import (
	"context"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mirrorProject writes one Go type and its TypeScript mirror.
func mirrorProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "backend/user.go", "package backend\n\ntype User struct {\n\tEmail string\n\tID string\n\tName string\n\tRole string\n}\n")
	write(t, root, "frontend/user.ts", "export interface User {\n  email: string\n  id: string\n  name: string\n  role: string\n}\n")
	return root
}

func TestFalsePositives_MirrorRowsDeclare(t *testing.T) {
	ctx := context.Background()
	root := mirrorProject(t)
	got, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	mirrors := kindItems(got, KindMirror)
	require.Len(t, mirrors, 2, "the fixture is a mirror on both sides")
	require.NotEmpty(t, DeclKey(mirrors[0]), "a mirror has a declaration key")

	// One row per side, as for a parallel pair.
	write(t, root, FalsePositivesPath, fpRow(mirrors[0], "wire type and domain type"))
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Len(t, kindItems(got, KindMirror), 1, "a row takes one side")
	assert.Empty(t, declItems(got))
	write(t, root, FalsePositivesPath, fpRow(mirrors[0], "wire type")+fpRow(mirrors[1], "domain type"))
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindItems(got, KindMirror))
	assert.Empty(t, declItems(got))

	// The declaration survives the type moving down its file.
	write(t, root, "backend/user.go", "package backend\n\n// moved\n\n\ntype User struct {\n\tEmail string\n\tID string\n\tName string\n\tRole string\n}\n")
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindItems(got, KindMirror), "a moved mirror keeps its row")

	// A row whose mirror is gone is reported.
	write(t, root, "frontend/user.ts", "export interface Account {\n  owner: string\n}\n")
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	bad := declItems(got)
	require.Len(t, bad, 2)
	assert.Contains(t, bad[0].Text, "matches no item")
}

func TestFalsePositives_MirrorPinnedByATest(t *testing.T) {
	ctx := context.Background()
	root := mirrorProject(t)
	got, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	mirrors := kindItems(got, KindMirror)
	require.Len(t, mirrors, 2)
	scan := func(rows string) []Item {
		t.Helper()
		write(t, root, FalsePositivesPath, rows)
		got, err := Scan(ctx, root, 300)
		require.NoError(t, err)
		return got
	}
	rows := fpRow(mirrors[0], "pinned-by: TestUserParity the wire type") + fpRow(mirrors[1], `pinned-by: "user parity" in vitest`)

	// The named tests exist: a Go test name, a TS test title in quotes.
	write(t, root, "backend/user_test.go", "package backend\n\nfunc TestUserParity(t *testing.T) {}\n")
	write(t, root, "frontend/user.test.ts", "it('user parity', () => {})\n")
	got = scan(rows)
	assert.Empty(t, kindItems(got, KindMirror))
	assert.Empty(t, declItems(got))

	// Deleting either parity test brings its mirror back, even when a test of
	// a longer name or a title containing the words is left.
	write(t, root, "backend/user_test.go", "package backend\n\nfunc TestUserParityLater(t *testing.T) {}\n")
	write(t, root, "backend/notes.go", "package backend\n\n// TestUserParity was removed\n")
	write(t, root, "frontend/user.test.ts", "it('user parity check', () => {})\nit('the user parity', () => {})\n")
	got = scan(rows)
	bad := declItems(got)
	require.Len(t, bad, 2)
	assert.Contains(t, bad[0].Text, "no test file declares")
	assert.Len(t, kindItems(got, KindMirror), 2, "rejected rows declare nothing")

	// The prefix is read whatever its case and spacing; naming nothing is rejected.
	for _, reason := range []string{"Pinned-by: TestNoSuch", "pinned by: TestNoSuch", "pinned-by : TestNoSuch", "pinned-by:"} {
		bad = declItems(scan(fpRow(mirrors[0], reason)))
		require.Len(t, bad, 1, reason)
	}
}

func TestFalsePositives_PinnedByIsCheckedOnMirrorRowsOnly(t *testing.T) {
	ctx := context.Background()
	root := fpRepo(t)
	got, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	par := kindItems(got, KindParallel)
	require.NotEmpty(t, par)
	// Another kind keeps any reason, a pinned-by one included.
	write(t, root, FalsePositivesPath, fpRow(par[0], "pinned-by: TestNoSuch two loaders"))
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, declItems(got))
	assert.Len(t, kindItems(got, KindParallel), len(par)-1)
}

func TestFalsePositives_PinnedByNeedsADeclaredTest(t *testing.T) {
	ctx := context.Background()
	root := mirrorProject(t)
	got, err := Scan(ctx, root, 300)
	require.NoError(t, err)
	mirror := kindItems(got, KindMirror)[0]
	check := func(reason string) []Item {
		t.Helper()
		write(t, root, FalsePositivesPath, fpRow(mirror, reason))
		got, err := Scan(ctx, root, 300)
		require.NoError(t, err)
		return declItems(got)
	}
	write(t, root, "frontend/user.test.ts", "it('user parity', () => {})\nit(\"doesn't drift from the Go type\", () => {})\n")

	// An unquoted title is not a Go test function: rejected, with the fix.
	bad := check("pinned-by: user parity")
	require.Len(t, bad, 1)
	assert.Contains(t, bad[0].Text, "a test title goes in quotes")

	// A Go test only a comment of a test file names does not pin anything.
	write(t, root, "backend/other_test.go", "package backend\n\n// The checks moved out of TestUserParity.\n")
	require.Len(t, check("pinned-by: TestUserParity"), 1)
	write(t, root, "backend/other_test.go", "package backend\n\nfunc TestUserParity(t *testing.T) {}\n")
	assert.Empty(t, check("pinned-by: TestUserParity"))

	// A string that is not a test title does not count.
	write(t, root, "frontend/login.test.ts", "const role = 'user'\nit('user can log in', () => { expect(role).toBe('user') })\n")
	require.Len(t, check(`pinned-by: "user"`), 1)
	require.Len(t, check("pinned-by: user"), 1)

	// A quoted title keeps an apostrophe, and only its own title counts.
	assert.Empty(t, check(`pinned-by: "doesn't drift from the Go type"`))
	write(t, root, "frontend/user.test.ts", "it(\"doesn't crash on an empty form\", () => {})\n")
	require.Len(t, check(`pinned-by: "doesn't drift from the Go type"`), 1)
}
