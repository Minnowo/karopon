// create_exercise: add an exercise for workouts to use.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// CreateExerciseIn is a new exercise.
type CreateExerciseIn struct {
	Name string `json:"name"           jsonschema:"The exercise's name, e.g. Back squat."`
	Note string `json:"note,omitempty" jsonschema:"Optional note, such as form cues."`
}

// CreateExercise adds an exercise and answers with it, id included.
var CreateExercise = action.New(action.Spec{
	Name:        string(database.PermCreateExercise),
	Description: "Add an exercise. Answers with the new exercise and its id, which workouts use.",
}, createExercise)

func createExercise(ctx context.Context, c action.Call, in CreateExerciseIn) (database.TblUserExercise, error) {

	ex := database.TblUserExercise{UserID: c.User.ID, Name: in.Name, Note: in.Note}

	if err := checkExercise(&ex); err != nil {
		return database.TblUserExercise{}, err
	}

	id, err := c.Db.AddUserExercise(ctx, &ex)

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to create a new exercise")

		return database.TblUserExercise{}, action.Internal(
			api.CodeExerciseSaveFailed,
			"The exercise could not be saved. Try again.",
		)
	}

	ex.ID = id

	return ex, nil
}
