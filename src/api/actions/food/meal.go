// What the logged event (meal) actions take, and the checks a logged event must pass. A logged
// event is an event name, such as lunch, with the foods eaten and optional blood sugar and insulin.

package food

import (
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"
)

// foodNotSavedDetail is the message for a food row that names no saved food: a logged event only
// uses foods saved first.
const foodNotSavedDetail = "Pick a saved food from the list. To use a new food, add it on the Foods page first."

// FoodLogIn is one food of a logged event: a saved food, by name and unit, and what the amount
// eaten holds.
type FoodLogIn struct {
	Name    string  `json:"name"              jsonschema:"A saved food's name, from list_foods."`
	Unit    string  `json:"unit"              jsonschema:"That saved food's unit."`
	Portion float64 `json:"portion"           jsonschema:"How much was eaten, in unit."`
	Protein float64 `json:"protein,omitempty" jsonschema:"Grams of protein in that amount."`
	Carb    float64 `json:"carb,omitempty"    jsonschema:"Grams of carbohydrate in that amount."`
	Fibre   float64 `json:"fibre,omitempty"   jsonschema:"Grams of fibre in that amount."`
	Fat     float64 `json:"fat,omitempty"     jsonschema:"Grams of fat in that amount."`
}

// InsulinIn is the blood sugar and insulin of a logged event, all optional.
type InsulinIn struct {
	BloodGlucose             float64 `json:"blood_glucose,omitempty"              jsonschema:"Blood glucose before."`
	BloodGlucoseTarget       float64 `json:"blood_glucose_target,omitempty"`
	InsulinSensitivityFactor float64 `json:"insulin_sensitivity_factor,omitempty"`
	InsulinToCarbRatio       float64 `json:"insulin_to_carb_ratio,omitempty"`
	RecommendedInsulinAmount float64 `json:"recommended_insulin_amount,omitempty"`
	ActualInsulinTaken       float64 `json:"actual_insulin_taken,omitempty"       jsonschema:"Insulin units taken."`
}

// foodRows checks a logged event's foods and makes the rows to store, trimming names and units.
// pointer is where the list is in the request, for field problems such as "#/foods/2/name".
func foodRows(in []FoodLogIn, pointer string) ([]database.TblUserFoodLog, []api.FieldProblem) {

	rows := make([]database.TblUserFoodLog, 0, len(in))
	var errs []api.FieldProblem

	for i, f := range in {

		row := database.TblUserFoodLog{
			Name:    strings.TrimSpace(f.Name),
			Unit:    strings.TrimSpace(f.Unit),
			Portion: f.Portion,
			Protein: f.Protein,
			Carb:    f.Carb,
			Fibre:   f.Fibre,
			Fat:     f.Fat,
		}

		switch {
		case row.Name == "":
			errs = append(errs, api.FieldProblem{
				Pointer: fmt.Sprintf("%s/%d/name", pointer, i),
				Code:    api.CodeEventFoodNameRequired,
				Detail:  "Enter a food name.",
			})
		case row.Unit == "":
			// The unit comes from the saved food the row was picked from, so an empty one means
			// the row names no saved food.
			errs = append(errs, api.FieldProblem{
				Pointer: fmt.Sprintf("%s/%d/unit", pointer, i),
				Code:    api.CodeEventFoodNotSaved,
				Detail:  foodNotSavedDetail,
			})
		}

		// A zero amount is allowed: the row is kept with no nutrients.
		if row.Portion < 0 {
			errs = append(errs, api.FieldProblem{
				Pointer: fmt.Sprintf("%s/%d/portion", pointer, i),
				Code:    api.CodeEventFoodPortionNegative,
				Detail:  "Amount cannot be negative.",
			})
		}

		rows = append(rows, row)
	}

	return rows, errs
}

// foodNotSaved answers a row the database found no saved food for.
func foodNotSaved(rowErr *database.FoodLogRowError, pointer string) error {
	return action.Invalid(api.FieldProblem{
		Pointer: fmt.Sprintf("%s/%d/name", pointer, rowErr.Index),
		Code:    api.CodeEventFoodNotSaved,
		Detail:  foodNotSavedDetail,
	})
}

// eventNotFound answers a logged event id that cannot be one of the user's.
func eventNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeEventNotFound,
		"This event could not be found. Reload the page and try again.",
	)
}

// eventSaveFailed answers a logged event the database could not save.
func eventSaveFailed() error {
	return action.Internal(api.CodeEventSaveFailed, "The event could not be saved. Try again.")
}

// eventsLoadFailed answers events or logged events the database could not load.
func eventsLoadFailed() error {
	return action.Internal(api.CodeEventsLoadFailed, "Your events could not be loaded. Reload the page to try again.")
}
