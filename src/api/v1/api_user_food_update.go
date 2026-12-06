package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

func (a *APIV1) updateUserFood(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var food database.TblUserFood

	err := json.NewDecoder(r.Body).Decode(&food)

	if err != nil {

		log.Debug().Err(err).Msg("invalid json")
		api.WriteUnreadableProblem(w)

		return
	}

	food.Name = strings.TrimSpace(food.Name)
	food.Unit = strings.TrimSpace(food.Unit)

	if food.ID <= 0 {
		api.WriteStatusProblem(
			w,
			http.StatusBadRequest,
			api.CodeFoodNotFound,
			"This food could not be found. Reload the page and try again.",
		)

		return
	}

	var errs []api.FieldProblem

	if len(food.Name) == 0 {
		errs = append(
			errs,
			api.FieldProblem{Pointer: "#/name", Code: api.CodeFoodNameRequired, Detail: "Enter a name for the food."},
		)
	}

	if len(food.Unit) == 0 {
		errs = append(
			errs,
			api.FieldProblem{
				Pointer: "#/unit",
				Code:    api.CodeFoodUnitRequired,
				Detail:  "Enter a unit, such as g or cups.",
			},
		)
	}

	if food.Portion <= 0 {
		errs = append(
			errs,
			api.FieldProblem{
				Pointer: "#/portion",
				Code:    api.CodeFoodPortionNotPositive,
				Detail:  "Portion must be more than 0.",
			},
		)
	}

	if len(errs) > 0 {
		api.WriteValidationProblem(w, errs)
		return
	}

	food.UserID = user.ID
	food.Scale()

	err = a.Db.UpdateUserFood(r.Context(), &food)

	if errors.Is(err, database.ErrAlreadyExists) {
		api.WriteAlreadyExistsProblem(w, api.FieldProblem{
			Pointer: "#/name",
			Code:    api.CodeFoodAlreadyExists,
			Params:  api.Params{"name": food.Name, "unit": food.Unit},
			Detail: fmt.Sprintf(
				"You already have %s measured in %s. Change the name or the unit.",
				food.Name,
				food.Unit,
			),
		})

		return
	}

	if err != nil {

		log.Warn().Err(err).Str("user", user.Name).Msg("failed to read user food log")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeFoodSaveFailed,
			"The food could not be saved. Try again.",
		)

		return
	}

	w.WriteHeader(http.StatusOK)
}
