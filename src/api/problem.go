// Error responses as RFC 9457 problem details (https://www.rfc-editor.org/rfc/rfc9457).
// The problem types Karopon defines are documented in docs/api-errors.md.

package api

import (
	"encoding/json"
	"net/http"
)

// ProblemContentType is the media type of every error response body.
const ProblemContentType = "application/problem+json"

// ProblemTypeValidation identifies a request whose fields need fixing. Its
// problems carry an Errors list, one entry per field.
const ProblemTypeValidation = "https://github.com/Minnowo/karopon/blob/main/docs/api-errors.md#validation-error"

// ProblemTypeAlreadyExists identifies a create or update that would duplicate
// something the user already has. Like validation problems it carries an
// Errors list naming the field to change.
const ProblemTypeAlreadyExists = "https://github.com/Minnowo/karopon/blob/main/docs/api-errors.md#already-exists"

const validationTitle = "Some values need to be changed."
const validationDetail = "Check the highlighted fields and try again."

// Problem is a problem details object. An empty Type means "about:blank": the
// problem means no more than its HTTP status, and Title is the status phrase.
// Detail is written for the user and says what to do; it never carries
// internal errors. Code identifies the situation for clients that show their
// own text (error_codes.go), with Params holding the values that text needs.
type Problem struct {
	Type   string         `json:"type,omitempty"`
	Title  string         `json:"title"`
	Status int            `json:"status"`
	Detail string         `json:"detail,omitempty"`
	Code   ErrorCode      `json:"code"`
	Params Params         `json:"params,omitempty"`
	Errors []FieldProblem `json:"errors,omitempty"`
}

// FieldProblem is one entry of Problem.Errors. Pointer is a JSON Pointer in
// URI fragment form into the request body, such as "#/portion"; Detail is
// the message shown next to that field. Code and Params are as in Problem.
type FieldProblem struct {
	Detail  string    `json:"detail"`
	Pointer string    `json:"pointer"`
	Code    ErrorCode `json:"code"`
	Params  Params    `json:"params,omitempty"`
}

// WriteProblem writes p as the response, with p.Status as the HTTP status.
// A status outside 100-999, which net/http would panic on, is sent as 500.
func WriteProblem(w http.ResponseWriter, p Problem) {

	if p.Status < 100 || p.Status > 999 {
		logger.Warn().Int("status", p.Status).Msg("problem with an unusable status, sending 500")
		p.Status = http.StatusInternalServerError
	}

	logger.Debug().
		Int("status", p.Status).
		Str("type", p.Type).
		Str("code", string(p.Code)).
		Str("detail", p.Detail).
		Msg("problem response")

	w.Header().Set("Content-Type", ProblemContentType)
	w.WriteHeader(p.Status)

	err := json.NewEncoder(w).Encode(p)

	if err != nil {
		logger.Debug().Err(err).Msg("error while writing problem response")
	}
}

// WriteStatusProblem writes an about:blank problem for status with a code and
// a user-facing detail message.
func WriteStatusProblem(w http.ResponseWriter, status int, code ErrorCode, detail string) {
	WriteStatusProblemParams(w, status, code, nil, detail)
}

// WriteStatusProblemParams is WriteStatusProblem for a code whose message
// needs values, such as a length limit.
func WriteStatusProblemParams(w http.ResponseWriter, status int, code ErrorCode, params Params, detail string) {
	WriteProblem(w, Problem{
		Title:  http.StatusText(status),
		Status: status,
		Code:   code,
		Params: params,
		Detail: detail,
	})
}

// WriteValidationProblem writes a 422 validation problem listing errs.
// Callers collect every field error before calling it, so the user can fix
// them all at once.
func WriteValidationProblem(w http.ResponseWriter, errs []FieldProblem) {
	WriteProblem(w, ValidationProblem(errs))
}

// ValidationProblem is the 422 validation problem WriteValidationProblem writes.
func ValidationProblem(errs []FieldProblem) Problem {
	return Problem{
		Type:   ProblemTypeValidation,
		Title:  validationTitle,
		Status: http.StatusUnprocessableEntity,
		Detail: validationDetail,
		Code:   CodeValidation,
		Errors: errs,
	}
}

// WriteAlreadyExistsProblem writes a 409 already-exists problem with err as
// its only field error. The problem repeats the field's detail, code and
// params, so a client showing only the summary still says what exists.
func WriteAlreadyExistsProblem(w http.ResponseWriter, err FieldProblem) {
	WriteProblem(w, AlreadyExistsProblem(err))
}

// AlreadyExistsProblem is the 409 problem WriteAlreadyExistsProblem writes.
func AlreadyExistsProblem(err FieldProblem) Problem {
	return Problem{
		Type:   ProblemTypeAlreadyExists,
		Title:  "This already exists.",
		Status: http.StatusConflict,
		Detail: err.Detail,
		Code:   err.Code,
		Params: err.Params,
		Errors: []FieldProblem{err},
	}
}

// WriteNoUserProblem answers a request that reached a handler without a
// logged-in user.
func WriteNoUserProblem(w http.ResponseWriter) {
	WriteStatusProblem(w, http.StatusUnauthorized, CodeNotLoggedIn, "Log in again to continue.")
}

// WriteUnreadableProblem answers a request whose body could not be decoded.
// That is a client bug or a stale page, not something the user typed.
func WriteUnreadableProblem(w http.ResponseWriter) {
	WriteStatusProblem(
		w,
		http.StatusBadRequest,
		CodeUnreadable,
		"The request could not be read. Reload the page and try again.",
	)
}
