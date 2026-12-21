package feature_test

import (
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

	admin := c.WithToken(keys["admin"])
	reader := c.WithToken(keys["reader"])
	body := map[string]any{"tool": "enrich_contact", "input": map[string]string{"contact_id": "demo_42"}}

	admin.GetJSON("/api/v1/admin/balances").AssertOK().AssertJSONPath("can_edit", true)
	admin.GetJSON("/api/v1/admin/grants").AssertOK()
	admin.PutJSON("/api/v1/admin/tenants/north/limit", map[string]int{"limit_cents": 50}).AssertOK()
	admin.PutJSON("/api/v1/admin/grants", map[string]any{"agent_id": "north-worker", "tool": "enrich_contact", "granted": false}).AssertOK()
	c.AssertDatabaseHas("policy_changes", db.Values{"actor": "admin", "kind": "limit", "target": "north", "previous": "100", "next": "50"})
	c.AssertDatabaseHas("policy_changes", db.Values{"actor": "admin", "kind": "grant", "target": "north-worker", "previous": "true", "next": "false"})
	admin.PutJSON("/api/v1/admin/grants", map[string]any{"agent_id": "north-worker", "tool": "enrich_contact", "granted": true}).AssertOK()
	admin.PutJSON("/api/v1/admin/tenants/north/limit", map[string]int{"limit_cents": 100}).AssertOK()

	worker := c.WithToken(keys["north"]).WithHeader("Idempotency-Key", "review-ok")
	worker.PostJSON("/api/v1/executions", body).AssertOK()
	id, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE tenant_id='north' AND request_key='review-ok'")
	if err != nil {
		t.Fatal(err)
	}

	admin.PutJSON("/api/v1/admin/tenants/south/limit", map[string]int{"limit_cents": 0}).AssertOK()
	denied := c.WithToken(keys["south"]).WithHeader("Idempotency-Key", "review-deny")
	denied.PostJSON("/api/v1/executions", body).AssertStatus(409)
	denyID, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE tenant_id='south' AND request_key='review-deny'")
	if err != nil {
		t.Fatal(err)
	}

	admin.GetJSON("/api/v1/admin/executions?id="+id).AssertOK().AssertJSONPath("data.0.id", id)
	admin.GetJSON("/api/v1/admin/executions/"+id).
		AssertOK().
		AssertJSONPath("execution.tenant_id", "north").
		AssertJSONPath("execution.status", "succeeded").
		AssertJSONPath("execution.reason", "charged").
		AssertJSONPath("execution.price", 25).
		AssertJSONPath("execution.ledger.0.event", "reserve").
		AssertJSONPath("execution.ledger.1.event", "charge")
	admin.GetJSON("/api/v1/admin/executions/"+denyID).
		AssertOK().
		AssertJSONPath("execution.tenant_id", "south").
		AssertJSONPath("execution.status", "budget_exceeded").
		AssertJSONPath("execution.reason", "denied")
	admin.GetJSON("/api/v1/admin/executions/missing").AssertStatus(404)

	s.Dispatch = func(id string) (simulator.Receipt, error) { return p.Execute(id, simulator.LoseResponse) }
	heldWorker := c.WithToken(keys["north"]).WithHeader("Idempotency-Key", "review-hold")
	heldWorker.PostJSON("/api/v1/executions", body).AssertStatus(202)
	holdID, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE request_key='review-hold'")
	if err != nil {
		t.Fatal(err)
	}
	admin.GetJSON("/api/v1/admin/executions/"+holdID).
		AssertOK().
		AssertJSONPath("execution.status", "held").
		AssertJSONPath("receipt.status", "succeeded")

	reader.GetJSON("/api/v1/admin/balances").AssertOK().AssertJSONPath("can_edit", false)
	reader.PutJSON("/api/v1/admin/tenants/north/limit", map[string]int{"limit_cents": 10}).AssertStatus(403)
	reader.PutJSON("/api/v1/admin/grants", map[string]any{"agent_id": "north-worker", "tool": "enrich_contact", "granted": false}).AssertStatus(403)
	reader.GetJSON("/api/v1/admin/executions/"+id).AssertOK().AssertJSONPath("execution.id", id)
	if n, _, err := p.Counts(); err != nil || n != 2 {
		t.Fatalf("provider requests=%d err=%v", n, err)
	}
}
