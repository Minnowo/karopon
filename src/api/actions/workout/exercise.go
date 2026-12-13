// Checks and answers shared by the exercise actions.

package workout

import (
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"
)

// checkExercise trims the exercise's name and refuses an empty one.
func checkExercise(ex *database.TblUserExercise) error {

	ex.Name = strings.TrimSpace(ex.Name)

	if ex.Name == "" {
		return action.Invalid(api.FieldProblem{
			Pointer: "#/name",
			Code:    api.CodeExerciseNameRequired,
			Detail:  "Enter a name for the exercise.",
		})
	}

	return nil
}

// exerciseNotFound answers an exercise id that cannot be one of the user's.
func exerciseNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeExerciseNotFound,
		"This exercise could not be found. Reload the page and try again.",
	)
}
