// Tests for the workout routes: a workout needs a name and at least one set, every set a step,
// and every step a kind with a unit it can use; the structure goes both ways as an object.

package v1

import (
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/actions/workout"
	"karopon/src/database"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const timedStep = `{"exercise_id":1,"kind":"timed","seconds":20}`

func TestCreateWorkoutChecksSetsAndSteps(t *testing.T) {

	a, _ := newSqliteAPI(t)
	create := a.serve(workout.CreateWorkout).ServeHTTP

	cases := []struct {
		name      string
		structure string
		status    int
		code      api.ErrorCode
	}{
		{"no structure", ``, http.StatusUnprocessableEntity, api.CodeWorkoutEmpty},
		{"no sets", `,"structure":{"sets":[]}`, http.StatusUnprocessableEntity, api.CodeWorkoutEmpty},
		{"sets missing", `,"structure":{"v":1}`, http.StatusUnprocessableEntity, api.CodeWorkoutEmpty},
		{
			"one empty set",
			`,"structure":{"sets":[{"steps":[]}]}`,
			http.StatusUnprocessableEntity,
			api.CodeWorkoutSetEmpty,
		},
		{"not an object", `,"structure":[]`, http.StatusBadRequest, api.CodeUnreadable},
		{"a string with no sets", `,"structure":"{}"`, http.StatusUnprocessableEntity, api.CodeWorkoutEmpty},
		{"a string that is not JSON", `,"structure":"{"`, http.StatusBadRequest, api.CodeUnreadable},
		{"a string, as the Android app sends", `,"structure":"{\"sets\":[{\"steps\":[{\"exercise_id\":1,` +
			`\"kind\":\"timed\",\"seconds\":20}]}]}"`, http.StatusOK, ""},
		{
			"no kind",
			`,"structure":{"sets":[{"steps":[{"exercise_id":1}]}]}`,
			http.StatusBadRequest,
			api.CodeWorkoutUnreadable,
		},
		{"negative reps", `,"structure":{"sets":[{"steps":[{"exercise_id":1,"kind":"reps","reps":-1}]}]}`,
			http.StatusBadRequest, api.CodeWorkoutUnreadable},
		{"negative rounds", `,"structure":{"sets":[{"rounds":-1,"steps":[` + timedStep + `]}]}`,
			http.StatusBadRequest, api.CodeWorkoutUnreadable},
		{"many rounds, as stored workouts may have", `,"structure":{"sets":[{"rounds":5000,"steps":[` +
			timedStep + `]}]}`, http.StatusOK, ""},
		{"one set with a step", `,"structure":{"sets":[{"steps":[` + timedStep + `]}]}`, http.StatusOK, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rr := sendAsUser(t, create, `{"name":"Leg day"`+c.structure+`}`)
			require.Equal(t, c.status, rr.Code, rr.Body.String())
			if c.code != "" {
				assert.Equal(t, c.code, decodeProblem(t, rr).Code)
			}
		})
	}
}

func TestCreateWorkoutNamesTheEmptySet(t *testing.T) {

	a, _ := newSqliteAPI(t)
	rr := sendAsUser(t, a.serve(workout.CreateWorkout).ServeHTTP,
		`{"name":"x","structure":{"sets":[{"steps":[`+timedStep+`]},{"steps":[]}]}}`)

	p := decodeProblem(t, rr)
	assert.Equal(t, api.CodeWorkoutSetEmpty, p.Code)
	assert.Contains(t, p.Detail, "Set 2")
	assert.EqualValues(t, 2, p.Params["set"])
}

func TestCreateWorkoutNeedsAName(t *testing.T) {

	a, _ := newSqliteAPI(t)
	rr := sendAsUser(t, a.serve(workout.CreateWorkout).ServeHTTP,
		`{"name":"  ","structure":{"sets":[{"steps":[`+timedStep+`]}]}}`)

	require.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Equal(t, []string{"#/name"}, problemPointers(t, rr))
	assert.Equal(t, []api.ErrorCode{api.CodeWorkoutNameRequired}, problemCodes(t, rr))
}

func TestCreateWorkoutChecksStepUnits(t *testing.T) {

	a, _ := newSqliteAPI(t)
	create := a.serve(workout.CreateWorkout).ServeHTTP

	cases := []struct {
		name string
		step string
		ok   bool
	}{
		{"weighted in lb", `{"kind":"weighted","reps":8,"weight":60,"unit":"lb"}`, true},
		{"weighted in kg", `{"kind":"weighted","reps":8,"weight":60,"unit":"kg"}`, true},
		{"weighted in free text", `{"kind":"weighted","weight":60,"unit":"pounds"}`, false},
		{"weighted without unit", `{"kind":"weighted","weight":60,"unit":""}`, false},
		{"weighted in a distance unit", `{"kind":"weighted","weight":60,"unit":"km"}`, false},
		{"distance in yd", `{"kind":"distance","distance":400,"unit":"yd"}`, true},
		{"distance in a weight unit", `{"kind":"distance","distance":5,"unit":"kg"}`, false},
		{"timed without unit", `{"kind":"timed","seconds":20}`, true},
		{"timed with a unit", `{"kind":"timed","seconds":20,"unit":"kg"}`, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rr := sendAsUser(t, create, `{"name":"x","structure":{"sets":[{"steps":[`+c.step+`]}]}}`)
			if c.ok {
				assert.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
				return
			}
			assert.Equal(t, http.StatusBadRequest, rr.Code)
			assert.Equal(t, api.CodeWorkoutUnreadable, decodeProblem(t, rr).Code)
			assert.Contains(t, decodeProblem(t, rr).Detail, "Set 1, step 1")
		})
	}
}

