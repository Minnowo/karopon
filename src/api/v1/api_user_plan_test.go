// Tests for the plan checks and for moving a plan to another workout.

package v1

import (
	"bytes"
	"context"
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"karopon/src/database/mock_db"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidatePlan(t *testing.T) {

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
		want      error
	}{
		{"valid", "PPL", change(`{"week":2,"exercise_id":5,"nth":1,"weight":105,"rounds":3}`), nil},
		{"no changes", "PPL", `{"weeks":1,"slots":[{"workout_id":3}]}`, nil},
		{"blank name", "  ", change(``), ErrPlanEmptyName},
		{"no structure", "PPL", ``, ErrPlanNoSlots},
		{"no slots", "PPL", `{"weeks":4,"slots":[]}`, ErrPlanNoSlots},
		{"not json", "PPL", `{`, ErrPlanStructureInvalid},
		{"no weeks", "PPL", `{"weeks":0,"slots":[{"workout_id":3}]}`, ErrPlanStructureInvalid},
		{"too many weeks", "PPL", `{"weeks":53,"slots":[{"workout_id":3}]}`, ErrPlanStructureInvalid},
		{"no workout", "PPL", `{"weeks":4,"slots":[{"workout_id":0}]}`, ErrPlanStructureInvalid},
		{"change past the last week", "PPL", change(`{"week":5,"exercise_id":5,"nth":1}`), ErrPlanStructureInvalid},
		{"change in week 0", "PPL", change(`{"week":0,"exercise_id":5,"nth":1}`), ErrPlanStructureInvalid},
		{"change without exercise", "PPL", change(`{"week":1,"exercise_id":0,"nth":1}`), ErrPlanStructureInvalid},
		{"change of the 0th step", "PPL", change(`{"week":1,"exercise_id":5,"nth":0}`), ErrPlanStructureInvalid},
		{"negative weight", "PPL", change(`{"week":1,"exercise_id":5,"nth":1,"weight":-1}`), ErrPlanStructureInvalid},
		{"zero rounds", "PPL", change(`{"week":1,"exercise_id":5,"nth":1,"rounds":0}`), ErrPlanStructureInvalid},
		{
			"percent of tm",
			"PPL",
			tms(`{"exercise_id":5,"weight":100,"unit":"kg"}`, `{"week":1,"exercise_id":5,"nth":1,"weight_pct":65}`),
			nil,
		},
		{"percent without tm", "PPL", change(`{"week":1,"exercise_id":5,"nth":1,"weight_pct":65}`), nil},
		{
			"weight and percent",
			"PPL",
			change(`{"week":1,"exercise_id":5,"nth":1,"weight":60,"weight_pct":65}`),
			ErrPlanStructureInvalid,
		},
		{
			"negative percent",
			"PPL",
			change(`{"week":1,"exercise_id":5,"nth":1,"weight_pct":-5}`),
			ErrPlanStructureInvalid,
		},
		{
			"huge percent",
			"PPL",
			change(`{"week":1,"exercise_id":5,"nth":1,"weight_pct":1001}`),
			ErrPlanStructureInvalid,
		},
		{"tm without exercise", "PPL", tms(`{"exercise_id":0,"weight":100,"unit":"kg"}`, ``), ErrPlanStructureInvalid},
		{
			"tm twice",
			"PPL",
			tms(`{"exercise_id":5,"weight":100,"unit":"kg"},{"exercise_id":5,"weight":90,"unit":"kg"}`, ``),
			ErrPlanStructureInvalid,
		},
		{"negative tm", "PPL", tms(`{"exercise_id":5,"weight":-1,"unit":"kg"}`, ``), ErrPlanStructureInvalid},
		{"tm in km", "PPL", tms(`{"exercise_id":5,"weight":100,"unit":"km"}`, ``), ErrPlanStructureInvalid},
		{"tm without unit", "PPL", tms(`{"exercise_id":5,"weight":100}`, ``), ErrPlanStructureInvalid},
		{
			"repeating with a step",
			"PPL",
			`{"weeks":4,"repeat":true,"tms":[{"exercise_id":5,"weight":100,"unit":"kg","step":5}],"slots":[{"workout_id":3}]}`,
			nil,
		},
		{
			"negative step",
			"PPL",
			tms(`{"exercise_id":5,"weight":100,"unit":"kg","step":-5}`, ``),
			ErrPlanStructureInvalid,
		},
		{"linear rule", "PPL", rules(`{"exercise_id":5,"kind":"linear","step":2.5,"unit":"kg"}`), nil},
		{
			"double rule",
			"PPL",
			rules(`{"exercise_id":5,"kind":"double","step":5,"unit":"lb","min_reps":8,"max_reps":12}`),
			nil,
		},
		{
			"rule of no kind",
			"PPL",
			rules(`{"exercise_id":5,"kind":"wave","step":2.5,"unit":"kg"}`),
			ErrPlanStructureInvalid,
		},
		{
			"rule without exercise",
			"PPL",
			rules(`{"exercise_id":0,"kind":"linear","step":2.5,"unit":"kg"}`),
			ErrPlanStructureInvalid,
		},
		{
			"rule twice",
			"PPL",
			rules(
				`{"exercise_id":5,"kind":"linear","step":2.5,"unit":"kg"},{"exercise_id":5,"kind":"linear","step":5,"unit":"kg"}`,
			),
			ErrPlanStructureInvalid,
		},
		{
			"rule with negative step",
			"PPL",
			rules(`{"exercise_id":5,"kind":"linear","step":-2.5,"unit":"kg"}`),
			ErrPlanStructureInvalid,
		},
		{
			"rule in km",
			"PPL",
			rules(`{"exercise_id":5,"kind":"linear","step":2.5,"unit":"km"}`),
			ErrPlanStructureInvalid,
		},
		{
			"double rule without reps",
			"PPL",
			rules(`{"exercise_id":5,"kind":"double","step":5,"unit":"kg"}`),
			ErrPlanStructureInvalid,
		},
		{
			"double rule range backwards",
			"PPL",
			rules(`{"exercise_id":5,"kind":"double","step":5,"unit":"kg","min_reps":12,"max_reps":8}`),
			ErrPlanStructureInvalid,
		},
		{
			"too large", "PPL",
			`{"weeks":1,"slots":[{"workout_id":3}],"x":"` + strings.Repeat("a", maxPlanStructureLen) + `"}`,
			ErrPlanStructureTooLarge,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := validatePlan(&database.TblUserPlan{Name: c.plan, Structure: c.structure})
			if c.want == nil {
				assert.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, c.want)
		})
	}
}

func TestValidateWorkoutLogPlanPlace(t *testing.T) {

	planID := 4

	step := database.TblUserWorkoutStepLog{Name: "Squat", Kind: database.StepKindReps, SetNumber: 1, Round: 1, Step: 1}
	l := &database.NewWorkoutLog{
		WorkoutLog: database.TblUserWorkoutLog{Name: "Leg day"},
		Steps:      []database.NewWorkoutLogStep{{Step: step}},
	}
	l.WorkoutLog.PlanID = &planID
	assert.ErrorIs(t, validateNewWorkoutLog(l), ErrWorkoutLogInvalidPlanPlace)

	l.WorkoutLog.PlanWeek = 1
	l.WorkoutLog.PlanSlot = 2
	assert.NoError(t, validateNewWorkoutLog(l))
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

	a.setUserPlanPosition(rr, req)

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
