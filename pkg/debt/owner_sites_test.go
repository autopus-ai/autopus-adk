package debt

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

const orderRole = `roles:
  - name: order-state
    owner: orders
    match:
      states: [Cancelled, model.Cancelled]
      columns: [orders.status]
`

// A role reserves its state: setting it, deciding on it and updating its
// column belong to the owner.
func TestStateOwner(t *testing.T) {
	root := lintRepo(t, map[string]string{
		"model/state.go": "package model\n\nconst Cancelled = \"cancelled\"\n",
		"orders/state.go": `package orders
import "app/model"
func Cancel(o *model.Order) { o.Status = model.Cancelled }
func Save(db DB) { db.Exec("UPDATE orders SET status = $1 WHERE id = $2") }`,
		"admin/tool.go": `package admin
import m "app/model"
func force(o *m.Order, db DB) {
 o.Status = m.Cancelled
 if o.Status != m.Cancelled { return }
 db.Exec("UPDATE orders o SET note = $1, " +
  "status = $2 WHERE o.id = $3")
 db.Exec("INSERT INTO orders (id, status) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET (note, status) = ($1, $2)")
}
func harmless(db DB) {
 db.Exec("UPDATE orders SET note = CASE WHEN status = 'x' THEN 'y' END WHERE status = 'x'")
 db.Exec("UPDATE invoices SET status = 'x'")
 db.Exec("SELECT status FROM orders WHERE status = 'x'")
 db.Exec("INSERT INTO orders (id, status) VALUES ($1, $2)")
 log(Order{Cancelled: true})
}`,
	})
	write(t, root, ConceptsPath, orderRole)
	require.ElementsMatch(t, []string{"admin/tool.go:4", "admin/tool.go:5", "admin/tool.go:6", "admin/tool.go:8"},
		lintItems(t, root, "invariant-owner"), "declaring the constant is not a use")
	sites, err := OwnerSites(context.Background(), root)
	require.NoError(t, err)
	var got []string
	for _, s := range sites {
		got = append(got, fmt.Sprintf("%s:%d %s %t", s.File, s.Line, s.What, s.Inside))
	}
	require.ElementsMatch(t, []string{
		"admin/tool.go:4 set model.Cancelled false",
		"admin/tool.go:5 decide on model.Cancelled false",
		"admin/tool.go:6 update orders.status false",
		"admin/tool.go:8 update orders.status false",
		"orders/state.go:3 set model.Cancelled true",
		"orders/state.go:4 update orders.status true",
	}, got)
	_, err = ParseConcepts([]byte("roles:\n  - name: x\n    owner: y\n    match:\n      columns: [status]\n"))
	require.ErrorIs(t, err, ErrConcepts)
}

func TestUpdatedColumns(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want bool
	}{
		{"UPDATE orders SET note = 'a; b', status = $1", true},
		{"UPDATE orders -- the table\nSET note = $1, -- where\n status = $2 WHERE id = 1", true},
		{"UPDATE orders SET late = a IS DISTINCT FROM b, status = $1", true},
		{"WITH p AS (UPDATE payments SET done = true RETURNING id) UPDATE orders SET status = $1", true},
		{"WITH p AS (INSERT INTO log (id) VALUES (1)) INSERT INTO orders (id) VALUES (1) ON CONFLICT (id) DO UPDATE SET status = excluded.status", true},
		{"UPDATE %s.orders SET status = $1", true},
		{`UPDATE ONLY "app"."orders" AS "o" SET "status" = $1`, true},
		{"UPDATE orders SET (note, status) = ($1, $2)", true},
		{"UPDATE orders SET is_open = COALESCE(status, 'open') = 'open'", false},
		{"UPDATE orders SET note = $1 -- , status = 'y'", false},
		{"UPDATE orders SET note = (SELECT max(x) FROM t WHERE status = 'x') WHERE status = 'x'", false},
		{"UPDATE payments SET status = $1", false},
		{"SELECT status FROM orders FOR UPDATE", false},
	} {
		require.Equal(t, tc.want, len(updatedColumns(tc.sql, []string{"orders.status"})) == 1, tc.sql)
	}
}

func TestStateInsideItsPackageAndShadowed(t *testing.T) {
	root := lintRepo(t, map[string]string{
		"model/state.go":  "package model\n\nconst Cancelled = \"c\"\n\nfunc set(o *O) { o.S = Cancelled }\n",
		"model/shadow.go": "package model\n\nfunc local() string { Cancelled := \"x\"; return Cancelled }\n",
		"dot/use.go":      "package dot\n\nimport . \"app/model\"\n\nfunc set(o *O) bool { return o.S == Cancelled }\n",
		"other/use.go":    "package other\n\nfunc set(o *O) { o.S = Cancelled }\n",
	})
	write(t, root, ConceptsPath, "roles:\n  - name: order-state\n    owner: orders\n    match:\n      states: [model.Cancelled]\n")
	require.ElementsMatch(t, []string{"model/state.go:5", "dot/use.go:5"}, lintItems(t, root, "invariant-owner"))
}
