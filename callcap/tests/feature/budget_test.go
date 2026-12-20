package feature_test

import (
	"crypto/rand"
	"errors"
	"fmt"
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

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBudgetRace(t *testing.T) {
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
	p, err := simulator.Open(filepath.Join(t.TempDir(), "provider.db"))
	check(t, err)
	defer p.Close()
	s.Dispatch = func(id string) (simulator.Receipt, error) { return p.Execute(id, simulator.Success) }
	create := func() services.Admission {
		id := rand.Text()
		_, err := db.Exec(ctx, "INSERT INTO tenants(id,name,monthly) VALUES(?,?,100)", id, id)
		check(t, err)
		_, err = db.Exec(ctx, "INSERT INTO agents(id,tenant_id) VALUES(?,?)", id, id)
		check(t, err)
		return services.Admission{Agent: services.Agent{TenantID: id, AgentID: id, Granted: true}, Key: "single", ContactID: "demo"}
	}
	run := func(n int, fn func(int)) {
		var wg, ready sync.WaitGroup
		start := make(chan struct{})
		ready.Add(n)
		for i := range n {
			wg.Go(func() { ready.Done(); <-start; fn(i) })
		}
		ready.Wait()
		close(start)
		wg.Wait()
	}
	verify := func(a services.Admission, want string, bills int) {
		totals, err := db.SelectOne[string](ctx, `SELECT concat(count(distinct e.id), '/', count(*) FILTER(WHERE event='reserve'), '/', count(*) FILTER(WHERE event='charge'), '/', count(*) FILTER(WHERE event='budget_exceeded'), '/',sum(held_delta),'/',sum(spent_delta))
 FROM executions e JOIN ledger l ON e.id=l.execution_id WHERE e.tenant_id=?`, a.TenantID)
		check(t, err)
		n, b, err := p.Counts()
		check(t, err)
		t.Logf("executions/reserves/charges/denied/held/spent=%s cumulative requests=%d bills=%d", totals, n, b)
		if totals != want || n != bills || b != bills {
			t.Fatal("accounting mismatch")
		}
		check(t, services.CheckLedger(ctx))
	}
	a := create()
	run(100, func(i int) {
		input := a
		input.Key = fmt.Sprint(i)
		e, err := s.Execute(ctx, input)
		if err != nil || (e.Status != "succeeded" && e.Status != "budget_exceeded") {
			t.Errorf("A: %v %s", err, e.Status)
		}
	})
	verify(a, "100/4/4/96/0/100", 4)
	south := create()
	spent, err := s.Execute(ctx, south)
	check(t, err)
	if spent.Status != "succeeded" {
		t.Fatalf("second tenant blocked: %s", spent.Status)
	}
	verify(south, "1/1/1/0/0/25", 5)
	b := create()
	run(50, func(i int) {
		e, err := s.Execute(ctx, b)
		if err != nil || (e.Status != "held" && e.Status != "succeeded") {
			t.Errorf("B: %v %s", err, e.Status)
		}
	})
	verify(b, "1/1/1/0/0/25", 6)
	b.ContactID = "changed"
	if _, err := s.Execute(ctx, b); !errors.Is(err, services.ErrConflict) {
		t.Fatalf("expected conflict: %v", err)
	}
	race := create()
	var limitErr, callErr error
	var e services.Execution
	run(2, func(i int) {
		if i == 0 {
			limitErr = s.SetLimit(ctx, race.TenantID, 24, "test")
		} else {
			e, callErr = s.Execute(ctx, race)
		}
	})
	check(t, callErr)
	if limitErr == nil && e.Status == "budget_exceeded" {
		verify(race, "1/0/0/1/0/0", 6)
	} else if errors.Is(limitErr, services.ErrLimit) && e.Status == "succeeded" {
		verify(race, "1/1/1/0/0/25", 7)
	} else {
		t.Fatalf("limit race %v %s", limitErr, e.Status)
	}
}

func TestPeriods(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	_, err := seeders.SeedDemo(ctx)
	check(t, err)
	s := services.From(ctx)
	now := time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC)
	s.Now = func() time.Time { return now }
	calls := 0
	s.Dispatch = func(id string) (simulator.Receipt, error) {
		calls++
		return simulator.Receipt{}, simulator.ErrLostResponse
	}
	a := services.Admission{Agent: services.Agent{TenantID: "north", AgentID: "north-worker", Granted: true}, ContactID: "demo"}
	for _, limit := range []int64{0, 24} {
		check(t, s.SetLimit(ctx, "north", limit, "test"))
		a.Key = fmt.Sprint(limit)
		e, err := s.Execute(ctx, a)
		check(t, err)
		if e.Status != "budget_exceeded" {
			t.Fatal(e)
		}
	}
	check(t, s.SetLimit(ctx, "north", 25, "test"))
	e, err := s.Execute(ctx, a)
	check(t, err)
	if e.Status != "budget_exceeded" || calls != 0 {
		t.Fatal("denial changed")
	}
	a.Key = "hold"
	hold, err := s.Execute(ctx, a)
	check(t, err)
	if hold.Status != "held" || calls != 1 {
		t.Fatal(hold)
	}
	if !errors.Is(s.SetLimit(ctx, "north", 24, "test"), services.ErrLimit) {
		t.Fatal("reduced below hold")
	}
	now = now.Add(time.Second)
	s.Dispatch = func(id string) (simulator.Receipt, error) { return simulator.Receipt{Status: "rejected"}, nil }
	a.Key = "new"
	e, err = s.Execute(ctx, a)
	check(t, err)
	if e.Status != "rejected" || e.Period != "2026-02" {
		t.Fatal(e)
	}
	for range 2 {
		_, err = services.Settle(ctx, hold.ID, simulator.Receipt{Status: "succeeded", ChargedCents: 25})
		check(t, err)
	}
	n, err := db.SelectOne[int64](ctx, `SELECT count(*) FROM balances WHERE tenant_id='north' AND cap=25 AND held=0 AND
 ((period='2026-01' AND spent=25) OR (period='2026-02' AND spent=0))`)
	check(t, err)
	if n != 2 {
		t.Fatal("wrong month")
	}
	check(t, services.CheckLedger(ctx))
	_, err = db.Exec(ctx, "UPDATE balances SET spent=1 WHERE period='2026-02'")
	check(t, err)
	if services.CheckLedger(ctx) == nil {
		t.Fatal("missed drift")
	}
}

func TestRollbackBeforeDispatch(t *testing.T) {
	ctx := tests.New(t).Context()
	_, err := seeders.SeedDemo(ctx)
	check(t, err)
	if db.From(ctx).Dialect() != db.Postgres {
		t.Skip("uses PostgreSQL check constraint")
	}
	_, err = db.Exec(ctx, "ALTER TABLE ledger ADD CONSTRAINT force_failure CHECK (event <> 'reserve')")
	check(t, err)
	s := services.From(ctx)
	s.Dispatch = func(string) (simulator.Receipt, error) {
		t.Fatal("dispatched before commit")
		return simulator.Receipt{}, nil
	}
	_, err = s.Execute(ctx, services.Admission{Agent: services.Agent{TenantID: "north", AgentID: "north-worker", Granted: true}, Key: "rollback", ContactID: "demo"})
	if err == nil {
		t.Fatal("expected ledger insert failure")
	}
	n, err := db.SelectOne[int64](ctx, "SELECT (SELECT count(*) FROM executions)+(SELECT count(*) FROM balances)+(SELECT count(*) FROM ledger)")
	check(t, err)
	if n != 0 {
		t.Fatal("partial admission")
	}
}
