package feature_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/database/seeders"
	"app/services"
	"app/simulator"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

func TestDemoSeedRequiresFlag(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	t.Setenv("CALLCAP_SEED_DEMO", "")
	c.Command("db:seed demo").AssertFailed().AssertErrorOutputContains("CALLCAP_SEED_DEMO=1")
	n, err := db.SelectOne[int64](c.Context(), "SELECT count(*) FROM tenants")
	check(t, err)
	if n != 0 {
		t.Fatal("seed wrote tenants without the flag")
	}
}

func TestLogsOmitSecrets(t *testing.T) {
	r, w, err := os.Pipe()
	check(t, err)
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()

	c := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":     "local",
		"LOG_CHANNEL": "stderr",
		"LOG_LEVEL":   "debug",
	}))
	ctx := c.Context()
	keys, err := seeders.SeedDemo(ctx)
	check(t, err)
	p, err := simulator.Open(filepath.Join(t.TempDir(), "provider.db"))
	check(t, err)
	defer p.Close()
	services.From(ctx).Dispatch = func(id string) (simulator.Receipt, error) {
		return p.Execute(id, simulator.Success)
	}

	const contact = "secret_contact_zz9"
	c.WithToken(keys["north"]).WithHeader("Idempotency-Key", "log-check").
		PostJSON("/api/v1/executions", map[string]any{
			"tool":  "enrich_contact",
			"input": map[string]string{"contact_id": contact},
		}).AssertOK()

	check(t, w.Close())
	os.Stderr = old
	logged, err := io.ReadAll(r)
	check(t, err)
	text := string(logged)
	if strings.Contains(text, keys["north"]) || strings.Contains(text, contact) {
		t.Fatal("logs contained a bearer token or raw input")
	}
	n, err := db.SelectOne[int64](ctx, `SELECT count(*) FROM executions
 WHERE request_key LIKE ? OR fingerprint LIKE ?`, "%"+contact+"%", "%"+contact+"%")
	check(t, err)
	if n != 0 {
		t.Fatal("ledger stored raw input")
	}
}
