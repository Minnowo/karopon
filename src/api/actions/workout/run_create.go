// create_workout_run: save a workout run (log), as the workout runner does when a run ends.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// CreateWorkoutRun saves a run and answers with it as stored. A run done as part of a plan moves
// the plan on.
var CreateWorkoutRun = action.New(action.Spec{
	Name: string(database.PermCreateWorkoutRun),
	Description: "Save a workout run in the shape the workout runner writes: every step with its set, round, " +
		"targets, what was done and times in Unix milliseconds. log_workout_run is simpler for logging a " +
		"workout after the fact. A run with a plan_id moves that plan on.",
}, createWorkoutRun)

func createWorkoutRun(
	ctx context.Context,
	c action.Call,
	in RunIn,
) (database.WorkoutLogWithSteps, error) {

	run, err := newRun(in)
	if err != nil {
		return database.WorkoutLogWithSteps{}, err
	}

	run.WorkoutLog.UserID = c.User.ID

	id, err := c.Db.AddUserWorkoutLog(ctx, &run)

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to create a new workout log")

		return database.WorkoutLogWithSteps{}, action.Internal(
			api.CodeWorkoutLogSaveFailed,
			"The workout log could not be saved. Try again.",
		)
	}

	var out database.WorkoutLogWithSteps

	if err := c.Db.LoadUserWorkoutLog(ctx, c.User.ID, id, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("logID", id).Msg("failed to load a saved workout log")

		return database.WorkoutLogWithSteps{}, runSavedNotLoaded()
	}

	return out, nil
}
