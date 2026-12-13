// What the reminder actions take. A reminder nudges the user every so often to time one of its
// activities.

package timetrack

import (
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
)

// ReminderIn is a reminder. It has the fields of database.TblUserReminder, in the same order, so
// one converts to the other.
type ReminderIn struct {
	ID              int                 `json:"id,omitempty"              jsonschema:"The reminder's id; only for update."`
	UserID          int                 `json:"-"`
	Name            string              `json:"name"                      jsonschema:"The reminder's name."`
	Enabled         bool                `json:"enabled,omitempty"         jsonschema:"Whether it goes off."`
	IntervalMinutes int                 `json:"interval_minutes"          jsonschema:"How often it goes off, in minutes."`
	LastActivityAt  database.TimeMillis `json:"last_activity_at,omitzero" jsonschema:"When it last went off; now if none."`
	Cron            string              `json:"cron,omitempty"            jsonschema:"Optional schedule."`
	ActivityMode    string              `json:"activity_mode,omitempty"   jsonschema:"random (one activity) or all."`
	Sound           string              `json:"sound,omitempty"           jsonschema:"The sound; chime if none."`
	AlarmMode       string              `json:"alarm_mode,omitempty"      jsonschema:"reminder or alarm."`
	ActiveTimers    string              `json:"active_timers,omitempty"   jsonschema:"JSON: activity id to timespan id."`
}

// ReminderUpdateIn is a whole reminder to save over the old one: the database writes every field,
// so each is required. It has the fields of database.TblUserReminder, in the same order.
type ReminderUpdateIn struct {
	ID              int                 `json:"id"               jsonschema:"The reminder's id, from list_reminders."`
	UserID          int                 `json:"-"`
	Name            string              `json:"name"`
	Enabled         bool                `json:"enabled"`
	IntervalMinutes int                 `json:"interval_minutes"`
	LastActivityAt  database.TimeMillis `json:"last_activity_at"`
	Cron            string              `json:"cron"`
	ActivityMode    string              `json:"activity_mode"`
	Sound           string              `json:"sound"`
	AlarmMode       string              `json:"alarm_mode"`
	ActiveTimers    string              `json:"active_timers"`
}

// checkReminder normalizes a reminder and answers its problems: field problems under prefix
// (such as "#/reminder/"), or a reminder the page could not have sent.
func checkReminder(r *database.TblUserReminder, prefix string, needName bool) error {

	errs, err := reminderFieldProblems(r, prefix)

	// Reminders made before names existed have an empty one and must still be updatable, so only
	// new ones need a name.
	if needName && r.Name == "" {
		errs = append(errs, api.FieldProblem{
			Pointer: prefix + "name", Code: api.CodeReminderNameRequired, Detail: "Enter a name for the reminder.",
		})
	}

	if err != nil {
		return action.Failed(
			http.StatusBadRequest,
			api.CodeReminderUnreadable,
			"The reminder could not be read. Reload the page and try again.",
		)
	}

	if len(errs) > 0 {
		return action.Invalid(errs...)
	}

	return nil
}

// reminderNotFound answers a reminder id that cannot be one of the user's.
func reminderNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeReminderNotFound,
		"This reminder could not be found. Reload the page and try again.",
	)
}
