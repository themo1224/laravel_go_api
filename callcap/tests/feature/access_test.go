package feature_test

import (
	"app/database/seeders"
	"app/services"
	"app/tests"
	"app/tests/simulator"
	"context"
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
	worker.PostJSON(path, body).AssertStatus(503).AssertJSON(map[string]string{"reason": "admission_unavailable"})

	p, err := simulator.Open(filepath.Join(t.TempDir(), "provider.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	var admitted services.Admission
	services.From(ctx).Admit = func(_ context.Context, a services.Admission) error {
		admitted = a
		_, err := p.Execute(a.AgentID, simulator.Success)
		return err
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
	worker.PostJSON(path, body).AssertStatus(202)
	if admitted.TenantID != "north" || admitted.AgentID != "north-worker" || admitted.Key != "request" || admitted.ContactID != "demo_42" {
		t.Fatalf("unexpected admission %+v", admitted)
	}
	if n, _, err := p.Counts(); err != nil || n != 1 {
		t.Fatalf("dispatches=%d err=%v", n, err)
	}
}
