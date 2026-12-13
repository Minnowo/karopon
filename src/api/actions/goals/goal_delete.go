// delete_goal: remove a goal.

package goals

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteGoalIn names the goal to delete.
type DeleteGoalIn struct {
	ID int `json:"id" jsonschema:"The goal's id, from list_goals."`
}

// DeleteGoal removes a goal.
var DeleteGoal = action.New(action.Spec{
	Name:        string(database.PermDeleteGoal),
	Description: "Delete a goal.",
}, deleteGoal)

func deleteGoal(ctx context.Context, c action.Call, in DeleteGoalIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, goalNotFound()
	}

	if err := c.Db.DeleteUserGoal(ctx, c.User.ID, in.ID); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("goalID", in.ID).Msg("failed to delete a goal")
		return action.None{}, action.Internal(api.CodeGoalDeleteFailed, "The goal could not be deleted. Try again.")
	}

	return action.None{}, nil
}
