// list_reminders: the user's reminders with their activities.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListReminders lists the user's reminders with their activities.
var ListReminders = action.New(action.Spec{
	Name:        string(database.PermListReminders),
	Description: "List the user's reminders with their settings and the activities each is for.",
}, listReminders)

func listReminders(ctx context.Context, c action.Call, _ struct{}) ([]database.ReminderWithActivities, error) {

	out := []database.ReminderWithActivities{}

	if err := c.Db.LoadUserReminders(ctx, c.User.ID, &out); err != nil {

		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to read reminders")

		return nil, action.Internal(
			api.CodeRemindersLoadFailed,
			"Your reminders could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.ReminderWithActivities{}
	}

	return out, nil
}
