// Answers for the workout log validation errors in api_user_workout.go and api_user_plan.go.

package v1

import (
	"errors"
	"karopon/src/api"
	"net/http"
)

// writeWorkoutProblem answers err, one of the workout log validation errors, as a problem. They
// come from the workout runner, not from a field, so they are plain problems.
func writeWorkoutProblem(w http.ResponseWriter, err error) {

	switch {
	case errors.Is(err, ErrWorkoutLogNoSteps):
		api.WriteStatusProblem(
			w,
			http.StatusUnprocessableEntity,
			api.CodeWorkoutLogNoSteps,
			"There is nothing to save yet. Finish at least one step first.",
		)
	case errors.Is(err, ErrWorkoutLogEmptyName),
		errors.Is(err, ErrWorkoutLogStopsBeforeStart),
		errors.Is(err, ErrWorkoutLogNegativePause),
		errors.Is(err, ErrWorkoutLogInvalidPlanPlace),
		errors.Is(err, ErrWorkoutLogStepEmptyName),
		errors.Is(err, ErrWorkoutLogStepInvalidKind),
		errors.Is(err, ErrWorkoutLogStepInvalidPosition),
		errors.Is(err, ErrWorkoutLogStepInvalidUnit),
		errors.Is(err, ErrWorkoutLogSegmentStopsBeforeStart):
		// Log times, steps and segments are produced by the runner, so a failure here means a stale page.
		api.WriteStatusProblem(
			w,
			http.StatusBadRequest,
			api.CodeWorkoutLogUnreadable,
			"The workout log could not be read. Reload the page and try again.",
		)
	default:
		// Not a validation error this function knows, so not the user's to fix. Answering with a
		// generic error, not one naming a workout log, keeps exercises and workouts from getting it.
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeInternal,
			"Something went wrong on the server. Try again.",
		)
	}
}
