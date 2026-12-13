// create_food: save a food to log meals from.

package food

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"
)

// CreateFood saves a food and answers with it, scaled to a portion of 1 unit.
var CreateFood = action.New(action.Spec{
	Name: string(database.PermCreateFood),
	Description: "Save a food: its name, unit and the macros of one portion. It is stored per 1 unit, " +
		"and answered that way with its id. A name and unit the user already has is refused.",
}, createFood)

func createFood(ctx context.Context, c action.Call, in FoodIn) (database.TblUserFood, error) {

	food, err := buildFood(c.User.ID, 0, in)
	if err != nil {
		return database.TblUserFood{}, err
	}

	id, err := c.Db.AddUserFood(ctx, &food)
	if err != nil {
		return database.TblUserFood{}, foodSaveError(c, food, err)
	}

	food.ID = id

	return food, nil
}
