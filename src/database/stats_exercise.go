// Exercise stats: what a workout chart can measure for each exercise, shared by every backend.

package database

import "errors"

var (
	ErrInvalidExerciseMeasure = errors.New("invalid exercise measure")
	ErrInvalidWeightUnit      = errors.New("invalid weight unit")
)

// ExerciseMeasure is what an exercise chart shows for each step of a saved workout run.
type ExerciseMeasure string

const (
	// ExerciseMeasureTime is the seconds spent on the step.
	ExerciseMeasureTime ExerciseMeasure = "TIME"
	// ExerciseMeasureReps is the reps done, on reps and weighted steps.
	ExerciseMeasureReps ExerciseMeasure = "REPS"
	// ExerciseMeasureWeight is the weight used, on weighted steps.
	ExerciseMeasureWeight ExerciseMeasure = "WEIGHT"
	// ExerciseMeasureVolume is reps times weight, on weighted steps.
	ExerciseMeasureVolume ExerciseMeasure = "VOLUME"
)

func (m ExerciseMeasure) IsValid() bool {
	switch m {
	case ExerciseMeasureTime, ExerciseMeasureReps, ExerciseMeasureWeight, ExerciseMeasureVolume:
		return true
	default:
		return false
	}
}

// ExerciseMeasureSQL returns the SQL expression for the measure's value of a step, with the
// step table aliased as s, and the step kinds it applies to. Steps of other kinds are left out.
// Weights are converted to weightUnit, so sets logged in kg and lb add up.
// Returns ErrInvalidExerciseMeasure for an unknown measure, ErrInvalidWeightUnit for a weightUnit
// that is not a weight unit.
func ExerciseMeasureSQL(m ExerciseMeasure, weightUnit WorkoutUnit) (string, []StepKind, error) {

	// The step's weight in weightUnit. A step in another unit, or none, is taken as is.
	var weightSQL string

	switch weightUnit {
	case WorkoutUnitKg:
		weightSQL = "(CASE WHEN s.UNIT = 'lb' THEN s.ACTUAL_WEIGHT * 0.45359237 ELSE s.ACTUAL_WEIGHT END)"
	case WorkoutUnitLb:
		weightSQL = "(CASE WHEN s.UNIT = 'kg' THEN s.ACTUAL_WEIGHT / 0.45359237 ELSE s.ACTUAL_WEIGHT END)"
	case WorkoutUnitM, WorkoutUnitKm, WorkoutUnitMi, WorkoutUnitYd:
		return "", nil, ErrInvalidWeightUnit
	default:
		return "", nil, ErrInvalidWeightUnit
	}

	switch m {
	case ExerciseMeasureTime:
		return "s.ACTUAL_SECONDS", []StepKind{StepKindTimed, StepKindReps, StepKindWeighted, StepKindDistance}, nil
	case ExerciseMeasureReps:
		return "s.ACTUAL_REPS", []StepKind{StepKindReps, StepKindWeighted}, nil
	case ExerciseMeasureWeight:
		return weightSQL, []StepKind{StepKindWeighted}, nil
	case ExerciseMeasureVolume:
		return "s.ACTUAL_REPS * " + weightSQL, []StepKind{StepKindWeighted}, nil
	default:
		return "", nil, ErrInvalidExerciseMeasure
	}
}

// ExercisePoint is one exercise's aggregated value in one time bucket.
type ExercisePoint struct {
	ExerciseID int        `db:"exercise_id" json:"exercise_id"`
	Bucket     TimeMillis `db:"bucket"      json:"bucket"`
	Value      float64    `db:"value"       json:"value"`
}
