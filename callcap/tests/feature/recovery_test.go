package feature_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"app/bootstrap"
	"app/database/seeders"
	"app/services"
	"app/simulator"
	"app/tests"
	laravel "go.laravel.com"
	"go.laravel.com/db"
)

func openSim(t *testing.T, path string) *simulator.Provider {
	t.Helper()
	p, err := simulator.Open(path)
	check(t, err)
	return p
}

func bindProvider(s *services.Services, p *simulator.Provider, mode simulator.Mode) {
	s.Dispatch = func(id string) (simulator.Receipt, error) { return p.Execute(id, mode) }
	s.Lookup = p.Lookup
}

func northCall(key string) services.Admission {
	return services.Admission{Agent: services.Agent{TenantID: "north", AgentID: "north-worker", Granted: true}, Key: key, ContactID: "demo"}
}

func balances(ctx context.Context, tenant string) (held, spent int64, err error) {
	row, err := db.SelectOne[struct {
		Held  int64
		Spent int64
	}](ctx, "SELECT held,spent FROM balances WHERE tenant_id=?", tenant)
	return row.Held, row.Spent, err
}

func TestCrashBeforeDispatch(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	_, err := seeders.SeedDemo(ctx)
	check(t, err)
	s := services.From(ctx)
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	p := openSim(t, filepath.Join(t.TempDir(), "provider.db"))
	defer p.Close()
	s.Dispatch = nil
	hold, err := s.Execute(ctx, northCall("before"))
	check(t, err)
	if hold.Status != "held" {
		t.Fatal(hold)
	}
	if n, _, err := p.Counts(); err != nil || n != 0 {
		t.Fatalf("dispatched before recovery: %d %v", n, err)
	}
	bindProvider(s, p, simulator.Success)
	now = now.Add(6 * time.Second)
	report, err := s.Reconcile(ctx)
	check(t, err)
	if report.Settled != 1 {
		t.Fatal(report)
	}
	e, err := services.Read(ctx, northCall("before").Agent, hold.ID)
	check(t, err)
	if e.Status != "succeeded" {
		t.Fatal(e)
	}
	if n, b, err := p.Counts(); err != nil || n != 1 || b != 1 {
		t.Fatalf("requests=%d bills=%d err=%v", n, b, err)
	}
	check(t, services.CheckLedger(ctx))
}

func TestCrashAfterBilling(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	_, err := seeders.SeedDemo(ctx)
	check(t, err)
	s := services.From(ctx)
	path := filepath.Join(t.TempDir(), "provider.db")
	p := openSim(t, path)
	bindProvider(s, p, simulator.LoseResponse)
	hold, err := s.Execute(ctx, northCall("billed"))
	check(t, err)
	if hold.Status != "held" {
		t.Fatal(hold)
	}
	check(t, p.Close())
	p = openSim(t, path)
	defer p.Close()
	bindProvider(s, p, simulator.Success)
	for range 2 {
		_, err = s.Reconcile(ctx)
		check(t, err)
	}
	e, err := services.Read(ctx, northCall("billed").Agent, hold.ID)
	check(t, err)
	if e.Status != "succeeded" {
		t.Fatal(e)
	}
	n, err := db.SelectOne[int64](ctx, "SELECT count(*) FROM ledger WHERE execution_id=? AND event<>'reserve'", hold.ID)
	check(t, err)
	held, spent, err := balances(ctx, "north")
	check(t, err)
	if n != 1 || held != 0 || spent != 25 {
		t.Fatalf("terminal=%d held=%d spent=%d", n, held, spent)
	}
	if _, bills, err := p.Counts(); err != nil || bills != 1 {
		t.Fatalf("bills=%d err=%v", bills, err)
	}
	_, err = s.Reconcile(ctx)
	check(t, err)
	n, err = db.SelectOne[int64](ctx, "SELECT count(*) FROM ledger WHERE execution_id=? AND event<>'reserve'", hold.ID)
	check(t, err)
	if n != 1 {
		t.Fatal("repeated settlement changed terminal events")
	}
	check(t, services.CheckLedger(ctx))
}

