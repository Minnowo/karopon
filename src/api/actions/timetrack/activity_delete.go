// delete_activity: remove an activity.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteActivityIn names the activity to delete.
type DeleteActivityIn struct {
	ID int `json:"id" jsonschema:"The activity's id, from list_activities."`
}

// DeleteActivity removes an activity. Time tracked for it stays.
var DeleteActivity = action.New(action.Spec{
	Name:        string(database.PermDeleteActivity),
	Description: "Delete an activity. Time tracked with its tag stays.",
}, deleteActivity)

func deleteActivity(ctx context.Context, c action.Call, in DeleteActivityIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, activityNotFound()
	}

	if err := c.Db.DeleteUserActivity(ctx, c.User.ID, in.ID); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("activityID", in.ID).Msg("failed to delete an activity")
		return action.None{}, action.Internal(
			api.CodeActivityDeleteFailed,
			"The activity could not be deleted. Try again.",
		)
	}

	return action.None{}, nil
}
