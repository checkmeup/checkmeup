package handler

import (
	"errors"
	"net/http"

	"github.com/checkmeup/checkmeup/internal/respond"
)

// requestError is a refusal of what a request asked for: its input, or the
// plan's limits. It carries the status, code and message the REST API
// answers with (ADR api), so the code that checks a request can be shared by
// a REST handler, which writes it as a response, and an MCP tool, which
// returns its message as a tool error (PRD mcp-server).
type requestError struct {
	status  int
	code    string
	message string
}

func (e *requestError) Error() string { return e.message }

// badRequest is the 400 every validation failure answers with.
func badRequest(message string) *requestError {
	return &requestError{status: http.StatusBadRequest, code: "bad_request", message: message}
}

// respondRequestError writes err as the REST response: a requestError as
// itself, anything else as a 500.
func respondRequestError(w http.ResponseWriter, err error) {
	var re *requestError
	if errors.As(err, &re) {
		respond.Error(w, re.status, re.message, re.code)
		return
	}
	respond.InternalError(w)
}
