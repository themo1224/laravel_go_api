// Package simulator models enrich_contact for integration tests only.
package simulator

import (
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

const PriceCents = 25

type Mode int

const (
	Success Mode = iota
	Reject
	LoseResponse
)

var ErrLostResponse = errors.New("provider response lost")

type Receipt struct {
	Status       string
	ChargedCents int
}

type Provider struct{ db *sql.DB }

// Open uses a separate file so application rollbacks cannot undo billing.
func Open(path string) (*Provider, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout=5000;
 CREATE TABLE IF NOT EXISTS receipts (
 execution_id TEXT PRIMARY KEY NOT NULL,
 status TEXT NOT NULL,
 cents INTEGER NOT NULL,
 requests INTEGER NOT NULL
 )`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Provider{db}, nil
}

func (p *Provider) Close() error { return p.db.Close() }

// Execute applies the mode only on first dispatch. Each paid row is one bill.
func (p *Provider) Execute(id string, mode Mode) (Receipt, error) {
	if id == "" {
		return Receipt{}, errors.New("missing execution ID")
	}
	r := Receipt{"succeeded", PriceCents}
	switch mode {
	case Reject:
		r = Receipt{"rejected", 0}
	case Success, LoseResponse:
	default:
		return Receipt{}, errors.New("unknown simulator mode")
	}
	var requests int
	err := p.db.QueryRow(`INSERT INTO receipts VALUES (?,?,?,1)
 ON CONFLICT(execution_id) DO UPDATE SET requests=requests+1
 RETURNING status,cents,requests`, id, r.Status, r.ChargedCents).Scan(&r.Status, &r.ChargedCents, &requests)
	if err != nil {
		return Receipt{}, err
	}
	if requests == 1 && mode == LoseResponse {
		return Receipt{}, ErrLostResponse
	}
	return r, nil
}

// Lookup returns sql.ErrNoRows for an unknown outcome, never a rejection.
func (p *Provider) Lookup(id string) (Receipt, error) {
	var r Receipt
	err := p.db.QueryRow("SELECT status,cents FROM receipts WHERE execution_id=?", id).Scan(&r.Status, &r.ChargedCents)
	return r, err
}

func (p *Provider) Counts() (requests, bills int, err error) {
	err = p.db.QueryRow("SELECT coalesce(sum(requests),0),count(*) FILTER (WHERE cents>0) FROM receipts").Scan(&requests, &bills)
	return
}
