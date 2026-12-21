package feature_test

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"app/database/seeders"
	"app/services"
	"app/simulator"
	"app/tests"
	"go.laravel.com/db"
)

func TestAdminAPI(t *testing.T) {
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
	worker := c.WithToken(keys["north"])
	body := map[string]any{"tool": "enrich_contact", "input": map[string]string{"contact_id": "demo_42"}}

	c.GetJSON("/api/v1/admin/me").AssertStatus(401)
	worker.GetJSON("/api/v1/admin/me").AssertStatus(401)
	admin.GetJSON("/api/v1/admin/me").AssertOK().AssertJSONPath("id", "admin").AssertJSONPath("role", "admin")
	reader.GetJSON("/api/v1/admin/me").AssertOK().AssertJSONPath("role", "reader")

	admin.GetJSON("/api/v1/admin/balances").AssertOK().AssertJSONPath("can_edit", true)
	reader.GetJSON("/api/v1/admin/balances").AssertOK().AssertJSONPath("can_edit", false)
	admin.GetJSON("/api/v1/admin/overview?period=invalid").AssertStatus(422)
	worker.WithHeader("Idempotency-Key", "overview-spent").PostJSON("/api/v1/executions", body).AssertOK()
	spentID, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE request_key='overview-spent'")
	if err != nil {
		t.Fatal(err)
	}
	chargeAt, err := db.SelectOne[time.Time](ctx, "SELECT created_at FROM ledger WHERE execution_id=? AND event='charge'", spentID)
	if err != nil {
		t.Fatal(err)
	}
	period := chargeAt.UTC().Format("2006-01")
	dayIndex := chargeAt.UTC().Day() - 1
	admin.GetJSON("/api/v1/admin/overview?period="+period).
		AssertOK().
		AssertJSONPath("period", period).
		AssertJSONPath("can_edit_limits", true).
		AssertJSONPath("balances.0.spent", 25).
		AssertJSONPath(fmt.Sprintf("daily_spend.%d.date", dayIndex), chargeAt.UTC().Format("2006-01-02")).
		AssertJSONPath(fmt.Sprintf("daily_spend.%d.spent_cents", dayIndex), 25)
	reader.GetJSON("/api/v1/admin/overview?period="+period).AssertOK().AssertJSONPath("can_edit_limits", false)
	reader.PutJSON("/api/v1/admin/tenants/south/limit", map[string]int{"limit_cents": 0}).AssertStatus(403)

	admin.PutJSON("/api/v1/admin/tenants/south/limit", map[string]int{"limit_cents": 0}).AssertOK()
	denied := c.WithToken(keys["south"]).WithHeader("Idempotency-Key", "admin-api-deny")
	denied.PostJSON("/api/v1/executions", body).AssertStatus(409)
	denyID, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE tenant_id='south' AND request_key='admin-api-deny'")
	if err != nil {
		t.Fatal(err)
	}

	reader.GetJSON("/api/v1/admin/executions?id="+denyID).AssertOK().AssertJSONPath("data.0.id", denyID)
	admin.GetJSON("/api/v1/admin/executions/"+denyID).
		AssertOK().
		AssertJSONPath("execution.tenant_id", "south").
		AssertJSONPath("execution.status", "budget_exceeded").
		AssertJSONPath("execution.reason", "denied").
		AssertJSONPath("execution.price", 25)
	admin.GetJSON("/api/v1/admin/executions/missing").AssertStatus(404)

	admin.PutJSON("/api/v1/admin/tenants/north/limit", map[string]int{"limit_cents": 100}).AssertOK()
	s.Dispatch = func(id string) (simulator.Receipt, error) { return p.Execute(id, simulator.LoseResponse) }
	held := c.WithToken(keys["north"]).WithHeader("Idempotency-Key", "admin-api-hold")
	held.PostJSON("/api/v1/executions", body).AssertStatus(202)
	holdID, err := db.SelectOne[string](ctx, "SELECT id FROM executions WHERE request_key='admin-api-hold'")
	if err != nil {
		t.Fatal(err)
	}
	admin.GetJSON("/api/v1/admin/executions/"+holdID).
		AssertOK().
		AssertJSONPath("execution.status", "held").
		AssertJSONPath("receipt.status", "succeeded")
}