func TestCrashDuringSettlement(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	_, err := seeders.SeedDemo(ctx)
	check(t, err)
	s := services.From(ctx)
	p := openSim(t, filepath.Join(t.TempDir(), "provider.db"))
	defer p.Close()
	s.Dispatch = nil
	hold, err := s.Execute(ctx, northCall("settle"))
	check(t, err)
	_, err = p.Execute(hold.ID, simulator.Success)
	check(t, err)
	_, err = db.Exec(ctx, "UPDATE balances SET held=0 WHERE tenant_id='north'")
	check(t, err)
	if _, err = services.Settle(ctx, hold.ID, simulator.Receipt{Status: "succeeded", ChargedCents: 25}); err == nil {
		t.Fatal("expected settlement rollback")
	}
	e, err := services.Read(ctx, northCall("settle").Agent, hold.ID)
	check(t, err)
	if e.Status != "held" {
		t.Fatal(e)
	}
	_, err = db.Exec(ctx, "UPDATE balances SET held=25 WHERE tenant_id='north'")
	check(t, err)
	bindProvider(s, p, simulator.Success)
	now := time.Now().UTC().Add(6 * time.Second)
	s.Now = func() time.Time { return now }
	_, err = s.Reconcile(ctx)
	check(t, err)
	e, err = services.Read(ctx, northCall("settle").Agent, hold.ID)
	check(t, err)
	if e.Status != "succeeded" {
		t.Fatal(e)
	}
	n, err := db.SelectOne[int64](ctx, "SELECT count(*) FROM ledger WHERE execution_id=? AND event='charge'", hold.ID)
	check(t, err)
	if n != 1 {
		t.Fatal(n)
	}
	check(t, services.CheckLedger(ctx))
}

func TestMissingProviderAnswerKeepsHold(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	_, err := seeders.SeedDemo(ctx)
	check(t, err)
	s := services.From(ctx)
	s.Dispatch = func(string) (simulator.Receipt, error) {
		return simulator.Receipt{}, simulator.ErrLostResponse
	}
	s.Lookup = func(string) (simulator.Receipt, error) {
		return simulator.Receipt{}, sql.ErrNoRows
	}
	hold, err := s.Execute(ctx, northCall("missing"))
	check(t, err)
	if hold.Status != "held" {
		t.Fatal(hold)
	}
	report, err := s.Reconcile(ctx)
	check(t, err)
	if report.Held != 1 || report.Settled != 0 {
		t.Fatal(report)
	}
	held, spent, err := balances(ctx, "north")
	check(t, err)
	if held != 25 || spent != 0 {
		t.Fatalf("held=%d spent=%d", held, spent)
	}
	e, err := services.Read(ctx, northCall("missing").Agent, hold.ID)
	check(t, err)
	if e.Status != "held" {
		t.Fatal(e)
	}
	check(t, services.CheckLedger(ctx))
}

func TestExpiredDedupDoesNotRedispatch(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	_, err := seeders.SeedDemo(ctx)
	check(t, err)
	s := services.From(ctx)
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	s.Dispatch = nil
	hold, err := s.Execute(ctx, northCall("expired"))
	check(t, err)
	started := now.Add(-25 * time.Hour)
	_, err = db.Exec(ctx, "UPDATE executions SET dispatch_started_at=? WHERE id=?", started, hold.ID)
	check(t, err)
	s.Lookup = func(string) (simulator.Receipt, error) { return simulator.Receipt{}, sql.ErrNoRows }
	s.Dispatch = func(string) (simulator.Receipt, error) {
		t.Fatal("redispatched after dedup expiry")
		return simulator.Receipt{}, nil
	}
	report, err := s.Reconcile(ctx)
	check(t, err)
	if report.Held != 1 {
		t.Fatal(report)
	}
	reason, err := db.SelectOne[string](ctx, "SELECT lookup_error FROM executions WHERE id=?", hold.ID)
	check(t, err)
	if reason != "dedup_expired" {
		t.Fatal(reason)
	}
	held, spent, err := balances(ctx, "north")
	check(t, err)
	if held != 25 || spent != 0 {
		t.Fatalf("held=%d spent=%d", held, spent)
	}
}

