// Tests for the plan routes: a plan needs a name, weeks, a workout in each slot, and valid
// changes, training maxes and rules; it goes both ways as an object; and it can be moved.

package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/actions/workout"
	"karopon/src/api/auth"
	"karopon/src/database"
	"karopon/src/database/mock_db"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// planWant is what creating a plan should answer.
type planWant struct {
	status int
	code   api.ErrorCode
}

var (
	wantOK    = planWant{http.StatusOK, ""}
	wantName  = planWant{http.StatusUnprocessableEntity, api.CodeValidation}
	wantEmpty = planWant{http.StatusUnprocessableEntity, api.CodePlanEmpty}
	wantBad   = planWant{http.StatusBadRequest, api.CodePlanUnreadable}
	wantLarge = planWant{http.StatusUnprocessableEntity, api.CodePlanTooLarge}
)

func TestPlanChecks(t *testing.T) {

	a, _ := newSqliteAPI(t)
	create := a.serve(workout.CreatePlan).ServeHTTP

	change := func(c string) string {
		return `{"weeks":4,"slots":[{"workout_id":3,"changes":[` + c + `]}]}`
	}

	rules := func(r string) string {
		return `{"weeks":4,"rules":[` + r + `],"slots":[{"workout_id":3}]}`
	}

	tms := func(tm, c string) string {
		return `{"weeks":4,"tms":[` + tm + `],"slots":[{"workout_id":3,"changes":[` + c + `]}]}`
	}

	cases := []struct {
		name      string
		plan      string
		structure string
		want      planWant
	}{
		{"valid", "PPL", change(`{"week":2,"exercise_id":5,"nth":1,"weight":105,"rounds":3}`), wantOK},
		{"no changes", "PPL", `{"weeks":1,"slots":[{"workout_id":3}]}`, wantOK},
		{"blank name", "  ", change(``), wantName},
		{"no structure", "PPL", ``, wantEmpty},
		{"no slots", "PPL", `{"weeks":4,"slots":[]}`, wantEmpty},
		{"no weeks", "PPL", `{"weeks":0,"slots":[{"workout_id":3}]}`, wantBad},
		{"too many weeks", "PPL", `{"weeks":53,"slots":[{"workout_id":3}]}`, wantBad},
		{"no workout", "PPL", `{"weeks":4,"slots":[{"workout_id":0}]}`, wantBad},
		{"change past the last week", "PPL", change(`{"week":5,"exercise_id":5,"nth":1}`), wantBad},
		{"change in week 0", "PPL", change(`{"week":0,"exercise_id":5,"nth":1}`), wantBad},
		{"change without exercise", "PPL", change(`{"week":1,"exercise_id":0,"nth":1}`), wantBad},
		{"change of the 0th step", "PPL", change(`{"week":1,"exercise_id":5,"nth":0}`), wantBad},
		{"negative weight", "PPL", change(`{"week":1,"exercise_id":5,"nth":1,"weight":-1}`), wantBad},
		{"zero rounds", "PPL", change(`{"week":1,"exercise_id":5,"nth":1,"rounds":0}`), wantBad},
		{
			"percent of tm",
			"PPL",
			tms(`{"exercise_id":5,"weight":100,"unit":"kg"}`, `{"week":1,"exercise_id":5,"nth":1,"weight_pct":65}`),
			wantOK,
		},
		{"percent without tm", "PPL", change(`{"week":1,"exercise_id":5,"nth":1,"weight_pct":65}`), wantOK},
		{
			"weight and percent",
			"PPL",
			change(`{"week":1,"exercise_id":5,"nth":1,"weight":60,"weight_pct":65}`),
			wantBad,
		},
		{
			"negative percent",
			"PPL",
			change(`{"week":1,"exercise_id":5,"nth":1,"weight_pct":-5}`),
			wantBad,
		},
		{
			"huge percent",
			"PPL",
			change(`{"week":1,"exercise_id":5,"nth":1,"weight_pct":1001}`),
			wantBad,
		},
		{"tm without exercise", "PPL", tms(`{"exercise_id":0,"weight":100,"unit":"kg"}`, ``), wantBad},
		{
			"tm twice",
			"PPL",
			tms(`{"exercise_id":5,"weight":100,"unit":"kg"},{"exercise_id":5,"weight":90,"unit":"kg"}`, ``),
			wantBad,
		},
		{"negative tm", "PPL", tms(`{"exercise_id":5,"weight":-1,"unit":"kg"}`, ``), wantBad},
		{"tm in km", "PPL", tms(`{"exercise_id":5,"weight":100,"unit":"km"}`, ``), wantBad},
		{"tm without unit", "PPL", tms(`{"exercise_id":5,"weight":100}`, ``), wantBad},
		{
			"repeating with a step",
			"PPL",
			`{"weeks":4,"repeat":true,"tms":[{"exercise_id":5,"weight":100,"unit":"kg","step":5}],"slots":[{"workout_id":3}]}`,
			wantOK,
		},
		{
			"negative step",
			"PPL",
			tms(`{"exercise_id":5,"weight":100,"unit":"kg","step":-5}`, ``),
			wantBad,
		},
		{"linear rule", "PPL", rules(`{"exercise_id":5,"kind":"linear","step":2.5,"unit":"kg"}`), wantOK},
		{
			"double rule",
			"PPL",
			rules(`{"exercise_id":5,"kind":"double","step":5,"unit":"lb","min_reps":8,"max_reps":12}`),
			wantOK,
		},
		{
			"rule of no kind",
			"PPL",
			rules(`{"exercise_id":5,"kind":"wave","step":2.5,"unit":"kg"}`),
			wantBad,
		},
		{
			"rule without exercise",
			"PPL",
			rules(`{"exercise_id":0,"kind":"linear","step":2.5,"unit":"kg"}`),
			wantBad,
		},
		{
			"rule twice",
			"PPL",
			rules(
				`{"exercise_id":5,"kind":"linear","step":2.5,"unit":"kg"},{"exercise_id":5,"kind":"linear","step":5,"unit":"kg"}`,
			),
			wantBad,
		},
		{
			"rule with negative step",
			"PPL",
			rules(`{"exercise_id":5,"kind":"linear","step":-2.5,"unit":"kg"}`),
			wantBad,
		},
		{
			"rule in km",
			"PPL",
			rules(`{"exercise_id":5,"kind":"linear","step":2.5,"unit":"km"}`),
			wantBad,
		},
		{
			"double rule without reps",
			"PPL",
			rules(`{"exercise_id":5,"kind":"double","step":5,"unit":"kg"}`),
			wantBad,
		},
		{
			"double rule range backwards",
			"PPL",
			rules(`{"exercise_id":5,"kind":"double","step":5,"unit":"kg","min_reps":12,"max_reps":8}`),
			wantBad,
		},
		{
			"too large", "PPL",
			`{"weeks":1,"slots":[` + strings.Repeat(`{"workout_id":3},`, 20000) + `{"workout_id":3}]}`,
			wantLarge,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := `{"name":` + strconv.Quote(c.plan) + `}`
			if c.structure != "" {
				body = `{"name":` + strconv.Quote(c.plan) + `,"structure":` + c.structure + `}`
			}
			rr := sendAsUser(t, create, body)
			require.Equal(t, c.want.status, rr.Code, rr.Body.String())
			if c.want.code != "" {
				assert.Equal(t, c.want.code, decodeProblem(t, rr).Code)
			}
		})
	}
}

