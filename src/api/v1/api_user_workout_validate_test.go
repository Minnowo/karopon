// Tests for the workout checks: a workout needs a name and at least one set,
// and every set needs at least one step.

package v1

import (
	"errors"
	"karopon/src/database"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func workoutWith(structure string) *database.TblUserWorkout {
	return &database.TblUserWorkout{Name: "Leg day", Structure: structure}
}

func TestValidateWorkoutNeedsASetWithAStep(t *testing.T) {

	step := `{"exercise_id":1,"kind":"timed","seconds":20}`

	cases := []struct {
		name      string
		structure string
		want      error
	}{
		{"no structure", ``, ErrWorkoutNoSets},
		{"no sets", `{"v":1,"sets":[]}`, ErrWorkoutNoSets},
		{"sets missing", `{"v":1}`, ErrWorkoutNoSets},
		{"one empty set", `{"v":1,"sets":[{"steps":[]}]}`, ErrWorkoutEmptySet},
		{"not an object", `[]`, ErrWorkoutStructureInvalidJSON},
		{"one set with a step", `{"v":1,"sets":[{"steps":[` + step + `]}]}`, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := validateWorkout(workoutWith(c.structure))
			if c.want == nil {
				assert.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, c.want)
		})
	}
}

func TestValidateWorkoutNamesTheEmptySet(t *testing.T) {

	step := `{"exercise_id":1,"kind":"timed","seconds":20}`
	err := validateWorkout(workoutWith(`{"v":1,"sets":[{"steps":[` + step + `]},{"steps":[]}]}`))

	var setErr *WorkoutSetError
	require.True(t, errors.As(err, &setErr), "got %v", err)
	assert.Equal(t, 2, setErr.Set)
}

func TestValidateWorkoutChecksStepUnits(t *testing.T) {

	cases := []struct {
		name string
		step string
		want error
	}{
		{"weighted in lb", `{"kind":"weighted","reps":8,"weight":60,"unit":"lb"}`, nil},
		{"weighted in kg", `{"kind":"weighted","reps":8,"weight":60,"unit":"kg"}`, nil},
		{"weighted in free text", `{"kind":"weighted","weight":60,"unit":"pounds"}`, ErrWorkoutStepInvalidUnit},
		{"weighted without unit", `{"kind":"weighted","weight":60,"unit":""}`, ErrWorkoutStepInvalidUnit},
		{"weighted in a distance unit", `{"kind":"weighted","weight":60,"unit":"km"}`, ErrWorkoutStepInvalidUnit},
		{"distance in yd", `{"kind":"distance","distance":400,"unit":"yd"}`, nil},
		{"distance in a weight unit", `{"kind":"distance","distance":5,"unit":"kg"}`, ErrWorkoutStepInvalidUnit},
		{"timed without unit", `{"kind":"timed","seconds":20}`, nil},
		{"timed with a unit", `{"kind":"timed","seconds":20,"unit":"kg"}`, ErrWorkoutStepInvalidUnit},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := validateWorkout(workoutWith(`{"v":1,"sets":[{"steps":[` + c.step + `]}]}`))
			if c.want == nil {
				assert.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, c.want)
		})
	}
}

func TestValidateNewWorkoutLogChecksStepUnits(t *testing.T) {

	logWith := func(kind database.StepKind, unit string) *database.NewWorkoutLog {
		step := database.TblUserWorkoutStepLog{Name: "Squat", Kind: kind, SetNumber: 1, Round: 1, Step: 1, Unit: unit}

		return &database.NewWorkoutLog{
			WorkoutLog: database.TblUserWorkoutLog{Name: "Leg day"},
			Steps:      []database.NewWorkoutLogStep{{Step: step}},
		}
	}

	assert.NoError(t, validateNewWorkoutLog(logWith(database.StepKindWeighted, "lb")))
	assert.NoError(t, validateNewWorkoutLog(logWith(database.StepKindDistance, "mi")))
	assert.NoError(t, validateNewWorkoutLog(logWith(database.StepKindReps, "")))
	assert.ErrorIs(t, validateNewWorkoutLog(logWith(database.StepKindWeighted, "lbs")), ErrWorkoutLogStepInvalidUnit)
	assert.ErrorIs(t, validateNewWorkoutLog(logWith(database.StepKindWeighted, "")), ErrWorkoutLogStepInvalidUnit)
	assert.ErrorIs(t, validateNewWorkoutLog(logWith(database.StepKindReps, "kg")), ErrWorkoutLogStepInvalidUnit)
}
