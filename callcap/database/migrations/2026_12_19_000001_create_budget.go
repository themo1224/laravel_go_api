package migrations

import (
	"context"
	"go.laravel.com/db"
)

func createBudget(ctx context.Context) error {
	statements := []string{
		"ALTER TABLE tenants ADD COLUMN monthly BIGINT CHECK(monthly>=0)",
		"CREATE UNIQUE INDEX agent_owner ON agents(tenant_id,id)",
		`CREATE TABLE balances (
 tenant_id TEXT NOT NULL REFERENCES tenants(id), period TEXT NOT NULL,
 cap BIGINT NOT NULL CHECK(cap>=0), held BIGINT NOT NULL DEFAULT 0 CHECK(held>=0),
 spent BIGINT NOT NULL DEFAULT 0 CHECK(spent>=0),
 PRIMARY KEY(tenant_id,period), CHECK(held<=cap-spent))`,
		`CREATE TABLE executions (
 id TEXT PRIMARY KEY NOT NULL, tenant_id TEXT NOT NULL, agent_id TEXT NOT NULL,
 period TEXT NOT NULL, request_key TEXT NOT NULL, fingerprint TEXT NOT NULL,
 price BIGINT NOT NULL CHECK(price>0), status TEXT NOT NULL CHECK(status IN ('held','budget_exceeded','succeeded','rejected')),
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
 FOREIGN KEY(tenant_id,agent_id) REFERENCES agents(tenant_id,id),
 FOREIGN KEY(tenant_id,period) REFERENCES balances(tenant_id,period),
 UNIQUE(tenant_id,agent_id,request_key))`,
		`CREATE TABLE ledger (
 execution_id TEXT NOT NULL REFERENCES executions(id), event TEXT NOT NULL,
 held_delta BIGINT NOT NULL, spent_delta BIGINT NOT NULL,
 created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
 PRIMARY KEY(execution_id,event),
 CHECK((event='reserve' AND held_delta>0 AND spent_delta=0)
 OR (event='charge' AND held_delta<0 AND spent_delta=-held_delta)
 OR (event='release' AND held_delta<0 AND spent_delta=0)
 OR (event='budget_exceeded' AND held_delta=0 AND spent_delta=0)))`,
		"CREATE UNIQUE INDEX terminal_event ON ledger(execution_id) WHERE event<>'reserve'",
	}
	if db.From(ctx).Dialect() == db.Postgres {
		statements = append(statements,
			`CREATE FUNCTION refuse_ledger_edit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'immutable ledger'; END $$`,
			"CREATE TRIGGER immutable BEFORE UPDATE OR DELETE ON ledger FOR EACH ROW EXECUTE FUNCTION refuse_ledger_edit()")
	} else {
		for _, op := range []string{"UPDATE", "DELETE"} {
			statements = append(statements, "CREATE TRIGGER refuse_"+op+" BEFORE "+op+" ON ledger BEGIN SELECT RAISE(ABORT,'immutable ledger'); END")
		}
	}
	for _, q := range statements {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
