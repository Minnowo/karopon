// Tests for the workout run routes: a run must have a name, sane times, steps with known kinds,
// positions from 1 and units their kind can use, and a plan place when it names a plan.

package v1

import (
	"context"
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/actions/workout"
	"karopon/src/database"
	"karopon/src/database/mock_db"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateRunChecks(t *testing.T) {

	planID := 4

	cases := []struct {
		name   string
		edit   func(l *database.NewWorkoutLog)
		status int
		code   api.ErrorCode
	}{
		{"weighted in lb", func(l *database.NewWorkoutLog) {
			l.Steps[0].Step.Kind, l.Steps[0].Step.Unit = database.StepKindWeighted, "lb"
		}, http.StatusOK, ""},
		{"distance in mi", func(l *database.NewWorkoutLog) {
			l.Steps[0].Step.Kind, l.Steps[0].Step.Unit = database.StepKindDistance, "mi"
		}, http.StatusOK, ""},
		{"reps without unit", func(l *database.NewWorkoutLog) {}, http.StatusOK, ""},
		{"weighted in lbs", func(l *database.NewWorkoutLog) {
			l.Steps[0].Step.Kind, l.Steps[0].Step.Unit = database.StepKindWeighted, "lbs"
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"weighted without unit", func(l *database.NewWorkoutLog) {
			l.Steps[0].Step.Kind = database.StepKindWeighted
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"reps in kg", func(l *database.NewWorkoutLog) {
			l.Steps[0].Step.Unit = "kg"
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"plan without place", func(l *database.NewWorkoutLog) {
			l.WorkoutLog.PlanID = &planID
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"plan with place", func(l *database.NewWorkoutLog) {
			l.WorkoutLog.PlanID, l.WorkoutLog.PlanWeek, l.WorkoutLog.PlanSlot = &planID, 1, 2
		}, http.StatusOK, ""},
		{"no name", func(l *database.NewWorkoutLog) {
			l.WorkoutLog.Name = " "
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"stops before it starts", func(l *database.NewWorkoutLog) {
			l.WorkoutLog.StartTime = database.TimeMillis(l.WorkoutLog.StopTime.Time().Add(1e9))
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"negative pause", func(l *database.NewWorkoutLog) {
			l.WorkoutLog.PausedMs = -1
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"no steps", func(l *database.NewWorkoutLog) {
			l.Steps = nil
		}, http.StatusUnprocessableEntity, api.CodeWorkoutLogNoSteps},
		{"step without name", func(l *database.NewWorkoutLog) {
			l.Steps[0].Step.Name = ""
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"step of no kind", func(l *database.NewWorkoutLog) {
			l.Steps[0].Step.Kind = "jumping"
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"step in round 0", func(l *database.NewWorkoutLog) {
			l.Steps[0].Step.Round = 0
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"segment stops before it starts", func(l *database.NewWorkoutLog) {
			l.Steps[0].Segments = []database.TimeSegment{
				{StartTime: database.TimeMillis(l.WorkoutLog.StopTime.Time().Add(1e9))},
			}
		}, http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := newTestAPI(&runMockDB{})
			rr := sendAsUser(t, a.serve(workout.CreateWorkoutRun).ServeHTTP, runWith(t, c.edit))
			require.Equal(t, c.status, rr.Code, rr.Body.String())
			if c.code != "" {
				assert.Equal(t, c.code, decodeProblem(t, rr).Code)
			}
		})
	}
}

func TestCreateRunSavesForTheUser(t *testing.T) {

	db := &runMockDB{}
	rr := sendAsUser(
		t,
		newTestAPI(db).serve(workout.CreateWorkoutRun).ServeHTTP,
		runWith(t, func(l *database.NewWorkoutLog) {
			l.WorkoutLog.UserID = 99
			l.WorkoutLog.Name = " Leg day "
		}),
	)

	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Equal(t, 1, db.saved.WorkoutLog.UserID, "the run is the caller's, whatever the body says")
	assert.Equal(t, "Leg day", db.saved.WorkoutLog.Name)
}

func TestUpdateRunChecks(t *testing.T) {

	cases := []struct {
		name   string
		body   string
		status int
		code   api.ErrorCode
	}{
		{"no id", `{"workoutlog":{"note":"x"},"steps":[]}`, http.StatusBadRequest, api.CodeWorkoutLogNotFound},
		{"step without id", `{"workoutlog":{"id":3,"note":""},"steps":[{"actual_reps":5}]}`,
			http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{"negative weight", `{"workoutlog":{"id":3,"note":""},"steps":[{"id":9,"actual_weight":-1}]}`,
			http.StatusBadRequest, api.CodeWorkoutLogUnreadable},
		{
			"gone",
			`{"workoutlog":{"id":3,"note":"x"},"steps":[]}`,
			http.StatusConflict,
			api.CodeWorkoutLogNoLongerExists,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := newTestAPI(&runMockDB{updateErr: database.ErrUserDoesNotHaveThisID})
			rr := sendAsUser(t, a.serve(workout.UpdateWorkoutRun).ServeHTTP, c.body)
			require.Equal(t, c.status, rr.Code, rr.Body.String())
			assert.Equal(t, c.code, decodeProblem(t, rr).Code)
		})
	}
}

func TestListRunsPaging(t *testing.T) {

	a, _ := newSqliteAPI(t)
	list := a.serve(workout.ListWorkoutRuns).ServeHTTP

	for _, q := range []string{"", "?n=0", "?n=-1", "?n=5&offset=2"} {
		rr := getAsUser(t, withQuery(list, q))
		require.Equal(t, http.StatusOK, rr.Code, q)
		assert.JSONEq(t, `[]`, rr.Body.String(), "%s: no runs is [], not null", q)
	}

	for _, q := range []string{"?n=x", "?offset=-1", "?offset=y"} {
		rr := getAsUser(t, withQuery(list, q))
		require.Equal(t, http.StatusBadRequest, rr.Code, q)
		assert.Equal(t, api.CodeWorkoutLogsRequestUnreadable, decodeProblem(t, rr).Code, q)
	}
}

func TestDeleteRun(t *testing.T) {

	db := &runMockDB{}
	a := newTestAPI(db)

	rr := sendAsUser(t, a.serve(workout.DeleteWorkoutRun).ServeHTTP, `{"id":0}`)
	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeWorkoutLogNotFound, decodeProblem(t, rr).Code)

	rr = sendAsUser(t, a.serve(workout.DeleteWorkoutRun).ServeHTTP, `{"id":7}`)
	require.Equal(t, http.StatusOK, rr.Code)
	assert.Empty(t, rr.Body.String())
	assert.Equal(t, 7, db.deleted)
}

func TestExerciseStatsChecks(t *testing.T) {

	// BaseMockDB panics on any call, so reaching the database fails the test.
	a := newTestAPI(&mock_db.BaseMockDB{})
	stats := a.serve(workout.GetExerciseStats).ServeHTTP
	chart := func(groupBy, start string) string {
		return `{"exercises":[1],"measure":"REPS","start":"` + start + `","end":"now","groupby":"` + groupBy +
			`","aggregate":"SUM","timezone":"UTC"}`
	}

	rr := sendAsUser(t, stats, chart("FORTNIGHT", "now-30d"))
	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeChartSettingsInvalid, decodeProblem(t, rr).Code)

	rr = sendAsUser(t, stats, chart("WEEK", "last month"))
	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeChartStartInvalid, decodeProblem(t, rr).Code)
}

// TestRunSchemaRequiresOnlyWhatEveryRunHas checks that an AI need not send ids, creation time or
// targets a step's kind does not use.
func TestRunSchemaRequiresOnlyWhatEveryRunHas(t *testing.T) {

	var schema struct {
		Properties struct {
			WorkoutLog struct {
				Required []string `json:"required"`
			} `json:"workoutlog"`
			Steps struct {
				Items struct {
					Properties struct {
						Step struct {
							Required []string `json:"required"`
						} `json:"step"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"steps"`
		} `json:"properties"`
	}
	require.NoError(t, json.Unmarshal(workout.CreateWorkoutRun.Schema, &schema))

	assert.ElementsMatch(t, []string{"name", "start_time", "stop_time"}, schema.Properties.WorkoutLog.Required)
	assert.ElementsMatch(t, []string{"name", "kind", "set", "round", "step"},
		schema.Properties.Steps.Items.Properties.Step.Required)
}

// runMockDB saves runs without a database: the run saved is the one loaded back.
type runMockDB struct {
	mock_db.BaseMockDB
	saved     database.NewWorkoutLog
	updateErr error
	deleted   int
}

func (m *runMockDB) AddUserWorkoutLog(ctx context.Context, l *database.NewWorkoutLog) (int, error) {
	m.saved = *l

	return 1, nil
}

func (m *runMockDB) LoadUserWorkoutLog(
	ctx context.Context,
	userID int,
	id int,
	out *database.WorkoutLogWithSteps,
) error {
	out.WorkoutLog = m.saved.WorkoutLog
	out.WorkoutLog.ID = id

	return nil
}

// runWith is a run of one step, changed by edit before it is sent.
func runWith(t *testing.T, edit func(l *database.NewWorkoutLog)) string {

	t.Helper()

	l := database.NewWorkoutLog{
		WorkoutLog: database.TblUserWorkoutLog{Name: "Leg day"},
		Steps: []database.NewWorkoutLogStep{{Step: database.TblUserWorkoutStepLog{
			Name: "Squat", Kind: database.StepKindReps, SetNumber: 1, Round: 1, Step: 1,
		}}},
	}
	edit(&l)

	b, err := json.Marshal(l)
	require.NoError(t, err)

	return string(b)
}

func (m *runMockDB) UpdateUserWorkoutLog(ctx context.Context, l *database.WorkoutLogWithSteps) error {
	return m.updateErr
}

func (m *runMockDB) DeleteUserWorkoutLog(ctx context.Context, userID int, id int) error {
	m.deleted = id

	return nil
}

// withQuery calls handler with the query string q added to the request's URL.
func withQuery(handler http.HandlerFunc, q string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.URL.RawQuery = strings.TrimPrefix(q, "?")
		handler(w, r)
	}
}
