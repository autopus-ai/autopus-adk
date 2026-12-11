package debt

import (
	"context"
	"os/exec"
	"strings"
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
	rows := fpRow(mirrors[0], "pinned-by: TestUserParity the wire type") + fpRow(mirrors[1], "pinned-by: user parity")

	// The named tests exist (a Go test, and a TS test named by its title).
	write(t, root, "backend/user_test.go", "package backend\n\nfunc TestUserParity(t *testing.T) {}\n")
	write(t, root, "frontend/user.test.ts", "it('user parity', () => {})\n")
	write(t, root, FalsePositivesPath, rows)
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	assert.Empty(t, kindItems(got, KindMirror))
	assert.Empty(t, declItems(got))

	// A test only a non-test file mentions does not pin anything.
	write(t, root, "backend/user_test.go", "package backend\n")
	write(t, root, "backend/notes.go", "package backend\n\n// TestUserParity was removed\n")
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	bad := declItems(got)
	require.Len(t, bad, 1)
	assert.Contains(t, bad[0].Text, "no test file mentions")
	assert.Len(t, kindItems(got, KindMirror), 1, "the rejected row declares nothing")

	// The prefix with no name is rejected too.
	write(t, root, FalsePositivesPath, fpRow(mirrors[0], "pinned-by:"))
	got, err = Scan(ctx, root, 300)
	require.NoError(t, err)
	bad = declItems(got)
	require.Len(t, bad, 1)
	assert.True(t, strings.Contains(bad[0].Text, "names no test"), bad[0].Text)
}
