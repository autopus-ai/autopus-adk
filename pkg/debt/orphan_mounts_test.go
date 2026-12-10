package debt

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A route a handler registers on a group passed in is resolved to the
// prefix the group was mounted at, and a {name} placeholder in a client
// path matches one literal route segment. Positive controls: an uncalled
// route under the mounted group is still reported with its full path, a
// call of the same relative path under another prefix does not count, and
// a {action} call does not reach a route under another group.
func TestOrphans_MountedGroupsAndPlaceholders(t *testing.T) {
	root, client := t.TempDir(), filepath.Join(t.TempDir(), "desktop")
	for _, dir := range []string{root, client} {
		out, err := exec.Command("git", "init", "-q", dir).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	write(t, root, "server/module.go", "package server\n\nimport \"example.com/app/handlers\"\n\n"+
		"type Module struct {\n\treviews  *handlers.ReviewHandler\n\tsymphony *handlers.SymphonyHandler\n\tsearch   *handlers.SearchHandler\n}\n\n"+
		"func (m *Module) Routes(app *fiber.App) {\n\tv1 := app.Group(\"/api/v1\")\n"+
		"\tsym := v1.Group(\"/workspaces/:workspaceId/symphony\",\n\t\tauth,\n\t)\n"+
		"\tm.symphony.RegisterRoutes(sym)\n\tm.reviews.RegisterRoutes(sym)\n"+
		"\tm.search.RegisterRoutes(v1.Group(\"/workspaces/:workspaceId\"))\n"+
		"\tm.registerMemory(v1.Group(\"/workspaces\"))\n"+
		"\tagents := v1.Group(\"/workspaces/:workspaceId/agents\")\n\tagents.Post(\"/enable\", enableAgents)\n}\n\n"+
		"func (m *Module) registerMemory(workspaces fiber.Router) {\n\tworkspaces.Get(\"/:workspaceId/memory/context\", getContext)\n}\n")
	write(t, root, "handlers/review.go", "package handlers\n\ntype ReviewHandler struct{}\n\n"+
		"func (h *ReviewHandler) RegisterRoutes(router fiber.Router) {\n"+
		"\trouter.Post(\"/review-runs/readiness\", h.Readiness)\n\trouter.Get(\"/review-runs/:id/ghost\", h.Ghost)\n}\n")
	write(t, root, "handlers/symphony.go", "package handlers\n\ntype SymphonyHandler struct{}\n\n"+
		"func (h *SymphonyHandler) RegisterRoutes(router fiber.Router) {\n"+
		"\trouter.Post(\"/enable\", h.Enable)\n\trouter.Post(\"/disable\", h.Disable)\n}\n")
	write(t, root, "handlers/search.go", "package handlers\n\ntype SearchHandler struct{}\n\n"+
		"func (h *SearchHandler) RegisterRoutes(app fiber.Router) {\n\tapp.Get(\"/messages/search\", h.Search)\n}\n")
	write(t, client, "src/api.rs", "fn calls(base: &str, workspace_id: &str, action: &str, id: &str) {\n"+
		"    get(format!(\"/workspaces/{workspace_id}/symphony/review-runs/readiness\"));\n"+
		"    post(&format!(\"/workspaces/{workspace_id}/symphony/{action}\"));\n"+
		"    get(&format!(\"/workspaces/{workspace_id}/messages/search\"));\n"+
		"    get(format!(\"{}/api/v1/workspaces/{}/memory/context\", base, workspace_id));\n"+
		"    get(format!(\"/other/review-runs/{id}/ghost\"));\n}\n")
	items, _, err := Orphans(context.Background(), root, []string{client})
	require.NoError(t, err)
	var got []string
	for _, it := range items {
		if OrphanSort(it) == OrphanRoute {
			got = append(got, strings.SplitN(strings.TrimPrefix(it.Text, OrphanRoute+" "), ": ", 2)[0])
		}
	}
	assert.ElementsMatch(t, []string{
		"/api/v1/workspaces/:workspaceId/symphony/review-runs/:id/ghost",
		"/api/v1/workspaces/:workspaceId/agents/enable",
	}, got)
}

// A placeholder stands for a route literal only with care. Each reported
// route below is a control for one rule: a lone literal beside a
// placeholder (messages/${kind}), a segment that mixes text with a
// placeholder (step-up${suffix}), a placeholder named for an id, a probe
// in a test-support file, and a static route next to a parameter
// (preparations is not :runId). armings is the positive case.
func TestOrphans_PlaceholderControls(t *testing.T) {
	root := t.TempDir()
	out, err := exec.Command("git", "init", "-q", root).CombinedOutput()
	require.NoError(t, err, string(out))
	write(t, root, "server/routes.go", "package server\n\nfunc Routes(app *App) {\n\tws := app.Group(\"/api/v1/workspaces/:workspaceId\")\n"+
		"\tws.Get(\"/messages/pinned\", h)\n\tws.Get(\"/marketing/sops\", h)\n\tws.Get(\"/agents/sub-teams\", h)\n"+
		"\tws.Get(\"/agents/:agentId/exploration-tier\", h)\n\tws.Get(\"/review-runs/:runId\", h)\n"+
		"\tws.Post(\"/review-runs/preparations\", h)\n\tws.Post(\"/marketing/autonomy/armings\", h)\n}\n")
	write(t, root, "web/src/api.ts", "export function calls(ws: string, kind: string, suffix: string, route: string, resource: R) {\n"+
		"  get(`/messages/${kind}`)\n  get(`/workspaces/${ws}/marketing/step-up${suffix}`)\n"+
		"  get(`/workspaces/${ws}/agents/${resource.id}`)\n  post(`/workspaces/${ws}/review-runs/preparations`)\n"+
		"  post(`/workspaces/${ws}/marketing/autonomy/${route}`)\n}\n")
	write(t, root, "web/e2e/probe.mjs", "for (const subPath of SUB) {\n  get(`/api/v1/workspaces/${ws}/agents/${agentId}/${subPath}`)\n}\n")
	items, _, err := Orphans(context.Background(), root, nil)
	require.NoError(t, err)
	var got []string
	for _, it := range items {
		if OrphanSort(it) == OrphanRoute {
			got = append(got, strings.SplitN(strings.TrimPrefix(it.Text, OrphanRoute+" "), ": ", 2)[0])
		}
	}
	ws := "/api/v1/workspaces/:workspaceId"
	assert.ElementsMatch(t, []string{ws + "/messages/pinned", ws + "/marketing/sops", ws + "/agents/sub-teams",
		ws + "/agents/:agentId/exploration-tier", ws + "/review-runs/:runId"}, got)
}

// The mount index resolves a receiver by the caller's own scope: a
// parameter by its declared type (not a same-named variable another
// function made), and it leaves a chain it cannot type (s.Legacy.Audit)
// unresolved rather than guessing. Each uncalled route stays reported.
// Fiber's optional and constrained parameters (:id?, :id<int>) are
// parameters.
func TestOrphans_MountCalleeAndFiberParams(t *testing.T) {
	root, client := t.TempDir(), filepath.Join(t.TempDir(), "desktop")
	for _, dir := range []string{root, client} {
		out, err := exec.Command("git", "init", "-q", dir).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	for _, h := range []string{"Audit", "Billing"} {
		write(t, root, "handlers/"+strings.ToLower(h)+".go", "package handlers\n\ntype "+h+"Handler struct{}\n\n"+
			"func New"+h+"Handler() *"+h+"Handler { return &"+h+"Handler{} }\n\n"+
			"func (h *"+h+"Handler) RegisterRoutes(app fiber.Router) {\n\tapp.Get(\"/export\", h.Export)\n}\n")
	}
	write(t, root, "legacyapi/module.go", "package legacyapi\n\ntype Module struct {\n\tAudit *AuditHandler\n}\n\ntype AuditHandler struct{}\n\n"+
		"func (h *AuditHandler) RegisterRoutes(app fiber.Router) {\n\tapp.Get(\"/download\", h.Export)\n}\n")
	write(t, root, "server/server.go", "package server\n\ntype Server struct {\n\taudit   *handlers.AuditHandler\n\tbilling *handlers.BillingHandler\n"+
		"\tLegacy  *legacyapi.Module\n}\n\nfunc NewServer() *Server {\n\th := handlers.NewAuditHandler()\n"+
		"\treturn &Server{audit: h, billing: handlers.NewBillingHandler()}\n}\n\n"+
		"func (s *Server) Routes(app *fiber.App) {\n\tv1 := app.Group(\"/api/v1\")\n\ts.audit.RegisterRoutes(v1.Group(\"/audit\"))\n"+
		"\tmountBilling(v1, s.billing)\n\ts.Legacy.Audit.RegisterRoutes(app.Group(\"/legacy/audit\"))\n"+
		"\tapp.Get(\"/api/v1/users/:userId?\", getUser)\n\tapp.Get(\"/api/v1/orders/:orderId<int>\", getOrder)\n}\n\n"+
		"func mountBilling(v1 fiber.Router, h *handlers.BillingHandler) {\n\th.RegisterRoutes(v1.Group(\"/billing\"))\n}\n")
	write(t, client, "src/api.rs", "fn calls(user_id: &str, order_id: &str) {\n    get(\"/other/billing/export\");\n"+
		"    get(format!(\"/api/v1/users/{user_id}\"));\n    get(format!(\"/api/v1/orders/{order_id}\"));\n}\n")
	items, _, err := Orphans(context.Background(), root, []string{client})
	require.NoError(t, err)
	var got []string
	for _, it := range items {
		if OrphanSort(it) == OrphanRoute {
			got = append(got, strings.SplitN(strings.TrimPrefix(it.Text, OrphanRoute+" "), ": ", 2)[0])
		}
	}
	// /other/billing/export names billing/export only when the prefix is
	// unknown; resolved through the parameter's type it is not the route.
	assert.ElementsMatch(t, []string{"/api/v1/audit/export", "/api/v1/billing/export", "/download"}, got)
}
