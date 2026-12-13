// Tests for the workout log checks: every step's unit must suit its kind.

package v1

import (
	"karopon/src/database"
	"testing"

	"github.com/stretchr/testify/assert"
)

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
