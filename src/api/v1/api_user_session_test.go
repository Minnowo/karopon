// Tests for the session handlers: a session is named by its token hash, and a
// session can only be renamed to a name with text in it.

package v1

import (
	"karopon/src/api"
	"karopon/src/api/userreg"
	"karopon/src/database/mock_db"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// zeroTokenID is a well-formed token id, so a test can get past the id check.
func zeroTokenID() string {
	var h userreg.AccessTokenHash
	return h.String()
}

func TestSessionIDMustBeAValidToken(t *testing.T) {

	a := newTestAPI(&mock_db.BaseMockDB{})
	body := `{"token_id":"not-a-token"}`

	for _, handler := range []http.HandlerFunc{a.deleteUserSession, a.updateUserSession} {
		rr := sendAsUser(t, handler, body)
		require.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Equal(t, api.CodeSessionNotFound, decodeProblem(t, rr).Code)
	}
}

func TestSessionRenameNeedsAName(t *testing.T) {

	handler := newTestAPI(&mock_db.BaseMockDB{}).updateUserSession
	body := `{"token_id":"` + zeroTokenID() + `","user_agent":"   "}`

	rr := sendAsUser(t, handler, body)
	require.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Equal(t, api.CodeValidation, decodeProblem(t, rr).Code)
	assert.Equal(t, []api.ErrorCode{api.CodeSessionNameRequired}, problemCodes(t, rr))
}
