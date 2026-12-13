// update_workout_run: change a saved workout run (log), such as its note or a step's numbers.

package workout

import (
	"context"
	"errors"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

// UpdateWorkoutRun saves a run's note and what was done in its steps, and answers with the run as
// stored.
var UpdateWorkoutRun = action.New(action.Spec{
	Name: string(database.PermUpdateWorkoutRun),
	Description: "Change a saved workout run's note, and the reps, weight and distance done in its steps " +
		"(by step id from list_workout_runs). Nothing else about a run can change. Answers with the run as stored.",
}, updateWorkoutRun)

func updateWorkoutRun(ctx context.Context, c action.Call, in RunUpdateIn) (database.WorkoutLogWithSteps, error) {

	if in.WorkoutLog.ID <= 0 {
		return database.WorkoutLogWithSteps{}, runNotFound()
	}

	run := database.WorkoutLogWithSteps{
		WorkoutLog: database.TblUserWorkoutLog{ID: in.WorkoutLog.ID, Note: in.WorkoutLog.Note},
		Steps:      make([]database.TblUserWorkoutStepLog, 0, len(in.Steps)),
	}

	for i, s := range in.Steps {

		if s.ID <= 0 || s.ActualReps < 0 || s.ActualWeight < 0 || s.ActualDistance < 0 {
			return database.WorkoutLogWithSteps{}, runUnreadable(fmt.Sprintf(
				"Step %d needs its id, and what was done cannot be negative.", i+1,
			))
		}

		run.Steps = append(run.Steps, database.TblUserWorkoutStepLog{
			ID: s.ID, ActualReps: s.ActualReps, ActualWeight: s.ActualWeight, ActualDistance: s.ActualDistance,
		})
	}

	run.WorkoutLog.UserID = c.User.ID

	err := c.Db.UpdateUserWorkoutLog(ctx, &run)

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		return database.WorkoutLogWithSteps{}, action.Failed(
			http.StatusConflict,
			api.CodeWorkoutLogNoLongerExists,
			"This workout log no longer exists. Reload the page and try again.",
		)
	}

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to update workout log")

		return database.WorkoutLogWithSteps{}, action.Internal(
			api.CodeWorkoutLogSaveFailed,
			"The workout log could not be saved. Try again.",
		)
	}

	var out database.WorkoutLogWithSteps

	if err := c.Db.LoadUserWorkoutLog(ctx, c.User.ID, run.WorkoutLog.ID, &out); err != nil {

		log.Warn().
			Err(err).
			Str("user", c.User.Name).
			Int("logID", in.WorkoutLog.ID).
			Msg("failed to load a saved workout log")

		return database.WorkoutLogWithSteps{}, runSavedNotLoaded()
	}

	return out, nil
}
