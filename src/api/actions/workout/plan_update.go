// update_plan: change a training plan.

package workout

import (
	"context"
	"errors"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// UpdatePlanIn is a plan's new name, note and structure.
type UpdatePlanIn struct {
	ID        int             `json:"id"             jsonschema:"The plan's id, from list_plans."`
	Name      string          `json:"name"           jsonschema:"The plan's name."`
	Note      string          `json:"note,omitempty" jsonschema:"The plan's note; empty clears it."`
	Structure PlanStructureIn `json:"structure"      jsonschema:"The whole structure; it replaces the old one."`
}

// UpdatePlan replaces a plan's name, note and structure. Its position moves into the new
// structure if it no longer fits.
var UpdatePlan = action.New(action.Spec{
	Name: string(database.PermUpdatePlan),
	Description: "Replace a plan's name, note and structure. Send the whole structure, as list_plans gives it " +
		"with your changes. Where the plan is up to stays, moved on if the plan got shorter.",
}, updatePlan)

func updatePlan(ctx context.Context, c action.Call, in UpdatePlanIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, planNotFound()
	}

	row, err := buildPlan(c.User.ID, in.ID, in.Name, in.Note, in.Structure)
	if err != nil {
		return action.None{}, err
	}

	err = c.Db.UpdateUserPlan(ctx, &row)

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		return action.None{}, planGone()
	}

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to update plan")

		return action.None{}, action.Internal(api.CodePlanSaveFailed, "The plan could not be saved. Try again.")
	}

	return action.None{}, nil
}