func TestCreateWorkoutTooLarge(t *testing.T) {

	a, _ := newSqliteAPI(t)
	steps := strings.Repeat(timedStep+",", 3000) + timedStep
	rr := sendAsUser(
		t,
		a.serve(workout.CreateWorkout).ServeHTTP,
		`{"name":"x","structure":{"sets":[{"steps":[`+steps+`]}]}}`,
	)

	require.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Equal(t, api.CodeWorkoutTooLarge, decodeProblem(t, rr).Code)
}

// TestWorkoutRoundTrip creates a workout, reads it back as the UI does, and updates it with and
// without cue settings: cues left out are kept, cues sent replace them.
func TestWorkoutRoundTrip(t *testing.T) {

	a, _ := newSqliteAPI(t)

	rr := sendAsUser(t, a.serve(workout.CreateWorkout).ServeHTTP,
		`{"name":" Leg day ","structure":{"sets":[{"name":"Main","steps":[`+
			`{"exercise_id":3,"kind":"weighted","reps":5,"weight":100,"unit":"kg"}]}]}}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	var made workout.Workout
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &made))
	assert.Equal(t, "Leg day", made.Name)
	assert.Equal(t, database.DefaultCues(), made.Structure.Cues, "a new workout gets the default cues")
	assert.Equal(t, 1, made.Structure.Sets[0].Rounds, "rounds default to 1")
	assert.JSONEq(t,
		`{"exercise_id":3,"kind":"weighted","seconds":0,"reps":5,"weight":100,"distance":0,"unit":"kg"}`,
		mustJSON(t, made.Structure.Sets[0].Steps[0]),
		"every field is sent, as the UI reads them")

	id := strconv.Itoa(made.ID)

	rr = sendAsUser(t, a.serve(workout.UpdateWorkout).ServeHTTP,
		`{"id":`+id+`,"name":"Leg day","structure":{"sets":[{"rounds":3,"steps":[`+timedStep+`]}],`+
			`"cues":{"beeps":false,"nextSeconds":9}}}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	rr = sendAsUser(t, a.serve(workout.UpdateWorkout).ServeHTTP,
		`{"id":`+id+`,"name":"Leg day 2","structure":{"sets":[{"rounds":4,"steps":[`+timedStep+`]}]}}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	rr = getAsUser(t, a.serve(workout.ListWorkouts).ServeHTTP)
	var list []workout.Workout
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &list))
	require.Len(t, list, 1)
	assert.Equal(t, "Leg day 2", list[0].Name)
	assert.Equal(t, 4, list[0].Structure.Sets[0].Rounds)
	assert.False(t, list[0].Structure.Cues.Beeps, "cues sent before are kept when left out")
	assert.InDelta(t, 9, list[0].Structure.Cues.NextSeconds, 0)

	rr = sendAsUser(t, a.serve(workout.UpdateWorkout).ServeHTTP,
		`{"id":999,"name":"x","structure":{"sets":[{"steps":[`+timedStep+`]}]}}`)
	assert.Equal(t, http.StatusConflict, rr.Code)
	assert.Equal(t, api.CodeWorkoutNoLongerExists, decodeProblem(t, rr).Code)

	rr = sendAsUser(t, a.serve(workout.DeleteWorkout).ServeHTTP, `{"id":`+id+`}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = getAsUser(t, a.serve(workout.ListWorkouts).ServeHTTP)
	assert.JSONEq(t, `[]`, rr.Body.String())
}

// TestListWorkoutsReadsOldBlobs lists a workout stored before cues, rounds or steps were always
// written: the API fills them in as the workout page always has.
func TestListWorkoutsReadsOldBlobs(t *testing.T) {

	a, db := newSqliteAPI(t)

	_, err := db.AddUserWorkout(t.Context(), &database.TblUserWorkout{
		UserID: 1, Name: "Old", Structure: `{"v":1,"sets":[{"name":"A","tags":["x"]}],"cues":{"beeps":false}}`,
	})
	require.NoError(t, err)

	rr := getAsUser(t, a.serve(workout.ListWorkouts).ServeHTTP)
	var list []workout.Workout
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &list))
	require.Len(t, list, 1)

	s := list[0].Structure
	assert.Equal(t, 1, s.Sets[0].Rounds)
	assert.NotNil(t, s.Sets[0].Steps)
	assert.False(t, s.Cues.Beeps)
	assert.True(t, s.Cues.SayStep, "cues the blob leaves out take their defaults")
	assert.NotContains(t, rr.Body.String(), "tags", "unknown fields are dropped")
}

func mustJSON(t *testing.T, v any) string {

	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)

	return string(b)
}
