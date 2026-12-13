// What the saved food actions take, and the checks a saved food must pass.

package food

import (
	"errors"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

// FoodIn is a saved food: its macros for one portion of Portion units.
type FoodIn struct {
	Name    string  `json:"name"              jsonschema:"The food's name, e.g. Oats."`
	Unit    string  `json:"unit"              jsonschema:"What the portion is measured in, e.g. g, ml or slice."`
	Portion float64 `json:"portion"           jsonschema:"The portion the macros are for, in unit, e.g. 100."`
	Protein float64 `json:"protein,omitempty" jsonschema:"Grams of protein in the portion."`
	Carb    float64 `json:"carb,omitempty"    jsonschema:"Grams of carbohydrate in the portion."`
	Fibre   float64 `json:"fibre,omitempty"   jsonschema:"Grams of fibre in the portion."`
	Fat     float64 `json:"fat,omitempty"     jsonschema:"Grams of fat in the portion."`
	Note    string  `json:"note,omitempty"    jsonschema:"Free text about the food, such as its brand. Empty clears it."`
}

// buildFood checks a food a client sent and makes the row to store, scaled to a portion of 1.
// Every field problem is reported at once.
func buildFood(userID int, id int, in FoodIn) (database.TblUserFood, error) {

	food := database.TblUserFood{
		ID:      id,
		UserID:  userID,
		Name:    strings.TrimSpace(in.Name),
		Unit:    strings.TrimSpace(in.Unit),
		Note:    strings.TrimSpace(in.Note),
		Portion: in.Portion,
		Protein: in.Protein,
		Carb:    in.Carb,
		Fibre:   in.Fibre,
		Fat:     in.Fat,
	}

	var errs []api.FieldProblem

	if food.Name == "" {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/name", Code: api.CodeFoodNameRequired, Detail: "Enter a name for the food.",
		})
	}

	if food.Unit == "" {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/unit", Code: api.CodeFoodUnitRequired, Detail: "Enter a unit, such as g or cups.",
		})
	}

	if food.Portion <= 0 {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/portion", Code: api.CodeFoodPortionNotPositive, Detail: "Portion must be more than 0.",
		})
	}

	if len(errs) > 0 {
		return food, action.Invalid(errs...)
	}

	food.Scale()

	return food, nil
}

// foodSaveError answers a failed save: a food the user already has by name and unit, or a failure.
func foodSaveError(c action.Call, food database.TblUserFood, err error) error {

	if errors.Is(err, database.ErrAlreadyExists) {
		return action.Exists(api.FieldProblem{
			Pointer: "#/name",
			Code:    api.CodeFoodAlreadyExists,
			Params:  api.Params{"name": food.Name, "unit": food.Unit},
			Detail: fmt.Sprintf(
				"You already have %s measured in %s. Change the name or the unit.",
				food.Name,
				food.Unit,
			),
		})
	}

	log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to save a food")

	return action.Internal(api.CodeFoodSaveFailed, "The food could not be saved. Try again.")
}

// foodNotFound answers a food id that cannot be one of the user's.
func foodNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeFoodNotFound,
		"This food could not be found. Reload the page and try again.",
	)
}
