// get_exercise_history: every run that has an exercise, with all of its steps, newest first.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

// ExerciseHistoryIn names the exercise and how many of its latest runs to give.
type ExerciseHistoryIn struct {
	ID int `json:"id"          jsonschema:"The exercise's id, from list_exercises."`
	N  int `json:"n,omitempty" jsonschema:"How many of the latest runs to give; leave out for all of them."`
}

// GetExerciseHistory lists the runs that have an exercise, newest first.
var GetExerciseHistory = action.NewWithHTTP(action.Spec{
	Name: string(database.PermGetExerciseHistory),
	Description: "List the runs that have one exercise, newest first, each with all of its steps as logged. " +
		"summarize_exercise_history is shorter, with the heaviest set and estimated one rep max.",
}, exerciseHistoryHTTP, getExerciseHistory)

func getExerciseHistory(
	ctx context.Context,
	c action.Call,
	in ExerciseHistoryIn,
) ([]database.WorkoutLogWithSteps, error) {

	if in.ID <= 0 {
		return nil, exerciseNotFound()
	}

	if in.N < 0 {
		return nil, historyRequestUnreadable()
	}

	// The database reads a negative count as no limit.
	n := in.N
	if n == 0 {
		n = -1
	}

	out := []database.WorkoutLogWithSteps{}

	if err := c.Db.LoadUserExerciseHistory(ctx, c.User.ID, in.ID, n, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("exerciseID", in.ID).Msg("failed to read exercise history")

		return nil, action.Internal(
			api.CodeExerciseHistoryLoadFailed,
			"This exercise's history could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.WorkoutLogWithSteps{}
	}

	return out, nil
}

// exerciseHistoryHTTP reads the exercise id from the path and ?n=, which must be at least 1 if given.
func exerciseHistoryHTTP(r *http.Request) (ExerciseHistoryIn, error) {

	var in ExerciseHistoryIn

	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || id <= 0 {
		return in, exerciseNotFound()
	}

	in.ID = id

	if raw := r.URL.Query().Get("n"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return in, historyRequestUnreadable()
		}
		in.N = n
	}

	return in, nil
}

// historyRequestUnreadable answers a count that cannot be read.
func historyRequestUnreadable() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeExerciseHistoryRequestUnreadable,
		"The request could not be read. Reload the page and try again.",
	)
}