func TestRepeatedSettlement(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	_, err := seeders.SeedDemo(ctx)
	check(t, err)
	s := services.From(ctx)
	p := openSim(t, filepath.Join(t.TempDir(), "provider.db"))
	defer p.Close()
	bindProvider(s, p, simulator.Success)
	e, err := s.Execute(ctx, northCall("once"))
	check(t, err)
	if e.Status != "succeeded" {
		t.Fatal(e)
	}
	for range 2 {
		_, err = services.Settle(ctx, e.ID, simulator.Receipt{Status: "succeeded", ChargedCents: 25})
		check(t, err)
		_, err = s.Reconcile(ctx)
		check(t, err)
	}
	n, err := db.SelectOne[int64](ctx, "SELECT count(*) FROM ledger WHERE execution_id=? AND event<>'reserve'", e.ID)
	check(t, err)
	held, spent, err := balances(ctx, "north")
	check(t, err)
	if n != 1 || held != 0 || spent != 25 {
		t.Fatalf("terminal=%d held=%d spent=%d", n, held, spent)
	}
	check(t, services.CheckLedger(ctx))
}

func TestCompetingReconcilers(t *testing.T) {
	if os.Getenv("CALLCAP_RACE_DB") == "" {
		t.Skip("requires a migrated disposable PostgreSQL database")
	}
	t.Setenv("DATABASE_URL", os.Getenv("CALLCAP_RACE_DB"))
	t.Chdir("../..")
	app, err := laravel.New(bootstrap.Options())
	check(t, err)
	defer app.Close()
	ctx := app.Context(t.Context())
	if db.From(ctx).Dialect() != db.Postgres || db.From(ctx).InTransaction() {
		t.Fatal("requires independent PostgreSQL transactions")
	}
	s := services.From(ctx)
	p := openSim(t, filepath.Join(t.TempDir(), "provider.db"))
	defer p.Close()
	bindProvider(s, p, simulator.LoseResponse)
	id := rand.Text()
	_, err = db.Exec(ctx, "INSERT INTO tenants(id,name,monthly) VALUES(?,?,100)", id, id)
	check(t, err)
	_, err = db.Exec(ctx, "INSERT INTO agents(id,tenant_id) VALUES(?,?)", id, id)
	check(t, err)
	hold, err := s.Execute(ctx, services.Admission{Agent: services.Agent{TenantID: id, AgentID: id, Granted: true}, Key: "recover", ContactID: "demo"})
	check(t, err)
	if hold.Status != "held" {
		t.Fatal(hold)
	}
	bindProvider(s, p, simulator.Success)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 2 {
		wg.Go(func() {
			<-start
			if _, err := s.Reconcile(ctx); err != nil {
				t.Errorf("reconcile: %v", err)
			}
		})
	}
	close(start)
	wg.Wait()
	_, err = s.Reconcile(ctx)
	check(t, err)
	status, err := db.SelectOne[string](ctx, "SELECT status FROM executions WHERE id=?", hold.ID)
	check(t, err)
	n, err := db.SelectOne[int64](ctx, "SELECT count(*) FROM ledger WHERE execution_id=? AND event<>'reserve'", hold.ID)
	check(t, err)
	held, spent, err := balances(ctx, id)
	check(t, err)
	requests, bills, err := p.Counts()
	check(t, err)
	t.Logf("status=%s terminal=%d held=%d spent=%d requests=%d bills=%d", status, n, held, spent, requests, bills)
	if status != "succeeded" || n != 1 || held != 0 || spent != 25 || bills != 1 {
		t.Fatal("recovery mismatch")
	}
	check(t, services.CheckLedger(ctx))
}
