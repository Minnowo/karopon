// list_exercises: the user's exercises, which workouts, plans and runs refer to by id.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListExercises lists the user's exercises.
var ListExercises = action.New(action.Spec{
	Name:        string(database.PermListExercises),
	Description: "List the user's exercises with their ids. Workouts, plans and runs name exercises by these ids.",
}, listExercises)

func listExercises(ctx context.Context, c action.Call, _ struct{}) ([]database.TblUserExercise, error) {

	out := []database.TblUserExercise{}

	if err := c.Db.LoadUserExercises(ctx, c.User.ID, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user exercises")

		return nil, action.Internal(
			api.CodeExercisesLoadFailed,
			"Your exercises could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.TblUserExercise{}
	}

	return out, nil
}
