// delete_plan: remove a training plan.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeletePlanIn names the plan to delete.
type DeletePlanIn struct {
	ID int `json:"id" jsonschema:"The plan's id, from list_plans."`
}

// DeletePlan removes a plan. Runs done as part of it stay in the history.
var DeletePlan = action.New(action.Spec{
	Name:        string(database.PermDeletePlan),
	Description: "Delete a training plan. Its workouts stay, and runs done as part of it stay in the history.",
}, deletePlan)

func deletePlan(ctx context.Context, c action.Call, in DeletePlanIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, planNotFound()
	}

	if err := c.Db.DeleteUserPlan(ctx, c.User.ID, in.ID); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("planID", in.ID).Msg("failed to delete plan")

		return action.None{}, action.Internal(api.CodePlanDeleteFailed, "The plan could not be deleted. Try again.")
	}

	return action.None{}, nil
}
