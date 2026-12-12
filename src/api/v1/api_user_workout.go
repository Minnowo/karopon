package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"karopon/src/database"
	"strings"
)

var (
	ErrExerciseEmptyName                 = errors.New("exercise cannot have an empty name")
	ErrWorkoutEmptyName                  = errors.New("workout cannot have an empty name")
	ErrWorkoutStructureTooLarge          = errors.New("workout structure is too large")
	ErrWorkoutStructureInvalidJSON       = errors.New("workout structure must be valid JSON")
	ErrWorkoutNoSets                     = errors.New("workout must have at least one set")
	ErrWorkoutEmptySet                   = errors.New("workout set must have at least one step")
	ErrWorkoutStepInvalidUnit            = errors.New("workout step has a unit its kind cannot use")
	ErrWorkoutLogEmptyName               = errors.New("workout log cannot have an empty name")
	ErrWorkoutLogStopsBeforeStart        = errors.New("workout log stops before it starts")
	ErrWorkoutLogNegativePause           = errors.New("workout log paused time cannot be negative")
	ErrWorkoutLogNoSteps                 = errors.New("workout log must have at least one step")
	ErrWorkoutLogStepEmptyName           = errors.New("workout log step cannot have an empty name")
	ErrWorkoutLogStepInvalidKind         = errors.New("workout log step has an invalid kind")
	ErrWorkoutLogStepInvalidPosition     = errors.New("workout log step set, round, and step must be >= 1")
	ErrWorkoutLogStepInvalidUnit         = errors.New("workout log step has a unit its kind cannot use")
	ErrWorkoutLogSegmentStopsBeforeStart = errors.New("workout log step segment stops before it starts")
)

// WorkoutSetError reports a problem with one set of a workout's structure.
// Set is the set's number as the user sees it, starting at 1; Err is the
// cause (for example ErrWorkoutEmptySet), reachable with errors.Is.
type WorkoutSetError struct {
	Set int
	Err error
}

// Error implements error.
func (e *WorkoutSetError) Error() string {
	return fmt.Sprintf("set %d: %v", e.Set, e.Err)
}

// Unwrap returns the cause, so errors.Is sees through the set error.
func (e *WorkoutSetError) Unwrap() error {
	return e.Err
}

// workoutStructureChecked is the part of a workout's structure blob the server
// checks: its sets, the steps in each, and each step's kind and unit. The rest
// belongs to the UI.
type workoutStructureChecked struct {
	Sets []struct {
		Steps []struct {
			Kind database.StepKind    `json:"kind"`
			Unit database.WorkoutUnit `json:"unit"`
		} `json:"steps"`
	} `json:"sets"`
}

// maxWorkoutStructureLen caps the size of a workout's structure blob.
const maxWorkoutStructureLen = 256 * 1024

func validateExercise(e *database.TblUserExercise) error {

	e.Name = strings.TrimSpace(e.Name)

	if e.Name == "" {
		return ErrExerciseEmptyName
	}

	return nil
}

func validateWorkout(w *database.TblUserWorkout) error {

	w.Name = strings.TrimSpace(w.Name)

	if w.Name == "" {
		return ErrWorkoutEmptyName
	}

	if len(w.Structure) > maxWorkoutStructureLen {
		return ErrWorkoutStructureTooLarge
	}

	// An empty workout has nothing to run, so it needs a set with a step.
	if w.Structure == "" {
		return ErrWorkoutNoSets
	}

	var checked workoutStructureChecked

	if err := json.Unmarshal([]byte(w.Structure), &checked); err != nil {
		return ErrWorkoutStructureInvalidJSON
	}

	if len(checked.Sets) == 0 {
		return ErrWorkoutNoSets
	}

	for i, set := range checked.Sets {

		if len(set.Steps) == 0 {
			return &WorkoutSetError{Set: i + 1, Err: ErrWorkoutEmptySet}
		}

		for _, step := range set.Steps {
			if !step.Unit.ValidFor(step.Kind) {
				return ErrWorkoutStepInvalidUnit
			}
		}
	}

	return nil
}

func validateNewWorkoutLog(l *database.NewWorkoutLog) error {

	l.WorkoutLog.Name = strings.TrimSpace(l.WorkoutLog.Name)

	if l.WorkoutLog.Name == "" {
		return ErrWorkoutLogEmptyName
	}

	if l.WorkoutLog.StopTime.Time().Before(l.WorkoutLog.StartTime.Time()) {
		return ErrWorkoutLogStopsBeforeStart
	}

	if l.WorkoutLog.PausedMs < 0 {
		return ErrWorkoutLogNegativePause
	}

	if l.WorkoutLog.PlanID != nil && (l.WorkoutLog.PlanWeek < 1 || l.WorkoutLog.PlanSlot < 1) {
		return ErrWorkoutLogInvalidPlanPlace
	}

	if len(l.Steps) == 0 {
		return ErrWorkoutLogNoSteps
	}

	for i := range l.Steps {

		s := &l.Steps[i]
		s.Step.Name = strings.TrimSpace(s.Step.Name)

		if s.Step.Name == "" {
			return ErrWorkoutLogStepEmptyName
		}

		if !s.Step.Kind.Valid() {
			return ErrWorkoutLogStepInvalidKind
		}

		if s.Step.SetNumber < 1 || s.Step.Round < 1 || s.Step.Step < 1 {
			return ErrWorkoutLogStepInvalidPosition
		}

		if !database.WorkoutUnit(s.Step.Unit).ValidFor(s.Step.Kind) {
			return ErrWorkoutLogStepInvalidUnit
		}

		for _, seg := range s.Segments {
			if seg.StopTime.Time().Before(seg.StartTime.Time()) {
				return ErrWorkoutLogSegmentStopsBeforeStart
			}
		}
	}

	return nil
}
