package access

import (
	"app/services"
	"crypto/rand"
	"encoding/json"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"io"
	"strings"
)

func failure(status int, reason string) *web.Response {
	return web.JSON(map[string]string{"reason": reason, "request_id": rand.Text()}).WithStatus(status)
}

func databaseFailure(err error, status int, reason string) *web.Response {
	var missing *db.NotFoundError
	if errors.As(err, &missing) {
		return failure(status, reason)
	}
	return failure(503, "access_unavailable")
}

// Closed request schemas prevent clients from supplying ownership or pricing.
func decode(r *web.Request, dst any) bool {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(dst) == nil && d.Decode(new(any)) == io.EOF
}

type execution struct {
	Tool  string `json:"tool"`
	Input struct {
		ContactID string `json:"contact_id"`
	} `json:"input"`
}

func Store(r *web.Request) *web.Response {
	agent, err := services.Authenticate(r, r.BearerToken())
	if err != nil {
		return databaseFailure(err, 401, "invalid_credential")
	}
	var body execution
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" || !decode(r, &body) || body.Tool != services.Tool || strings.TrimSpace(body.Input.ContactID) == "" {
		return failure(422, "invalid_request")
	}
	if !agent.Granted {
		return failure(403, "missing_grant")
	}
	admit := services.From(r).Admit
	if admit == nil || admit(r, services.Admission{Agent: agent, Key: key, ContactID: strings.TrimSpace(body.Input.ContactID)}) != nil {
		return failure(503, "admission_unavailable")
	}
	return web.JSON(map[string]string{"status": "accepted"}).WithStatus(202)
}

func operator(r *web.Request, write bool) *web.Response {
	role, err := services.OperatorRole(r, r.BearerToken())
	if err != nil {
		return databaseFailure(err, 401, "invalid_credential")
	}
	if role != "admin" && (write || role != "reader") {
		return failure(403, "forbidden")
	}
	return nil
}

func Index(r *web.Request) *web.Response {
	if denied := operator(r, false); denied != nil {
		return denied
	}
	agents, err := services.Agents(r)
	if err != nil {
		return failure(503, "access_unavailable")
	}
	return web.JSON(agents)
}

func Update(r *web.Request) *web.Response {
	if denied := operator(r, true); denied != nil {
		return denied
	}
	var input struct {
		AgentID string `json:"agent_id"`
		Tool    string `json:"tool"`
		Granted *bool  `json:"granted"`
	}
	if !decode(r, &input) || input.AgentID == "" || input.Tool != services.Tool || input.Granted == nil {
		return failure(422, "invalid_request")
	}
	if err := services.SetGrant(r, input.AgentID, *input.Granted); err != nil {
		return databaseFailure(err, 404, "unknown_agent")
	}
	return web.JSON(input)
}
