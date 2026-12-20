package feature_test

import (
	"app/database/seeders"
	"app/services"
	"app/simulator"
	"app/tests"
	"go.laravel.com/db"
	"path/filepath"
	"testing"
)

func TestAccess(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	keys, err := seeders.SeedDemo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	const path = "/api/v1/executions"
	const grants = "/api/v1/admin/grants"
	body := map[string]any{"tool": "enrich_contact", "input": map[string]string{"contact_id": "demo_42"}}
	change := map[string]any{"tool": "enrich_contact", "agent_id": "north-worker", "granted": false}
	worker := c.WithToken(keys["north"]).WithHeader("Idempotency-Key", "request")

	p, err := simulator.Open(filepath.Join(t.TempDir(), "provider.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	services.From(ctx).Dispatch = func(id string) (simulator.Receipt, error) {
		return p.Execute(id, simulator.Success)
	}
	admin := c.WithToken(keys["admin"])
	reader := c.WithToken(keys["reader"])
	reader.GetJSON(grants).AssertOK()
	admin.GetJSON(grants).AssertOK()
	worker.GetJSON(grants).AssertStatus(401)
	worker.PutJSON(grants, change).AssertStatus(401)
	reader.PutJSON(grants, change).AssertStatus(403)
	admin.PostJSON(path, body).AssertStatus(401)
	c.PostJSON(path, body).AssertStatus(401)
	c.WithToken("invalid").PostJSON(path, body).AssertStatus(401)
	c.WithToken(keys["north"]).PostJSON(path, body).AssertStatus(422)
	for _, field := range []string{"tenant", "tenant_id", "agent_id", "price", "price_cents", "callback_url"} {
		body[field] = "override"
		worker.PostJSON(path, body).AssertStatus(422)
		delete(body, field)
	}
	worker.PostJSON(path, map[string]any{"tool": "enrich_contact", "input": map[string]string{"contact_id": "x", "tenant_id": "south"}}).AssertStatus(422)
	admin.PutJSON(grants, change).AssertOK()
	worker.PostJSON(path, body).AssertStatus(403)
	change["granted"] = true
	admin.PutJSON(grants, change).AssertOK()
	if _, err := db.Exec(ctx, "UPDATE agent_credentials SET revoked=TRUE WHERE agent_id=?", "south-worker"); err != nil {
		t.Fatal(err)
	}
	c.WithToken(keys["south"]).WithHeader("Idempotency-Key", "request").PostJSON(path, body).AssertStatus(401)
	if n, _, err := p.Counts(); err != nil || n != 0 {
		t.Fatalf("rejected dispatches=%d err=%v", n, err)
	}
	const limit = "/api/v1/admin/tenants/north/limit"
	reader.PutJSON(limit, map[string]int{"limit_cents": 0}).AssertStatus(403)
	admin.PutJSON(limit, map[string]int{"limit_cents": 25}).AssertOK()
	worker.PostJSON(path, body).AssertOK()
	worker.PostJSON(path, body).AssertOK()
	id, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE tenant_id='north' AND agent_id='north-worker'")
	if err != nil {
		t.Fatal(err)
	}
	worker.GetJSON(path + "/" + id).AssertOK()
	admin.PutJSON(limit, map[string]int{"limit_cents": 24}).AssertStatus(409)
	if _, err := db.Exec(ctx, "UPDATE agent_credentials SET revoked=(agent_id='north-worker')"); err != nil {
		t.Fatal(err)
	}
	c.WithToken(keys["south"]).GetJSON(path + "/" + id).AssertStatus(404)
	worker.GetJSON(path + "/" + id).AssertStatus(401)
	worker.PostJSON(path, body).AssertStatus(401)
	if n, _, err := p.Counts(); err != nil || n != 1 {
		t.Fatalf("dispatches=%d err=%v", n, err)
	}
}