func TestPlanStructureMustBeAnObject(t *testing.T) {

	a, _ := newSqliteAPI(t)
	create := a.serve(workout.CreatePlan).ServeHTTP

	for _, structure := range []string{`"{\"weeks\":1,\"slots\":[{\"workout_id\":3}]}"`, `{`, `{"weeks":"4"}`} {
		rr := sendAsUser(t, create, `{"name":"x","structure":`+structure+`}`)
		require.Equal(t, http.StatusBadRequest, rr.Code, structure)
		assert.Equal(t, api.CodeUnreadable, decodeProblem(t, rr).Code, structure)
	}
}

// TestPlanRoundTrip creates a plan, reads it back as the UI does with every list present, edits
// it so the position no longer fits, and deletes it.
func TestPlanRoundTrip(t *testing.T) {

	a, _ := newSqliteAPI(t)

	rr := sendAsUser(t, a.serve(workout.CreatePlan).ServeHTTP,
		`{"name":" PPL ","structure":{"weeks":2,"slots":[{"workout_id":3},{"workout_id":4}]}}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	var made workout.Plan
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &made))
	assert.Equal(t, "PPL", made.Name)
	assert.Equal(t, 1, made.Week)
	assert.Equal(t, 1, made.Slot)
	assert.JSONEq(
		t,
		`{"weeks":2,"slots":[{"workout_id":3,"changes":[]},{"workout_id":4,"changes":[]}],`+
			`"tms":[],"rules":[],"repeat":false}`,
		mustJSON(t, made.Structure),
		"every list is present, as the UI reads them",
	)

	id := strconv.Itoa(made.ID)
	rr = sendAsUser(t, a.serve(workout.SetPlanPosition).ServeHTTP, `{"id":`+id+`,"week":2,"slot":2}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	rr = sendAsUser(t, a.serve(workout.UpdatePlan).ServeHTTP,
		`{"id":`+id+`,"name":"PPL","structure":{"weeks":1,"slots":[{"workout_id":3}]}}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	rr = getAsUser(t, a.serve(workout.ListPlans).ServeHTTP)
	var list []workout.Plan
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &list))
	require.Len(t, list, 1)
	assert.Equal(t, 2, list[0].Week, "a position past a shorter plan's end means done")
	assert.Equal(t, 1, list[0].Slot)

	rr = sendAsUser(t, a.serve(workout.UpdatePlan).ServeHTTP,
		`{"id":999,"name":"x","structure":{"weeks":1,"slots":[{"workout_id":3}]}}`)
	assert.Equal(t, http.StatusConflict, rr.Code)
	assert.Equal(t, api.CodePlanNoLongerExists, decodeProblem(t, rr).Code)

	rr = sendAsUser(t, a.serve(workout.DeletePlan).ServeHTTP, `{"id":`+id+`}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = getAsUser(t, a.serve(workout.ListPlans).ServeHTTP)
	assert.JSONEq(t, `[]`, rr.Body.String())
}

type planPositionMockDB struct {
	mock_db.BaseMockDB

	userID, planID, week, slot int
	err                        error
}

func (m *planPositionMockDB) SetUserPlanPosition(_ context.Context, userID, planID, week, slot int) error {
	m.userID, m.planID, m.week, m.slot = userID, planID, week, slot
	return m.err
}

func postPlanPositionAs(t *testing.T, a *APIV1, body string) *httptest.ResponseRecorder {

	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	req = auth.PutUser(req, &database.TblUser{ID: 1, Name: "alice"})
	rr := httptest.NewRecorder()

	a.serve(workout.SetPlanPosition).ServeHTTP(rr, req)

	return rr
}

func TestSetPlanPosition(t *testing.T) {

	db := &planPositionMockDB{}
	rr := postPlanPositionAs(t, newTestAPI(db), `{"id":3,"week":2,"slot":4}`)

	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Equal(t, 1, db.userID)
	assert.Equal(t, 3, db.planID)
	assert.Equal(t, 2, db.week)
	assert.Equal(t, 4, db.slot)

	db = &planPositionMockDB{err: database.ErrUserDoesNotHaveThisID}
	rr = postPlanPositionAs(t, newTestAPI(db), `{"id":3,"week":2,"slot":4}`)
	require.Equal(t, http.StatusConflict, rr.Code)
	assert.Equal(t, api.CodePlanNoLongerExists, decodeProblem(t, rr).Code)
}

func TestSetPlanPositionRejectsBadRequests(t *testing.T) {

	cases := []struct {
		body string
		code api.ErrorCode
	}{
		{`{"id":0,"week":1,"slot":1}`, api.CodePlanNotFound},
		{`{"id":3,"week":0,"slot":1}`, api.CodePlanUnreadable},
		{`{"id":3,"week":1,"slot":0}`, api.CodePlanUnreadable},
	}

	for _, c := range cases {
		// BaseMockDB panics on any call, so reaching the database fails the test.
		rr := postPlanPositionAs(t, newTestAPI(&mock_db.BaseMockDB{}), c.body)

		require.Equal(t, http.StatusBadRequest, rr.Code, c.body)
		assert.Equal(t, c.code, decodeProblem(t, rr).Code, c.body)
	}
}
