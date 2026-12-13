// delete_workout_run: remove a workout run (log) from the history.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteWorkoutRunIn names the run to delete.
type DeleteWorkoutRunIn struct {
	ID int `json:"id" jsonschema:"The run's id, from list_workout_runs or summarize_workout_runs."`
}

// DeleteWorkoutRun removes a run with its steps.
var DeleteWorkoutRun = action.New(action.Spec{
	Name: string(database.PermDeleteWorkoutRun),
	Description: "Delete a workout run from the history, with every step of it. " +
		"Plan progression rules no longer count it.",
}, deleteWorkoutRun)

func deleteWorkoutRun(ctx context.Context, c action.Call, in DeleteWorkoutRunIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, runNotFound()
	}

	if err := c.Db.DeleteUserWorkoutLog(ctx, c.User.ID, in.ID); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("logID", in.ID).Msg("failed to delete workout log")

		return action.None{}, action.Internal(
			api.CodeWorkoutLogDeleteFailed,
			"The workout log could not be deleted. Try again.",
		)
	}

	return action.None{}, nil
}
