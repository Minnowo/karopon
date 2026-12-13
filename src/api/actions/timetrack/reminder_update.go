// update_reminder: change a reminder's settings.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// UpdateReminder replaces a reminder's settings.
var UpdateReminder = action.New(action.Spec{
	Name: string(database.PermUpdateReminder),
	Description: "Replace a reminder's settings, sent whole as list_reminders gives them with your changes: " +
		"every field is written. Activities are changed with set_reminder_activities.",
}, updateReminder)

func updateReminder(ctx context.Context, c action.Call, in ReminderUpdateIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, reminderNotFound()
	}

	r := database.TblUserReminder(in)
	r.UserID = c.User.ID

	if err := checkReminder(&r, "#/", false); err != nil {
		return action.None{}, err
	}

	if err := c.Db.UpdateUserReminder(ctx, &r); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("reminderID", in.ID).Msg("failed to update a reminder")
		return action.None{}, action.Internal(api.CodeReminderSaveFailed, "The reminder could not be saved. Try again.")
	}

	return action.None{}, nil
}
