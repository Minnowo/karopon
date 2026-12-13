// list_plans: the user's training plans, with where each is up to.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListPlans lists the user's plans.
var ListPlans = action.New(action.Spec{
	Name: string(database.PermListPlans),
	Description: "List the user's training plans with ids, weeks, workouts by id, week-by-week changes, " +
		"training maxes, rules, and the next workout (week and slot, from 1). This is the shape create_plan " +
		"and update_plan take, so a plan can be read, changed and sent back.",
}, listPlans)

func listPlans(ctx context.Context, c action.Call, _ struct{}) ([]Plan, error) {

	var rows []database.TblUserPlan

	if err := c.Db.LoadUserPlans(ctx, c.User.ID, &rows); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user plans")

		return nil, action.Internal(
			api.CodePlansLoadFailed,
			"Your plans could not be loaded. Reload the page to try again.",
		)
	}

	out := make([]Plan, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPlan(row))
	}

	return out, nil
}
