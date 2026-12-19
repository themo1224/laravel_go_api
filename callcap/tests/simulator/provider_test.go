package simulator

import (
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
)

func openProvider(t *testing.T, path string) *Provider {
	t.Helper()
	p, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := p.Close(); err != nil {
			t.Error(err)
		}
	})
	return p
}

func TestOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mode  Mode
		want  Receipt
		bills int
	}{
		{"success", Success, Receipt{"succeeded", 25}, 1},
		{"rejection", Reject, Receipt{"rejected", 0}, 0},
		{"lost_after_billing", LoseResponse, Receipt{"succeeded", 25}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "provider.db")
			p := openProvider(t, path)
			if _, err := p.Lookup("ex"); !errors.Is(err, sql.ErrNoRows) {
				t.Fatalf("missing receipt: %v", err)
			}
			got, err := p.Execute("ex", tc.mode)
			if tc.mode == LoseResponse {
				if !errors.Is(err, ErrLostResponse) || got != (Receipt{}) {
					t.Fatalf("response: %+v %v", got, err)
				}
			} else if err != nil || got != tc.want {
				t.Fatalf("dispatch: %+v %v", got, err)
			}
			if err := p.Close(); err != nil {
				t.Fatal(err)
			}
			p = openProvider(t, path)
			got, err = p.Lookup("ex")
			if err != nil || got != tc.want {
				t.Fatalf("lookup: %+v %v", got, err)
			}
			got, err = p.Execute("ex", Success)
			if err != nil || got != tc.want {
				t.Fatalf("replay: %+v %v", got, err)
			}
			requests, bills, err := p.Counts()
			if requests != 2 || bills != tc.bills || err != nil {
				t.Fatalf("requests=%d bills=%d err=%v", requests, bills, err)
			}
		})
	}
}

func TestConcurrentReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "provider.db")
	providers := []*Provider{openProvider(t, path), openProvider(t, path)}
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range 100 {
		wg.Go(func() {
			<-start
			got, err := providers[i%2].Execute("ex", Success)
			if err != nil || got != (Receipt{"succeeded", 25}) {
				t.Errorf("dispatch: %+v %v", got, err)
			}
		})
	}
	close(start)
	wg.Wait()
	requests, bills, err := providers[0].Counts()
	if requests != 100 || bills != 1 || err != nil {
		t.Fatalf("requests=%d bills=%d err=%v", requests, bills, err)
	}
}
