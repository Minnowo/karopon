// delete_exercise: remove an exercise.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteExerciseIn names the exercise to delete.
type DeleteExerciseIn struct {
	ID int `json:"id" jsonschema:"The exercise's id, from list_exercises."`
}

// DeleteExercise removes an exercise. Past sets of it stay in the history without it.
var DeleteExercise = action.New(action.Spec{
	Name: string(database.PermDeleteExercise),
	Description: "Delete an exercise. Past sets of it stay in the history but lose their exercise; " +
		"workouts that use it keep a step with no exercise. Check which workouts use it first.",
}, deleteExercise)

func deleteExercise(ctx context.Context, c action.Call, in DeleteExerciseIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, exerciseNotFound()
	}

	if err := c.Db.DeleteUserExercise(ctx, c.User.ID, in.ID); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("exerciseID", in.ID).Msg("failed to delete exercise")

		return action.None{}, action.Internal(
			api.CodeExerciseDeleteFailed,
			"The exercise could not be deleted. Try again.",
		)
	}

	return action.None{}, nil
}
