// GET /api/exercises/{id}/history[?n=N]: the newest N workout logs (all without n) with a done step
// of the exercise, newest first, each holding only that exercise's steps.

package v1

import (
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

func (a *APIV1) getUserExerciseHistory(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	exerciseID, err := strconv.Atoi(mux.Vars(r)["id"])

	if err != nil || exerciseID <= 0 {
		api.WriteStatusProblem(
			w,
			http.StatusBadRequest,
			api.CodeExerciseNotFound,
			"This exercise could not be found. Reload the page and try again.",
		)

		return
	}

	// No n loads every log.
	n := -1

	if raw := r.URL.Query().Get("n"); raw != "" {
		n, err = strconv.Atoi(raw)

		if err != nil || n < 1 {
			api.WriteStatusProblem(
				w,
				http.StatusBadRequest,
				api.CodeExerciseHistoryRequestUnreadable,
				"The request could not be read. Reload the page and try again.",
			)

			return
		}
	}

	var out []database.WorkoutLogWithSteps

	if err := a.Db.LoadUserExerciseHistory(r.Context(), user.ID, exerciseID, n, &out); err != nil {

		log.Warn().Err(err).Str("user", user.Name).Int("exercise", exerciseID).Msg("failed to read exercise history")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeExerciseHistoryLoadFailed,
			"This exercise's history could not be loaded. Reload the page to try again.",
		)

		return
	}

	api.WriteJSONArr(w, out)
}
