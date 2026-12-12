// Every workout validation error is answered as a problem the user can act
// on: names as field errors, everything else as a plain problem.

package v1

import (
	"errors"
	"karopon/src/api"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWriteWorkoutProblem(t *testing.T) {

	cases := []struct {
		err     error
		status  int
		pointer string
	}{
		{ErrExerciseEmptyName, http.StatusUnprocessableEntity, "#/name"},
		{ErrWorkoutEmptyName, http.StatusUnprocessableEntity, "#/name"},
		{ErrWorkoutLogNoSteps, http.StatusUnprocessableEntity, ""},
		{ErrWorkoutStructureTooLarge, http.StatusUnprocessableEntity, ""},
		{ErrWorkoutStructureInvalidJSON, http.StatusBadRequest, ""},
		{ErrWorkoutStepInvalidUnit, http.StatusBadRequest, ""},
		{ErrWorkoutNoSets, http.StatusUnprocessableEntity, ""},
		{&WorkoutSetError{Set: 2, Err: ErrWorkoutEmptySet}, http.StatusUnprocessableEntity, ""},
		{ErrWorkoutLogEmptyName, http.StatusBadRequest, ""},
		{ErrWorkoutLogStopsBeforeStart, http.StatusBadRequest, ""},
		{ErrWorkoutLogNegativePause, http.StatusBadRequest, ""},
		{ErrWorkoutLogStepEmptyName, http.StatusBadRequest, ""},
		{ErrWorkoutLogStepInvalidKind, http.StatusBadRequest, ""},
		{ErrWorkoutLogStepInvalidPosition, http.StatusBadRequest, ""},
		{ErrWorkoutLogStepInvalidUnit, http.StatusBadRequest, ""},
		{ErrWorkoutLogSegmentStopsBeforeStart, http.StatusBadRequest, ""},
		{ErrWorkoutLogInvalidPlanPlace, http.StatusBadRequest, ""},
		{ErrPlanEmptyName, http.StatusUnprocessableEntity, "#/name"},
		{ErrPlanNoSlots, http.StatusUnprocessableEntity, ""},
		{ErrPlanStructureTooLarge, http.StatusUnprocessableEntity, ""},
		{ErrPlanStructureInvalid, http.StatusBadRequest, ""},
		{ErrPlanInvalidPosition, http.StatusBadRequest, ""},
	}

	for _, c := range cases {
		t.Run(c.err.Error(), func(t *testing.T) {

			rr := httptest.NewRecorder()
			writeWorkoutProblem(rr, c.err)

			assert.Equal(t, c.status, rr.Code)
			p := decodeProblem(t, rr)
			assert.NotEmpty(t, p.Detail)
			assert.NotContains(t, p.Detail, c.err.Error(), "internal error text must not reach the user")

			if c.pointer == "" {
				assert.Empty(t, p.Errors)
				return
			}

			assert.Equal(t, api.ProblemTypeValidation, p.Type)
			if assert.Len(t, p.Errors, 1) {
				assert.Equal(t, c.pointer, p.Errors[0].Pointer)
			}
		})
	}
}

func TestWorkoutEmptySetProblemNamesTheSet(t *testing.T) {

	rr := httptest.NewRecorder()
	writeWorkoutProblem(rr, &WorkoutSetError{Set: 2, Err: ErrWorkoutEmptySet})

	p := decodeProblem(t, rr)
	assert.Contains(t, p.Detail, "Set 2")
	assert.Equal(t, api.CodeWorkoutSetEmpty, p.Code)
	assert.EqualValues(t, 2, p.Params["set"])
}

// errUnknownWorkoutProblem stands for an error writeWorkoutProblem has no case for.
var errUnknownWorkoutProblem = errors.New("unknown workout problem")

func TestWriteWorkoutProblemCodes(t *testing.T) {

	cases := []struct {
		err  error
		code api.ErrorCode
	}{
		{ErrWorkoutLogNoSteps, api.CodeWorkoutLogNoSteps},
		{ErrWorkoutStructureTooLarge, api.CodeWorkoutTooLarge},
		{ErrWorkoutNoSets, api.CodeWorkoutEmpty},
		{ErrWorkoutStructureInvalidJSON, api.CodeWorkoutUnreadable},
		{ErrWorkoutStepInvalidUnit, api.CodeWorkoutUnreadable},
		{ErrWorkoutLogEmptyName, api.CodeWorkoutLogUnreadable},
		{ErrWorkoutLogStopsBeforeStart, api.CodeWorkoutLogUnreadable},
		{ErrWorkoutLogNegativePause, api.CodeWorkoutLogUnreadable},
		{ErrWorkoutLogStepEmptyName, api.CodeWorkoutLogUnreadable},
		{ErrWorkoutLogStepInvalidKind, api.CodeWorkoutLogUnreadable},
		{ErrWorkoutLogStepInvalidPosition, api.CodeWorkoutLogUnreadable},
		{ErrWorkoutLogStepInvalidUnit, api.CodeWorkoutLogUnreadable},
		{ErrWorkoutLogSegmentStopsBeforeStart, api.CodeWorkoutLogUnreadable},
		{ErrWorkoutLogInvalidPlanPlace, api.CodeWorkoutLogUnreadable},
		{ErrPlanNoSlots, api.CodePlanEmpty},
		{ErrPlanStructureTooLarge, api.CodePlanTooLarge},
		{ErrPlanStructureInvalid, api.CodePlanUnreadable},
		{ErrPlanInvalidPosition, api.CodePlanUnreadable},
		{errUnknownWorkoutProblem, api.CodeInternal},
	}

	for _, c := range cases {
		t.Run(c.err.Error(), func(t *testing.T) {

			rr := httptest.NewRecorder()
			writeWorkoutProblem(rr, c.err)

			assert.Equal(t, c.code, decodeProblem(t, rr).Code)
		})
	}
}

func TestWorkoutNameProblemsCarryCodes(t *testing.T) {

	rr := httptest.NewRecorder()
	writeWorkoutProblem(rr, ErrExerciseEmptyName)
	assert.Equal(t, []api.ErrorCode{api.CodeExerciseNameRequired}, problemCodes(t, rr))

	rr = httptest.NewRecorder()
	writeWorkoutProblem(rr, ErrWorkoutEmptyName)
	assert.Equal(t, []api.ErrorCode{api.CodeWorkoutNameRequired}, problemCodes(t, rr))

	rr = httptest.NewRecorder()
	writeWorkoutProblem(rr, ErrPlanEmptyName)
	assert.Equal(t, []api.ErrorCode{api.CodePlanNameRequired}, problemCodes(t, rr))
}
