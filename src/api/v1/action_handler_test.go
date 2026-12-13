// Tests for serving actions as routes: input, output and errors as the UI expects them.

package v1

import (
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/api/actions/workout"
	"karopon/src/api/auth"
	"karopon/src/database"
	"karopon/src/database/mock_db"
	"karopon/src/database/sqlite"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateExerciseWithoutIDIsNotFound(t *testing.T) {

	// BaseMockDB panics on any call, so reaching the database fails the test.
	a := newTestAPI(&mock_db.BaseMockDB{})
	rr := sendAsUser(t, a.serve(workout.UpdateExercise).ServeHTTP, `{"name":"Squat"}`)

	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeExerciseNotFound, decodeProblem(t, rr).Code)
}

func TestActionValidationIsAProblem(t *testing.T) {

	a := newTestAPI(&mock_db.BaseMockDB{})
	rr := sendAsUser(t, a.serve(workout.CreateExercise).ServeHTTP, `{"name":"  "}`)

	require.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Equal(t, []string{"#/name"}, problemPointers(t, rr))
	assert.Equal(t, []api.ErrorCode{api.CodeExerciseNameRequired}, problemCodes(t, rr))
}

func TestActionUnreadableBody(t *testing.T) {

	a := newTestAPI(&mock_db.BaseMockDB{})
	rr := sendAsUser(t, a.serve(workout.CreateExercise).ServeHTTP, `{"name":`)

	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeUnreadable, decodeProblem(t, rr).Code)
}

// TestExerciseRoutes runs the exercise routes on a real database and checks the answers the UI
// reads: the new row from create, an empty 200 from update and delete, and the list.
func TestExerciseRoutes(t *testing.T) {

	a, _ := newSqliteAPI(t)

	rr := sendAsUser(t, a.serve(workout.CreateExercise).ServeHTTP, `{"id":0,"user_id":0,"name":" Squat ","note":"n"}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	var made database.TblUserExercise
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &made))
	assert.Positive(t, made.ID)
	assert.Equal(t, database.TblUserExercise{ID: made.ID, UserID: 1, Name: "Squat", Note: "n"}, made)

	rr = sendAsUser(
		t,
		a.serve(workout.UpdateExercise).ServeHTTP,
		`{"id":`+strconv.Itoa(made.ID)+`,"name":"Back squat"}`,
	)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Empty(t, rr.Body.String())

	rr = getAsUser(t, a.serve(workout.ListExercises).ServeHTTP)
	require.Equal(t, http.StatusOK, rr.Code)
	assert.JSONEq(t, `[{"id":`+strconv.Itoa(made.ID)+`,"user_id":1,"name":"Back squat","note":""}]`, rr.Body.String(),
		"update replaces the note too, so leaving it out clears it")

	rr = sendAsUser(t, a.serve(workout.DeleteExercise).ServeHTTP, `{"id":`+strconv.Itoa(made.ID)+`}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Empty(t, rr.Body.String())

	rr = getAsUser(t, a.serve(workout.ListExercises).ServeHTTP)
	assert.JSONEq(t, `[]`, rr.Body.String(), "an empty list is [], not null")
}

func TestActionEmptyBodyIsUnreadable(t *testing.T) {

	a := newTestAPI(&mock_db.BaseMockDB{})

	for _, act := range []*action.Action{workout.CreateExercise, workout.UpdateExercise, workout.DeleteExercise} {
		rr := sendAsUser(t, a.serve(act).ServeHTTP, ``)
		require.Equal(t, http.StatusBadRequest, rr.Code, act.Name)
		assert.Equal(t, api.CodeUnreadable, decodeProblem(t, rr).Code, act.Name)
	}
}

// newSqliteAPI is the API on an in-memory database with one user, alice, whose id is 1.
func newSqliteAPI(t *testing.T) (*APIV1, database.DB) {

	t.Helper()
	ctx := t.Context()

	db, err := sqlite.OpenSqliteDatabase(ctx, ":memory:")
	require.NoError(t, err)
	require.NoError(t, db.Migrate(ctx))

	user := database.NewDefaultTblUser("alice", []byte("x"))
	_, err = db.AddUser(ctx, &user)
	require.NoError(t, err)

	return newTestAPI(db), db
}

// getAsUser sends a GET to handler as alice.
func getAsUser(t *testing.T, handler http.HandlerFunc) *httptest.ResponseRecorder {

	t.Helper()

	// A user with the default settings, as a logged in request carries.
	user := database.NewDefaultTblUser("alice", nil)
	user.ID = 1

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = auth.PutUser(req, &user)
	rr := httptest.NewRecorder()
	handler(rr, req)

	return rr
}
