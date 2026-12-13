// delete_reminder: remove a reminder.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteReminderIn names the reminder to delete.
type DeleteReminderIn struct {
	ID int `json:"id" jsonschema:"The reminder's id, from list_reminders."`
}

// DeleteReminder removes a reminder.
var DeleteReminder = action.New(action.Spec{
	Name:        string(database.PermDeleteReminder),
	Description: "Delete a reminder. Its activities stay.",
}, deleteReminder)

func deleteReminder(ctx context.Context, c action.Call, in DeleteReminderIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, reminderNotFound()
	}

	if err := c.Db.DeleteUserReminder(ctx, c.User.ID, in.ID); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("reminderID", in.ID).Msg("failed to delete a reminder")
		return action.None{}, action.Internal(
			api.CodeReminderDeleteFailed,
			"The reminder could not be deleted. Try again.",
		)
	}

	return action.None{}, nil
}
