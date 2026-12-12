package v1

import (
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (a *APIV1) getUserPlans(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var out []database.TblUserPlan

	if err := a.Db.LoadUserPlans(r.Context(), user.ID, &out); err != nil {

		log.Warn().Err(err).Str("user", user.Name).Msg("failed to read user plans")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodePlansLoadFailed,
			"Your plans could not be loaded. Reload the page to try again.",
		)

		return
	}

	api.WriteJSONArr(w, out)
}
