package debt

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContextEvidence(t *testing.T) {
	root := lintRepo(t, map[string]string{
		"reader.go": `package app
func read(ctx C) {
 v, _ := turns.RunFromContext(ctx)
 save(v)
 u, _ := ctx.Value(runKey{}).(string)
 job.Run = u
 r, ok := FromContext(ctx)
 if ok { send(r) }
 x, _ := lookup(ctx)
 save(x)
}`,
		"owner.go": `package app
import c "context"
func set(ctx c.Context) { c.WithValue(ctx, runKey{}, v) }`,
		"other.go": `package app
import "context"
func enqueue(ctx context.Context) {
 context.WithValue(ctx, runKey{}, v)
 context.WithValue(ctx, unrelated, v)
 syscall.Setuid(42)
}`,
	})
	require.ElementsMatch(t, []string{"reader.go:3", "reader.go:5", "owner.go:3"}, lintItems(t, root, "context-risk"))
	items, err := Scan(context.Background(), root, 0)
	require.NoError(t, err)
	require.Empty(t, New(items, Baseline{}))
	write(t, root, ConceptsPath, `roles:
  - name: turn
    owner: owner.go
    match:
      context_keys: [runKey]
      writers: [syscall.Setuid]
`)
	require.ElementsMatch(t, []string{"other.go:4", "other.go:6"}, lintItems(t, root, "invariant-owner"))
	items, err = Scan(context.Background(), root, 0)
	require.NoError(t, err)
	block, _ := Blocking(New(items, Baseline{}))
	require.Len(t, block, 2)
	require.Contains(t, block[0].String(), "owner.go")
}

func TestContextOwnerOnCachedFile(t *testing.T) {
	root := lintRepo(t, map[string]string{
		"src/enqueue.go": `package app
import (
 c "context"
 id "example.org/identity"
)
func enqueue(ctx c.Context) {
 c.WithValue(ctx, id.RunKey{}, v)
 id.Stamp(ctx)
}`,
	})
	for _, tc := range []struct {
		owner string
		want  []string
	}{
		{"src", nil},
		{"other", []string{"src/enqueue.go:7", "src/enqueue.go:8"}},
		{"other\n    draft: true", nil},
	} {
		write(t, root, ConceptsPath, "roles:\n  - name: turn\n    owner: "+tc.owner+"\n    match:\n      context_keys: [identity.RunKey]\n      writers: [identity.Stamp]\n")
		require.ElementsMatch(t, tc.want, lintItems(t, root, "invariant-owner"))
	}
	_, err := ParseConcepts([]byte("roles: [{name: turn, owner: src, match: {writers: ['Stamp()']}}]"))
	require.ErrorIs(t, err, ErrConcepts)
}
