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

const agentsSQL = `SELECT a.id AS agent_id,a.tenant_id,
EXISTS(SELECT 1 FROM tool_grants g WHERE g.agent_id=a.id AND g.tool=?) AS granted
FROM agents a `

func Authenticate(ctx context.Context, token string) (Agent, error) {
	return db.SelectOne[Agent](ctx, agentsSQL+`JOIN agent_credentials c ON c.agent_id=a.id
WHERE c.verifier=? AND NOT c.revoked`, Tool, Verifier(token))
}

func OperatorRole(ctx context.Context, token string) (string, error) {
	return db.SelectOne[string](ctx, "SELECT role FROM operators WHERE verifier=? AND NOT revoked", Verifier(token))
}

func Agents(ctx context.Context) ([]Agent, error) {
	return db.Select[Agent](ctx, agentsSQL+"ORDER BY a.id", Tool)
}

func SetGrant(ctx context.Context, id string, enabled bool) error {
	if _, err := db.SelectOne[string](ctx, "SELECT id FROM agents WHERE id=?", id); err != nil {
		return err
	}
	if enabled {
		_, err := db.Exec(ctx, "INSERT INTO tool_grants(agent_id,tool) VALUES (?,?) ON CONFLICT DO NOTHING", id, Tool)
		return err
	}
	_, err := db.Exec(ctx, "DELETE FROM tool_grants WHERE agent_id=? AND tool=?", id, Tool)
	return err
}

type Admission struct {
	Agent
	Key, ContactID string
}
