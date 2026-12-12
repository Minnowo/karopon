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

// planPositionRequest moves a plan to its next workout, for skipping one or going back.
type planPositionRequest struct {
	ID   int `json:"id"`
	Week int `json:"week"`
	Slot int `json:"slot"`
}

func (a *APIV1) setUserPlanPosition(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var req planPositionRequest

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

	if req.Week < 1 || req.Slot < 1 {
		writeWorkoutProblem(w, ErrPlanInvalidPosition)
		return
	}

	err := a.Db.SetUserPlanPosition(r.Context(), user.ID, req.ID, req.Week, req.Slot)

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

		log.Warn().Err(err).Str("user", user.Name).Int("planID", req.ID).Msg("failed to move plan")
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
