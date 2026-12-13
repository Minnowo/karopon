// Errors an action answers with: a problem detail (problem.go in package api), which the HTTP API
// sends as is and the MCP server turns into a tool error with the same words.

package action

import (
	"karopon/src/api"
	"net/http"
	"strings"
)

// Error is an action's answer when it did not succeed: what the user, or the AI acting for them,
// should be told.
type Error struct {
	Problem api.Problem
}

// Failed is a problem that is not about one field, such as something not found.
func Failed(status int, code api.ErrorCode, detail string) *Error {
	return &Error{Problem: api.Problem{Title: http.StatusText(status), Status: status, Code: code, Detail: detail}}
}

// Invalid is a validation problem listing every field that needs changing.
func Invalid(fields ...api.FieldProblem) *Error {
	return &Error{Problem: api.ValidationProblem(fields)}
}

// Unreadable is input that could not be decoded.
func Unreadable() *Error {
	return Failed(
		http.StatusBadRequest,
		api.CodeUnreadable,
		"The request could not be read. Reload the page and try again.",
	)
}

// Internal is a failure that is not the caller's to fix, such as the database being down.
func Internal(code api.ErrorCode, detail string) *Error {
	return Failed(http.StatusInternalServerError, code, detail)
}

// Error gives the problem's words, with each field's own, such as "Check the highlighted fields and
// try again. name: Enter a name for the exercise.".
func (e *Error) Error() string {

	text := e.Problem.Detail
	if text == "" {
		text = e.Problem.Title
	}

	var b strings.Builder
	b.WriteString(text)

	for _, f := range e.Problem.Errors {
		b.WriteString(" ")
		b.WriteString(strings.TrimPrefix(f.Pointer, "#/"))
		b.WriteString(": ")
		b.WriteString(f.Detail)
	}

	return b.String()
}

// Exists is a create or update that would duplicate something the user has, named by field.
func Exists(field api.FieldProblem) *Error {
	return &Error{Problem: api.AlreadyExistsProblem(field)}
}
