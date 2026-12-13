// list_foods: the user's saved foods.

package food

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListFoods lists the user's saved foods.
var ListFoods = action.New(action.Spec{
	Name: string(database.PermListFoods),
	Description: "List the user's saved foods with ids. Macros are grams for a portion of 1 unit " +
		"(e.g. per gram). summarize_foods gives them per 100 g or ml instead.",
}, listFoods)

func listFoods(ctx context.Context, c action.Call, _ struct{}) ([]database.TblUserFood, error) {

	out := []database.TblUserFood{}

	if err := c.Db.LoadUserFoods(ctx, c.User.ID, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user foods")

		return nil, action.Internal(
			api.CodeFoodsLoadFailed,
			"Your foods could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.TblUserFood{}
	}

	return out, nil
}
