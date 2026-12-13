// list_workouts: the user's saved workouts with their sets and steps.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListWorkouts lists the user's workouts.
var ListWorkouts = action.New(action.Spec{
	Name: string(database.PermListWorkouts),
	Description: "List the user's saved workouts with ids, sets and each step's exercise id and target. " +
		"This is the shape create_workout and update_workout take, so a workout can be read, changed and sent back.",
}, listWorkouts)

func listWorkouts(ctx context.Context, c action.Call, _ struct{}) ([]Workout, error) {

	var rows []database.TblUserWorkout

	if err := c.Db.LoadUserWorkouts(ctx, c.User.ID, &rows); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user workouts")

		return nil, action.Internal(
			api.CodeWorkoutsLoadFailed,
			"Your workouts could not be loaded. Reload the page to try again.",
		)
	}

	out := make([]Workout, 0, len(rows))
	for _, row := range rows {
		out = append(out, toWorkout(row))
	}

	return out, nil
}
