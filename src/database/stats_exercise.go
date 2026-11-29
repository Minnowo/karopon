// Exercise stats: what a workout chart can measure for each exercise, shared by every backend.

package database

import "errors"

var ErrInvalidExerciseMeasure = errors.New("invalid exercise measure")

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
// Returns ErrInvalidExerciseMeasure for an unknown measure.
func ExerciseMeasureSQL(m ExerciseMeasure) (string, []StepKind, error) {
	switch m {
	case ExerciseMeasureTime:
		return "s.ACTUAL_SECONDS", []StepKind{StepKindTimed, StepKindReps, StepKindWeighted, StepKindDistance}, nil
	case ExerciseMeasureReps:
		return "s.ACTUAL_REPS", []StepKind{StepKindReps, StepKindWeighted}, nil
	case ExerciseMeasureWeight:
		return "s.ACTUAL_WEIGHT", []StepKind{StepKindWeighted}, nil
	case ExerciseMeasureVolume:
		return "s.ACTUAL_REPS * s.ACTUAL_WEIGHT", []StepKind{StepKindWeighted}, nil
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
