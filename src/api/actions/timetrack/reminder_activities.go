// set_reminder_activities: replace the activities a reminder is for.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// SetReminderActivitiesIn is a reminder's new activities.
type SetReminderActivitiesIn struct {
	ReminderID  int   `json:"reminder_id"  jsonschema:"The reminder's id, from list_reminders."`
	ActivityIDs []int `json:"activity_ids" jsonschema:"Every activity it is for; they replace the old ones."`
}

// SetReminderActivities replaces the activities of a reminder.
var SetReminderActivities = action.New(action.Spec{
	Name:        string(database.PermSetReminderActivities),
	Description: "Replace the activities a reminder is for.",
}, setReminderActivities)

func setReminderActivities(ctx context.Context, c action.Call, in SetReminderActivitiesIn) (action.None, error) {

	if in.ReminderID <= 0 {
		return action.None{}, reminderNotFound()
	}

	if err := c.Db.SetUserReminderActivities(ctx, c.User.ID, in.ReminderID, in.ActivityIDs); err != nil {

		log.Error().
			Err(err).
			Str("user", c.User.Name).
			Int("reminderID", in.ReminderID).
			Msg("failed to set reminder activities")

		return action.None{}, action.Internal(
			api.CodeReminderActivitiesSaveFailed,
			"The reminder's activities could not be saved. Try again.",
		)
	}

	return action.None{}, nil
}
