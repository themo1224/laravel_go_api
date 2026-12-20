package seeders

import (
	"app/services"
	"context"
	"crypto/rand"
	"fmt"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"os"
)

func demo(ctx context.Context) error {
	if os.Getenv("CALLCAP_SEED_DEMO") != "1" {
		return fmt.Errorf("demo requires CALLCAP_SEED_DEMO=1")
	}
	if config.From(ctx).App.Env != "local" {
		return fmt.Errorf("demo requires APP_ENV=local")
	}
	keys, err := SeedDemo(ctx)
	if err != nil {
		return err
	}
	for name, key := range keys {
		fmt.Printf("%s: %s\n", name, key)
	}
	return nil
}

// SeedDemo returns disposable secrets once. Only their verifiers enter the database.
func SeedDemo(ctx context.Context) (map[string]string, error) {
	keys := map[string]string{}
	for _, name := range []string{"north", "south", "admin", "reader"} {
		keys[name] = rand.Text()
	}
	for _, id := range []string{"north", "south"} {
		if _, err := db.Exec(ctx, "INSERT INTO tenants(id,name,monthly) VALUES (?,?,100)", id, id); err != nil {
			return nil, err
		}
		if _, err := db.Exec(ctx, "INSERT INTO agents(id,tenant_id) VALUES (?,?)", id+"-worker", id); err != nil {
			return nil, err
		}
		if _, err := db.Exec(ctx, "INSERT INTO agent_credentials(agent_id,verifier) VALUES (?,?)", id+"-worker", services.Verifier(keys[id])); err != nil {
			return nil, err
		}
		if err := services.SetGrant(ctx, id+"-worker", true, ""); err != nil {
			return nil, err
		}
	}
	for _, role := range []string{"admin", "reader"} {
		if _, err := db.Exec(ctx, "INSERT INTO operators(id,role,verifier) VALUES (?,?,?)", role, role, services.Verifier(keys[role])); err != nil {
			return nil, err
		}
	}
	return keys, nil
}
