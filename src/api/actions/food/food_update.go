// update_food: change a saved food.

package food

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"
)

// UpdateFoodIn is a saved food's new values.
type UpdateFoodIn struct {
	FoodIn

	ID int `json:"id" jsonschema:"The food's id, from list_foods."`
}

// UpdateFood replaces a saved food's name, unit, note and macros. The meals logged with it in
// its unit take its new name and macros.
var UpdateFood = action.New(action.Spec{
	Name: string(database.PermUpdateFood),
	Description: "Replace a saved food's name, unit, note and macros of one portion. " +
		"Meals already logged with it in the same unit take its new name and macros; a new unit leaves them as they were.",
}, updateFood)

func updateFood(ctx context.Context, c action.Call, in UpdateFoodIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, foodNotFound()
	}

	food, err := buildFood(c.User.ID, in.ID, in.FoodIn)
	if err != nil {
		return action.None{}, err
	}

	if err := c.Db.UpdateUserFood(ctx, true, &food); err != nil {
		return action.None{}, foodSaveError(c, food, err)
	}

	return action.None{}, nil
}
