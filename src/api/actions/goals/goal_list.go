// list_goals: the user's goals.

package goals

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListGoals lists the user's goals.
var ListGoals = action.New(action.Spec{
	Name: string(database.PermListGoals),
	Description: "List the user's goals: what each tracks, its target and range. Progress is not given; " +
		"work it out from the matching charts.",
}, listGoals)

func listGoals(ctx context.Context, c action.Call, _ struct{}) ([]database.TblUserGoal, error) {

	out := []database.TblUserGoal{}

	if err := c.Db.LoadUserGoals(ctx, c.User.ID, &out); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to read goals")
		return nil, action.Internal(
			api.CodeGoalsLoadFailed,
			"Your goals could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.TblUserGoal{}
	}

	return out, nil
}
