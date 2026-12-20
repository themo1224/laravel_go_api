package feature_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"app/bootstrap"
	"app/services"
	"app/simulator"
	laravel "go.laravel.com"
	"go.laravel.com/db"
)

const benchConcurrency = 32
const benchDuration = 12 * time.Second

func TestTenantBenchmark(t *testing.T) {
	url := os.Getenv("CALLCAP_BENCH_DB")
	if url == "" {
		t.Skip("requires a migrated disposable PostgreSQL database")
	}
	t.Setenv("DATABASE_URL", url)
	t.Chdir("../..")
	app, err := laravel.New(bootstrap.Options())
	check(t, err)
	defer app.Close()
	ctx := app.Context(t.Context())
	if db.From(ctx).Dialect() != db.Postgres || db.From(ctx).InTransaction() {
		t.Fatal("requires independent PostgreSQL transactions")
	}

	busy := runBench(t, ctx, 1)
	many := runBench(t, ctx, benchConcurrency)
	out := map[string]any{
		"go":           runtime.Version(),
		"laravel":      laravel.Version,
		"gomaxprocs":   runtime.GOMAXPROCS(0),
		"concurrency":  benchConcurrency,
		"duration":     benchDuration.String(),
		"price_cents":  simulator.PriceCents,
		"busy_tenant":  busy,
		"many_tenants": many,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	check(t, enc.Encode(out))
	check(t, services.CheckLedger(ctx))
}

type benchResult struct {
	Tenants         int     `json:"tenants"`
	Requests        int64   `json:"requests"`
	Succeeded       int64   `json:"succeeded"`
	ExpectedDenials int64   `json:"expected_denials"`
	Errors          int64   `json:"errors"`
	Throughput      float64 `json:"throughput_rps"`
	AdmissionP50Ms  float64 `json:"admission_p50_ms"`
	AdmissionP95Ms  float64 `json:"admission_p95_ms"`
	AdmissionP99Ms  float64 `json:"admission_p99_ms"`
	ProviderP50Ms   float64 `json:"provider_p50_ms"`
	ProviderP95Ms   float64 `json:"provider_p95_ms"`
	ProviderP99Ms   float64 `json:"provider_p99_ms"`
	LockWaitSamples int64   `json:"lock_wait_samples"`
	LockWaitMax     int64   `json:"lock_wait_max"`
	LockWaitMean    float64 `json:"lock_wait_mean"`
}

func runBench(t *testing.T, ctx context.Context, tenants int) benchResult {
	t.Helper()
	s := services.From(ctx)
	p, err := simulator.Open(filepath.Join(t.TempDir(), "provider.db"))
	check(t, err)
	defer p.Close()

	var providerMu sync.Mutex
	var providerLat []time.Duration
	s.Dispatch = func(id string) (simulator.Receipt, error) {
		start := time.Now()
		receipt, err := p.Execute(id, simulator.Success)
		providerMu.Lock()
		providerLat = append(providerLat, time.Since(start))
		providerMu.Unlock()
		return receipt, err
	}

	workers := make([]services.Admission, benchConcurrency)
	for i := range workers {
		tenant := fmt.Sprintf("bench-%d-%s", tenants, rand.Text())
		if tenants == 1 && i > 0 {
			tenant = workers[0].TenantID
			workers[i] = services.Admission{Agent: services.Agent{TenantID: tenant, AgentID: workers[0].AgentID, Granted: true}, ContactID: "demo"}
			continue
		}
		agent := tenant
		_, err := db.Exec(ctx, "INSERT INTO tenants(id,name,monthly) VALUES(?,?,100000000)", tenant, tenant)
		check(t, err)
		_, err = db.Exec(ctx, "INSERT INTO agents(id,tenant_id) VALUES(?,?)", agent, tenant)
		check(t, err)
		workers[i] = services.Admission{Agent: services.Agent{TenantID: tenant, AgentID: agent, Granted: true}, ContactID: "demo"}
	}

	var requests, succeeded, denied, errs atomic.Int64
	var latMu sync.Mutex
	var lat []time.Duration
	var lockSamples, lockMax, lockSum atomic.Int64
	stop := make(chan struct{})
	var sampler sync.WaitGroup
	sampler.Add(1)
	go func() {
		defer sampler.Done()
		tick := time.NewTicker(50 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				n, err := db.SelectOne[int64](ctx, `SELECT count(*) FROM pg_stat_activity
 WHERE datname = current_database() AND wait_event_type = 'Lock'`)
				if err != nil {
					continue
				}
				lockSamples.Add(1)
				lockSum.Add(n)
				for {
					cur := lockMax.Load()
					if n <= cur || lockMax.CompareAndSwap(cur, n) {
						break
					}
				}
			}
		}
	}()

	var wg sync.WaitGroup
	start := make(chan struct{})
	deadline := time.Now().Add(benchDuration)
	for i := range workers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			n := 0
			for time.Now().Before(deadline) {
				input := workers[i]
				input.Key = fmt.Sprintf("%d-%d", i, n)
				n++
				began := time.Now()
				e, err := s.Execute(ctx, input)
				elapsed := time.Since(began)
				requests.Add(1)
				latMu.Lock()
				lat = append(lat, elapsed)
				latMu.Unlock()
				switch {
				case err != nil:
					errs.Add(1)
				case e.Status == "succeeded":
					succeeded.Add(1)
				case e.Status == "budget_exceeded":
					denied.Add(1)
				default:
					errs.Add(1)
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(stop)
	sampler.Wait()

	elapsed := benchDuration.Seconds()
	samples := lockSamples.Load()
	mean := 0.0
	if samples > 0 {
		mean = float64(lockSum.Load()) / float64(samples)
	}
	return benchResult{
		Tenants:         tenants,
		Requests:        requests.Load(),
		Succeeded:       succeeded.Load(),
		ExpectedDenials: denied.Load(),
		Errors:          errs.Load(),
		Throughput:      float64(requests.Load()) / elapsed,
		AdmissionP50Ms:  percentileMs(lat, 0.50),
		AdmissionP95Ms:  percentileMs(lat, 0.95),
		AdmissionP99Ms:  percentileMs(lat, 0.99),
		ProviderP50Ms:   percentileMs(providerLat, 0.50),
		ProviderP95Ms:   percentileMs(providerLat, 0.95),
		ProviderP99Ms:   percentileMs(providerLat, 0.99),
		LockWaitSamples: samples,
		LockWaitMax:     lockMax.Load(),
		LockWaitMean:    mean,
	}
}

func percentileMs(values []time.Duration, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	cp := append([]time.Duration(nil), values...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	idx := int(float64(len(cp)-1) * p)
	return float64(cp[idx]) / float64(time.Millisecond)
}
