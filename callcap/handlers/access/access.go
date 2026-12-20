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
	if key == "" || len(key) > 255 || !decode(r, &body) || body.Tool != services.Tool || strings.TrimSpace(body.Input.ContactID) == "" {
		return failure(422, "invalid_request")
	}
	if !agent.Granted {
		return failure(403, "missing_grant")
	}
	e, err := services.From(r).Execute(r, services.Admission{Agent: agent, Key: key, ContactID: strings.TrimSpace(body.Input.ContactID)})
	if errors.Is(err, services.ErrConflict) {
		return failure(409, "key_conflict")
	}
	if err != nil {
		return failure(503, "admission_unavailable")
	}
	return outcome(e)
}

func outcome(e services.Execution) *web.Response {
	data := map[string]any{"id": e.ID, "status": e.Status}
	switch e.Status {
	case "succeeded":
		data["charged_cents"] = e.Price
		data["result"] = map[string]string{"segment": "demo"}
		return web.JSON(data)
	case "held":
		return web.JSON(data).WithStatus(202)
	default:
		data["reason"] = e.Status
		data["request_id"] = rand.Text()
		if e.Status == "budget_exceeded" {
			return web.JSON(data).WithStatus(409)
		}
		return web.JSON(data).WithStatus(502)
	}
}

func Show(r *web.Request) *web.Response {
	agent, err := services.Authenticate(r, r.BearerToken())
	if err != nil {
		return databaseFailure(err, 401, "invalid_credential")
	}
	if !agent.Granted {
		return failure(403, "missing_grant")
	}
	e, err := services.Read(r, agent, r.PathValue("id"))
	if err != nil {
		return databaseFailure(err, 404, "unknown_execution")
	}
	return outcome(e)
}

func Limit(r *web.Request) *web.Response {
	if denied := operator(r, true); denied != nil {
		return denied
	}
	var input struct {
		Limit *int64 `json:"limit_cents"`
	}
	if !decode(r, &input) || input.Limit == nil || *input.Limit < 0 {
		return failure(422, "invalid_limit")
	}
	op, err := services.OperatorByToken(r, r.BearerToken())
	if err != nil {
		return databaseFailure(err, 401, "invalid_credential")
	}
	err = services.From(r).SetLimit(r, r.PathValue("tenant"), *input.Limit, op.ID)
	if errors.Is(err, services.ErrLimit) {
		return failure(409, "limit_below_usage")
	}
	if err != nil {
		return databaseFailure(err, 404, "unknown_tenant")
	}
	return web.JSON(input)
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
	op, err := services.OperatorByToken(r, r.BearerToken())
	if err != nil {
		return databaseFailure(err, 401, "invalid_credential")
	}
	if err := services.SetGrant(r, input.AgentID, *input.Granted, op.ID); err != nil {
		return databaseFailure(err, 404, "unknown_agent")
	}
	return web.JSON(input)
}
