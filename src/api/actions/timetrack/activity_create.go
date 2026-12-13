// create_activity: add an activity.

package timetrack

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// CreateActivity adds an activity and answers with it.
var CreateActivity = action.New(action.Spec{
	Name:        string(database.PermCreateActivity),
	Description: "Add an activity: a name, a tag its time gets (added if new) and a planned duration in minutes.",
}, createActivity)

func createActivity(ctx context.Context, c action.Call, in ActivityIn) (database.TblUserActivity, error) {

	row, err := buildActivity(ctx, c, 0, in)
	if err != nil {
		return row, err
	}

	id, err := c.Db.AddUserActivity(ctx, &row)
	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to add an activity")
		return row, activitySaveFailed()
	}

	row.ID = id

	return row, nil
}
