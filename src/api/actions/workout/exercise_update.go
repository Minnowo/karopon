// update_exercise: rename an exercise or change its note.

package workout

import (
	"context"
	"errors"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

// UpdateExerciseIn is an exercise's new name and note.
type UpdateExerciseIn struct {
	ID   int    `json:"id"             jsonschema:"The exercise's id, from list_exercises."`
	Name string `json:"name"           jsonschema:"The exercise's new name."`
	Note string `json:"note,omitempty" jsonschema:"The exercise's new note; empty clears it."`
}

// UpdateExercise sets an exercise's name and note.
var UpdateExercise = action.New(action.Spec{
	Name:        string(database.PermUpdateExercise),
	Description: "Rename an exercise or change its note. Workouts and history keep using it by id.",
}, updateExercise)

func updateExercise(ctx context.Context, c action.Call, in UpdateExerciseIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, exerciseNotFound()
	}

	ex := database.TblUserExercise{ID: in.ID, UserID: c.User.ID, Name: in.Name, Note: in.Note}

	if err := checkExercise(&ex); err != nil {
		return action.None{}, err
	}

	err := c.Db.UpdateUserExercise(ctx, &ex)

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		return action.None{}, action.Failed(
			http.StatusConflict,
			api.CodeExerciseNoLongerExists,
			"This exercise no longer exists. Reload the page and try again.",
		)
	}

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to update exercise")

		return action.None{}, action.Internal(api.CodeExerciseSaveFailed, "The exercise could not be saved. Try again.")
	}

	return action.None{}, nil
}
