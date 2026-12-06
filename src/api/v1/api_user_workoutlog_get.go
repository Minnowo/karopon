// GET /api/workoutlogs: the user's workout logs with their steps, newest first, a page at a time.

package v1

import (
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (a *APIV1) getUserWorkoutLogs(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	// No n loads every log, for clients that don't page.
	n, offset, err := parseListPage(r, -1)

	if err != nil {
		api.WriteStatusProblem(
			w,
			http.StatusBadRequest,
			api.CodeWorkoutLogsRequestUnreadable,
			"The request could not be read. Reload the page and try again.",
		)

		return
	}

	var out []database.WorkoutLogWithSteps

	if err := a.Db.LoadUserWorkoutLogsN(r.Context(), user.ID, n, offset, &out); err != nil {

		log.Warn().Err(err).Str("user", user.Name).Msg("failed to read user workout logs")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeWorkoutLogsLoadFailed,
			"Your workout history could not be loaded. Reload the page to try again.",
		)

		return
	}

	api.WriteJSONArr(w, out)
}
