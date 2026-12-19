package migrations

import (
	"context"
	"go.laravel.com/db"
)

func createAccessTables(ctx context.Context) error {
	for _, q := range []string{
		"CREATE TABLE tenants (id TEXT PRIMARY KEY NOT NULL, name TEXT NOT NULL)",
		"CREATE TABLE agents (id TEXT PRIMARY KEY NOT NULL, tenant_id TEXT NOT NULL REFERENCES tenants(id))",
		"CREATE TABLE agent_credentials (verifier TEXT PRIMARY KEY NOT NULL, agent_id TEXT NOT NULL REFERENCES agents(id), revoked BOOLEAN NOT NULL DEFAULT FALSE)",
		"CREATE TABLE tool_grants (agent_id TEXT NOT NULL REFERENCES agents(id), tool TEXT NOT NULL, PRIMARY KEY(agent_id, tool))",
		`CREATE TABLE operators (id TEXT PRIMARY KEY NOT NULL, verifier TEXT NOT NULL UNIQUE,
role TEXT NOT NULL CHECK(role IN ('admin','reader')), revoked BOOLEAN NOT NULL DEFAULT FALSE)`,
	} {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
