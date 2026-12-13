// Tests for POST /api/workoutlog/update: a workout log must be identified before it is checked or saved.

package v1

import (
	"karopon/src/api/actions/workout"
	"net/http"
	"testing"

	"karopon/src/api"
	"karopon/src/database/mock_db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateUserWorkoutLogWithoutIDIsNotFound(t *testing.T) {

	// BaseMockDB panics on any call, so reaching the database fails the test.
	rr := sendAsUser(
		t,
		newTestAPI(&mock_db.BaseMockDB{}).serve(workout.UpdateWorkoutRun).ServeHTTP,
		`{"workoutlog":{"id":0}}`,
	)

	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeWorkoutLogNotFound, decodeProblem(t, rr).Code)
}
