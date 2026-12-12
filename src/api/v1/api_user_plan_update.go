package v1

import (
	"encoding/json"
	"errors"
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (a *APIV1) updateUserPlan(w http.ResponseWriter, r *http.Request) {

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

	if req.ID <= 0 {
		api.WriteStatusProblem(
			w,
			http.StatusBadRequest,
			api.CodePlanNotFound,
			"This plan could not be found. Reload the page and try again.",
		)

		return
	}

	if err := validatePlan(&req); err != nil {
		writeWorkoutProblem(w, err)
		return
	}

	req.UserID = user.ID

	err := a.Db.UpdateUserPlan(r.Context(), &req)

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		api.WriteStatusProblem(
			w,
			http.StatusConflict,
			api.CodePlanNoLongerExists,
			"This plan no longer exists. Reload the page and try again.",
		)

		return
	}

	if err != nil {

		log.Warn().Err(err).Str("user", user.Name).Msg("failed to update plan")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodePlanSaveFailed,
			"The plan could not be saved. Try again.",
		)

		return
	}

	w.WriteHeader(http.StatusOK)
}
