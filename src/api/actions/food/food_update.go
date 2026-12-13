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

// UpdateFood replaces a saved food's name, unit and macros. Meals already logged keep their own.
var UpdateFood = action.New(action.Spec{
	Name: string(database.PermUpdateFood),
	Description: "Replace a saved food's name, unit and macros of one portion. " +
		"Meals already logged keep the values they were logged with.",
}, updateFood)

func updateFood(ctx context.Context, c action.Call, in UpdateFoodIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, foodNotFound()
	}

	food, err := buildFood(c.User.ID, in.ID, in.FoodIn)
	if err != nil {
		return action.None{}, err
	}

	if err := c.Db.UpdateUserFood(ctx, &food); err != nil {
		return action.None{}, foodSaveError(c, food, err)
	}

	return action.None{}, nil
}
