// delete_workout: remove a saved workout.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteWorkoutIn names the workout to delete.
type DeleteWorkoutIn struct {
	ID int `json:"id" jsonschema:"The workout's id, from list_workouts."`
}

// DeleteWorkout removes a workout. Runs of it stay in the history.
var DeleteWorkout = action.New(action.Spec{
	Name: string(database.PermDeleteWorkout),
	Description: "Delete a saved workout. Runs of it stay in the history. Plans that use it keep a slot for " +
		"the missing workout, so check list_plans first.",
}, deleteWorkout)

func deleteWorkout(ctx context.Context, c action.Call, in DeleteWorkoutIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, workoutNotFound()
	}

	if err := c.Db.DeleteUserWorkout(ctx, c.User.ID, in.ID); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("workoutID", in.ID).Msg("failed to delete workout")

		return action.None{}, action.Internal(
			api.CodeWorkoutDeleteFailed,
			"The workout could not be deleted. Try again.",
		)
	}

	return action.None{}, nil
}
