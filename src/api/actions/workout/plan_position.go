// set_plan_position: move a plan to another workout, to skip one or go back.

package workout

import (
	"context"
	"errors"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// SetPlanPositionIn is where a plan goes next.
type SetPlanPositionIn struct {
	ID   int `json:"id"   jsonschema:"The plan's id, from list_plans."`
	Week int `json:"week" jsonschema:"The week, from 1."`
	Slot int `json:"slot" jsonschema:"The workout of that week, from 1."`
}

// SetPlanPosition moves a plan's next workout. A place past the plan's end is moved into it, as
// the database does for every move.
var SetPlanPosition = action.New(action.Spec{
	Name: string(database.PermSetPlanPosition),
	Description: "Set which workout of a plan is next, to skip one, redo one or restart (week 1, slot 1). " +
		"A place past the end of the plan marks a plan that does not repeat as done.",
}, setPlanPosition)

func setPlanPosition(ctx context.Context, c action.Call, in SetPlanPositionIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, planNotFound()
	}

	if in.Week < 1 || in.Slot < 1 {
		return action.None{}, planUnreadable("Week and slot count from 1.")
	}

	err := c.Db.SetUserPlanPosition(ctx, c.User.ID, in.ID, in.Week, in.Slot)

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		return action.None{}, planGone()
	}

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("planID", in.ID).Msg("failed to move plan")

		return action.None{}, action.Internal(api.CodePlanSaveFailed, "The plan could not be saved. Try again.")
	}

	return action.None{}, nil
}
