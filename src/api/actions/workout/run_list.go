// list_workout_runs: the user's workout runs (logs) with every step, newest first, a page at a time.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strconv"

	"github.com/rs/zerolog/log"
)

// ListWorkoutRunsIn is a page of runs.
type ListWorkoutRunsIn struct {
	N      int `json:"n,omitempty"      jsonschema:"How many runs to give; leave out for all of them."`
	Offset int `json:"offset,omitempty" jsonschema:"How many of the newest runs to skip."`
}

// ListWorkoutRuns lists the user's runs, newest first.
var ListWorkoutRuns = action.NewWithHTTP(action.Spec{
	Name: string(database.PermListWorkoutRuns),
	Description: "List the user's workout runs (logs), newest first, with every step as logged: targets, " +
		"what was done, times in Unix milliseconds. Large; summarize_workout_runs is shorter for reading.",
}, listWorkoutRunsHTTP, listWorkoutRuns)

func listWorkoutRuns(ctx context.Context, c action.Call, in ListWorkoutRunsIn) ([]database.WorkoutLogWithSteps, error) {

	if in.Offset < 0 {
		return nil, runsRequestUnreadable()
	}

	// The database reads a negative count as no limit.
	n := in.N
	if n <= 0 {
		n = -1
	}

	out := []database.WorkoutLogWithSteps{}

	if err := c.Db.LoadUserWorkoutLogsN(ctx, c.User.ID, n, in.Offset, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user workout logs")

		return nil, action.Internal(
			api.CodeWorkoutLogsLoadFailed,
			"Your workout history could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.WorkoutLogWithSteps{}
	}

	return out, nil
}

// listWorkoutRunsHTTP reads ?n= and ?offset=. A negative n, like none, means every run.
func listWorkoutRunsHTTP(r *http.Request) (ListWorkoutRunsIn, error) {

	var in ListWorkoutRunsIn
	query := r.URL.Query()

	if raw := query.Get("n"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return in, runsRequestUnreadable()
		}
		in.N = n
	}

	if raw := query.Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil || offset < 0 {
			return in, runsRequestUnreadable()
		}
		in.Offset = offset
	}

	return in, nil
}

// runsRequestUnreadable answers paging values that cannot be read.
func runsRequestUnreadable() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeWorkoutLogsRequestUnreadable,
		"The request could not be read. Reload the page and try again.",
	)
}
