package v1

import (
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (a *APIV1) addUserPlan(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var req database.TblUserPlan

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

		log.Debug().Err(err).Msg("invalid json")
		api.WriteUnreadableProblem(w)

		return
	}

	if err := validatePlan(&req); err != nil {
		writeWorkoutProblem(w, err)
		return
	}

	req.UserID = user.ID

	id, err := a.Db.AddUserPlan(r.Context(), &req)

	if err != nil {

		log.Warn().Err(err).Str("user", user.Name).Msg("failed to create a new plan")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodePlanSaveFailed,
			"The plan could not be saved. Try again.",
		)

		return
	}

	req.ID = id
	req.Week = 1
	req.Slot = 1

	api.WriteJSONObj(w, req)
}
