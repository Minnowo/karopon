// update_activity: change an activity.

package timetrack

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// UpdateActivityIn is an activity's new values.
type UpdateActivityIn struct {
	ActivityIn

	ID int `json:"id" jsonschema:"The activity's id, from list_activities."`
}

// UpdateActivity replaces an activity's values.
var UpdateActivity = action.New(action.Spec{
	Name:        string(database.PermUpdateActivity),
	Description: "Replace an activity's name, tag, planned duration and note; a note left out is cleared.",
}, updateActivity)

func updateActivity(ctx context.Context, c action.Call, in UpdateActivityIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, activityNotFound()
	}

	row, err := buildActivity(ctx, c, in.ID, in.ActivityIn)
	if err != nil {
		return action.None{}, err
	}

	if err := c.Db.UpdateUserActivity(ctx, &row); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("activityID", in.ID).Msg("failed to update an activity")
		return action.None{}, activitySaveFailed()
	}

	return action.None{}, nil
}
