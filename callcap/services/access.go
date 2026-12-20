package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"go.laravel.com/db"
)

const Tool = "enrich_contact"

func Verifier(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type Agent struct {
	AgentID  string `json:"agent_id"`
	TenantID string `json:"tenant_id"`
	Granted  bool   `json:"granted"`
}

type Operator struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}

const agentsSQL = `SELECT a.id AS agent_id,a.tenant_id,
EXISTS(SELECT 1 FROM tool_grants g WHERE g.agent_id=a.id AND g.tool=?) AS granted
FROM agents a `

func Authenticate(ctx context.Context, token string) (Agent, error) {
	return db.SelectOne[Agent](ctx, agentsSQL+`JOIN agent_credentials c ON c.agent_id=a.id
WHERE c.verifier=? AND NOT c.revoked`, Tool, Verifier(token))
}

func OperatorByToken(ctx context.Context, token string) (Operator, error) {
	return db.SelectOne[Operator](ctx, "SELECT id, role FROM operators WHERE verifier=? AND NOT revoked", Verifier(token))
}

func OperatorByID(ctx context.Context, id string) (Operator, error) {
	return db.SelectOne[Operator](ctx, "SELECT id, role FROM operators WHERE id=? AND NOT revoked", id)
}

func OperatorRole(ctx context.Context, token string) (string, error) {
	op, err := OperatorByToken(ctx, token)
	return op.Role, err
}

func Agents(ctx context.Context) ([]Agent, error) {
	return db.Select[Agent](ctx, agentsSQL+"ORDER BY a.id", Tool)
}

func SetGrant(ctx context.Context, id string, enabled bool, actor string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[string](ctx, "SELECT id FROM agents WHERE id=?", id); err != nil {
			return err
		}
		granted, err := db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM tool_grants WHERE agent_id=? AND tool=?)", id, Tool)
		if err != nil {
			return err
		}
		if granted == enabled {
			return nil
		}
		if enabled {
			if _, err = db.Exec(ctx, "INSERT INTO tool_grants(agent_id,tool) VALUES (?,?) ON CONFLICT DO NOTHING", id, Tool); err != nil {
				return err
			}
		} else if _, err = db.Exec(ctx, "DELETE FROM tool_grants WHERE agent_id=? AND tool=?", id, Tool); err != nil {
			return err
		}
		return audit(ctx, actor, "grant", id, boolText(granted), boolText(enabled))
	})
}

func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

type Admission struct {
	Agent
	Key, ContactID string
}
