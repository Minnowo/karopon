// delete_food: remove a saved food.

package food

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteFoodIn names the food to delete.
type DeleteFoodIn struct {
	ID int `json:"id" jsonschema:"The food's id, from list_foods."`
}

// DeleteFood removes a saved food. Meals already logged keep their foods.
var DeleteFood = action.New(action.Spec{
	Name:        string(database.PermDeleteFood),
	Description: "Delete a saved food. Meals already logged keep the foods they were logged with.",
}, deleteFood)

func deleteFood(ctx context.Context, c action.Call, in DeleteFoodIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, foodNotFound()
	}

	if err := c.Db.DeleteUserFood(ctx, c.User.ID, in.ID); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("foodID", in.ID).Msg("failed to delete food")

		return action.None{}, action.Internal(api.CodeFoodDeleteFailed, "The food could not be deleted. Try again.")
	}

	return action.None{}, nil
}
