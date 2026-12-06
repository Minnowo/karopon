// Tests for POST /api/exercise/update: an exercise must be identified before it is checked or saved.

package v1

import (
	"net/http"
	"testing"

	"karopon/src/api"
	"karopon/src/database/mock_db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateUserExerciseWithoutIDIsNotFound(t *testing.T) {

	// BaseMockDB panics on any call, so reaching the database fails the test.
	rr := sendAsUser(t, newTestAPI(&mock_db.BaseMockDB{}).updateUserExercise, `{"name":"Squat"}`)

	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeExerciseNotFound, decodeProblem(t, rr).Code)
}
