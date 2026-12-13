// create_reminder: add a reminder.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"time"

	"github.com/rs/zerolog/log"
)

// CreateReminderIn is a reminder to add with its activities.
type CreateReminderIn struct {
	Reminder    ReminderIn `json:"reminder"`
	ActivityIDs []int      `json:"activity_ids,omitempty" jsonschema:"Its activities, by id from list_activities."`
}

// CreateReminder adds a reminder and answers with it.
var CreateReminder = action.New(action.Spec{
	Name:        string(database.PermCreateReminder),
	Description: "Add a reminder that goes off every so many minutes, for some of the user's activities.",
}, createReminder)

func createReminder(ctx context.Context, c action.Call, in CreateReminderIn) (database.TblUserReminder, error) {

	r := database.TblUserReminder(in.Reminder)
	r.ID = 0
	r.UserID = c.User.ID

	if r.LastActivityAt.Time().IsZero() {
		r.LastActivityAt = database.TimeMillis(time.Now())
	}

	if err := checkReminder(&r, "#/reminder/", true); err != nil {
		return r, err
	}

	id, err := c.Db.AddUserReminder(ctx, &r, in.ActivityIDs)
	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to add a reminder")
		return r, action.Internal(api.CodeReminderSaveFailed, "The reminder could not be saved. Try again.")
	}

	r.ID = id

	return r, nil
}
