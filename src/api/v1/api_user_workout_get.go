package v1

import (
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (a *APIV1) getUserWorkouts(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var out []database.TblUserWorkout

	if err := a.Db.LoadUserWorkouts(r.Context(), user.ID, &out); err != nil {

		log.Warn().Err(err).Str("user", user.Name).Msg("failed to read user workouts")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeWorkoutsLoadFailed,
			"Your workouts could not be loaded. Reload the page to try again.",
		)

		return
	}

	api.WriteJSONArr(w, out)
}
