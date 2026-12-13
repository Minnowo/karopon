package v1

import (
	"errors"
	"karopon/src/database"
	"strings"
)

var (
	ErrWorkoutLogEmptyName               = errors.New("workout log cannot have an empty name")
	ErrWorkoutLogStopsBeforeStart        = errors.New("workout log stops before it starts")
	ErrWorkoutLogNegativePause           = errors.New("workout log paused time cannot be negative")
	ErrWorkoutLogNoSteps                 = errors.New("workout log must have at least one step")
	ErrWorkoutLogStepEmptyName           = errors.New("workout log step cannot have an empty name")
	ErrWorkoutLogStepInvalidKind         = errors.New("workout log step has an invalid kind")
	ErrWorkoutLogStepInvalidPosition     = errors.New("workout log step set, round, and step must be >= 1")
	ErrWorkoutLogStepInvalidUnit         = errors.New("workout log step has a unit its kind cannot use")
	ErrWorkoutLogSegmentStopsBeforeStart = errors.New("workout log step segment stops before it starts")
	ErrWorkoutLogInvalidPlanPlace        = errors.New("workout log plan week and slot must be >= 1 with a plan")
)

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
