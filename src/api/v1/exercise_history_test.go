// Tests for GET /api/exercises/{id}/history: the id must be a positive number, and the logs are
// loaded for the signed-in user.

package v1

import (
	"context"
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/actions/workout"
	"karopon/src/api/auth"
	"karopon/src/database"
	"karopon/src/database/mock_db"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// historyMockDB records the user and exercise asked for and answers with one log.
type historyMockDB struct {
	mock_db.BaseMockDB

	userID     int
	exerciseID int
	n          int
}

func (m *historyMockDB) LoadUserExerciseHistory(
	_ context.Context,
	userID int,
	exerciseID int,
	n int,
	out *[]database.WorkoutLogWithSteps,
) error {

	m.userID = userID
	m.exerciseID = exerciseID
	m.n = n
	*out = []database.WorkoutLogWithSteps{{WorkoutLog: database.TblUserWorkoutLog{ID: 7, Name: "Legs"}}}

	return nil
}

func TestGetExerciseHistory(t *testing.T) {

	db := &historyMockDB{}
	rr := getExerciseHistoryAs(t, newTestAPI(db), "12", "")

	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Equal(t, 1, db.userID)
	assert.Equal(t, 12, db.exerciseID)
	assert.Equal(t, -1, db.n, "no n loads every log")

	var out []database.WorkoutLogWithSteps
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &out))
	require.Len(t, out, 1)
	assert.Equal(t, 7, out[0].WorkoutLog.ID)
}

func TestGetExerciseHistoryRejectsBadIDs(t *testing.T) {

	for _, id := range []string{"", "abc", "0", "-3", "1.5"} {
		// BaseMockDB panics on any call, so reaching the database fails the test.
		rr := getExerciseHistoryAs(t, newTestAPI(&mock_db.BaseMockDB{}), id, "")

		require.Equal(t, http.StatusBadRequest, rr.Code, "id=%q", id)
		assert.Equal(t, api.CodeExerciseNotFound, decodeProblem(t, rr).Code, "id=%q", id)
	}
}

func TestGetExerciseHistoryLimit(t *testing.T) {

	db := &historyMockDB{}
	rr := getExerciseHistoryAs(t, newTestAPI(db), "12", "1")

	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Equal(t, 1, db.n)

	for _, n := range []string{"0", "-1", "abc"} {
		rr := getExerciseHistoryAs(t, newTestAPI(&mock_db.BaseMockDB{}), "12", n)

		require.Equal(t, http.StatusBadRequest, rr.Code, "n=%q", n)
		assert.Equal(t, api.CodeExerciseHistoryRequestUnreadable, decodeProblem(t, rr).Code, "n=%q", n)
	}
}

// getExerciseHistoryAs calls the handler as user 1 with the route's id set to id, and ?n=n when
// n is not empty.
func getExerciseHistoryAs(t *testing.T, a *APIV1, id string, n string) *httptest.ResponseRecorder {

	t.Helper()

	target := "/"
	if n != "" {
		target = "/?n=" + n
	}

	req := httptest.NewRequest(http.MethodGet, target, nil)
	req = auth.PutUser(req, &database.TblUser{ID: 1, Name: "alice"})
	req = mux.SetURLVars(req, map[string]string{"id": id})
	rr := httptest.NewRecorder()

	a.serve(workout.GetExerciseHistory).ServeHTTP(rr, req)

	return rr
}
