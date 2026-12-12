// Answers for the workout and plan validation errors in api_user_workout.go and api_user_plan.go.

package v1

import (
	"errors"
	"fmt"
	"karopon/src/api"
	"net/http"
)

// writeWorkoutProblem answers err, one of the workout or plan validation errors, as a
// problem. Names the user typed become field errors; the rest come from the
// workout builder or runner, not from a field, and are plain problems.
func writeWorkoutProblem(w http.ResponseWriter, err error) {

	reload := "The workout could not be read. Reload the page and try again."

	switch {
	case errors.Is(err, ErrExerciseEmptyName):
		api.WriteValidationProblem(
			w,
			[]api.FieldProblem{{
				Pointer: "#/name",
				Code:    api.CodeExerciseNameRequired,
				Detail:  "Enter a name for the exercise.",
			}},
		)
	case errors.Is(err, ErrWorkoutEmptyName):
		api.WriteValidationProblem(
			w,
			[]api.FieldProblem{{
				Pointer: "#/name",
				Code:    api.CodeWorkoutNameRequired,
				Detail:  "Enter a name for the workout.",
			}},
		)
	case errors.Is(err, ErrPlanEmptyName):
		api.WriteValidationProblem(
			w,
			[]api.FieldProblem{{
				Pointer: "#/name",
				Code:    api.CodePlanNameRequired,
				Detail:  "Enter a name for the plan.",
			}},
		)
	case errors.Is(err, ErrPlanNoSlots):
		api.WriteStatusProblem(
			w,
			http.StatusUnprocessableEntity,
			api.CodePlanEmpty,
			"This plan is empty. Add at least one workout.",
		)
	case errors.Is(err, ErrPlanStructureTooLarge):
		api.WriteStatusProblem(
			w,
			http.StatusUnprocessableEntity,
			api.CodePlanTooLarge,
			"This plan is too large to save. Remove some workouts or weeks and try again.",
		)
	case errors.Is(err, ErrPlanStructureInvalid), errors.Is(err, ErrPlanInvalidPosition):
		// Weeks, workouts, changes and positions come from the plan builder, so a bad one means a stale page.
		api.WriteStatusProblem(
			w,
			http.StatusBadRequest,
			api.CodePlanUnreadable,
			"The plan could not be read. Reload the page and try again.",
		)
	case errors.Is(err, ErrWorkoutLogNoSteps):
		api.WriteStatusProblem(
			w,
			http.StatusUnprocessableEntity,
			api.CodeWorkoutLogNoSteps,
			"There is nothing to save yet. Finish at least one step first.",
		)
	case errors.Is(err, ErrWorkoutStructureTooLarge):
		api.WriteStatusProblem(
			w,
			http.StatusUnprocessableEntity,
			api.CodeWorkoutTooLarge,
			"This workout is too large to save. Remove some steps and try again.",
		)
	case errors.Is(err, ErrWorkoutNoSets):
		api.WriteStatusProblem(
			w,
			http.StatusUnprocessableEntity,
			api.CodeWorkoutEmpty,
			"This workout is empty. Add a set with at least one step.",
		)
	case errors.Is(err, ErrWorkoutEmptySet):
		set := 0
		var setErr *WorkoutSetError
		if errors.As(err, &setErr) {
			set = setErr.Set
		}
		api.WriteStatusProblemParams(
			w,
			http.StatusUnprocessableEntity,
			api.CodeWorkoutSetEmpty,
			api.Params{"set": set},
			fmt.Sprintf("Set %d has no steps. Add a step to it or remove the set.", set),
		)
	case errors.Is(err, ErrWorkoutStructureInvalidJSON), errors.Is(err, ErrWorkoutStepInvalidUnit):
		// Units are picked from a fixed list in the builder, so a bad one means a stale page.
		api.WriteStatusProblem(w, http.StatusBadRequest, api.CodeWorkoutUnreadable, reload)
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
