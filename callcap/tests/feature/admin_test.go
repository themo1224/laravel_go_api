package feature_test

import (
	"net/url"
	"path/filepath"
	"testing"

	"app/database/seeders"
	"app/services"
	"app/simulator"
	"app/tests"
	"go.laravel.com/db"
)

func TestAdminReview(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	keys, err := seeders.SeedDemo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p, err := simulator.Open(filepath.Join(t.TempDir(), "provider.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	s := services.From(ctx)
	s.Dispatch = func(id string) (simulator.Receipt, error) { return p.Execute(id, simulator.Success) }
	s.Lookup = p.Lookup

	c.Get("/admin").AssertRedirect("/login")
	c.Get("/admin/executions").AssertRedirect("/login")
	c.From("/login").Post("/login", url.Values{"token": {"nope"}}).AssertRedirectBackWithErrors("token")

	c.Post("/login", url.Values{"token": {keys["admin"]}}).AssertRedirect("/admin")
	c.Get("/admin").AssertOK().AssertInertia("Admin/Balances").AssertProp("canEdit", true)
	c.Get("/admin/grants").AssertOK().AssertInertia("Admin/Grants").AssertProp("canEdit", true)

	c.Put("/admin/tenants/north/limit", url.Values{"limit_cents": {"50"}}).AssertRedirect("/admin")
	c.Put("/admin/grants", url.Values{"agent_id": {"north-worker"}, "tool": {"enrich_contact"}, "granted": {"false"}}).AssertRedirect("/admin/grants")
	c.AssertDatabaseHas("policy_changes", db.Values{"actor": "admin", "kind": "limit", "target": "north", "previous": "100", "next": "50"})
	c.AssertDatabaseHas("policy_changes", db.Values{"actor": "admin", "kind": "grant", "target": "north-worker", "previous": "true", "next": "false"})
	c.Put("/admin/grants", url.Values{"agent_id": {"north-worker"}, "tool": {"enrich_contact"}, "granted": {"true"}}).AssertRedirect("/admin/grants")
	c.Put("/admin/tenants/north/limit", url.Values{"limit_cents": {"100"}}).AssertRedirect("/admin")

	worker := c.WithToken(keys["north"]).WithHeader("Idempotency-Key", "review-ok")
	body := map[string]any{"tool": "enrich_contact", "input": map[string]string{"contact_id": "demo_42"}}
	worker.PostJSON("/api/v1/executions", body).AssertOK()
	id, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE tenant_id='north' AND request_key='review-ok'")
	if err != nil {
		t.Fatal(err)
	}

	c.Put("/admin/tenants/north/limit", url.Values{"limit_cents": {"100"}}).AssertRedirect("/admin")
	c.Put("/admin/tenants/south/limit", url.Values{"limit_cents": {"0"}}).AssertRedirect("/admin")
	denied := c.WithToken(keys["south"]).WithHeader("Idempotency-Key", "review-deny")
	denied.PostJSON("/api/v1/executions", body).AssertStatus(409)
	denyID, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE tenant_id='south' AND request_key='review-deny'")
	if err != nil {
		t.Fatal(err)
	}

	c.Get("/admin/executions?id="+id).AssertOK().AssertInertia("Admin/Executions/Index").AssertProp("executions.data.0.id", id)
	c.Get("/admin/executions/"+id).
		AssertOK().
		AssertInertia("Admin/Executions/Show").
		AssertProp("execution.tenant_id", "north").
		AssertProp("execution.status", "succeeded").
		AssertProp("execution.reason", "charged").
		AssertProp("execution.price", 25).
		AssertProp("execution.ledger.0.event", "reserve").
		AssertProp("execution.ledger.1.event", "charge")
	c.Get("/admin/executions/"+denyID).
		AssertOK().
		AssertProp("execution.tenant_id", "south").
		AssertProp("execution.status", "budget_exceeded").
		AssertProp("execution.reason", "denied")
	c.Get("/admin/executions/missing").AssertNotFound()

	s.Dispatch = func(id string) (simulator.Receipt, error) { return p.Execute(id, simulator.LoseResponse) }
	heldWorker := c.WithToken(keys["north"]).WithHeader("Idempotency-Key", "review-hold")
	heldWorker.PostJSON("/api/v1/executions", body).AssertStatus(202)
	holdID, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE request_key='review-hold'")
	if err != nil {
		t.Fatal(err)
	}
	c.Get("/admin/executions/"+holdID).
		AssertOK().
		AssertInertia("Admin/Executions/Show").
		AssertProp("execution.status", "held").
		AssertProp("receipt.status", "succeeded")

	c.Post("/logout", nil).AssertRedirect("/login")
	c.Post("/login", url.Values{"token": {keys["reader"]}}).AssertRedirect("/admin")
	c.Get("/admin").AssertOK().AssertInertia("Admin/Balances").AssertProp("canEdit", false)
	c.Get("/admin/grants").AssertOK().AssertProp("canEdit", false)
	c.Put("/admin/tenants/north/limit", url.Values{"limit_cents": {"10"}}).AssertStatus(403)
	c.Put("/admin/grants", url.Values{"agent_id": {"north-worker"}, "tool": {"enrich_contact"}, "granted": {"false"}}).AssertStatus(403)
	c.Get("/admin/executions/"+id).AssertOK().AssertProp("execution.id", id)
	if n, _, err := p.Counts(); err != nil || n != 2 {
		t.Fatalf("provider requests=%d err=%v", n, err)
	}
}
