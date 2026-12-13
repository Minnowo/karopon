// update_event_food_log: change a logged event: its name, time, blood sugar and insulin, and the
// foods in it.

package food

import (
	"context"
	"database/sql"
	"errors"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"strings"

	"github.com/rs/zerolog/log"
)

// UpdateEventFoodLogIn is a logged event with its changes. Its foods replace the old ones.
type UpdateEventFoodLogIn struct {
	Eventlog struct {
		InsulinIn

		ID       int                 `json:"id"                 jsonschema:"The logged event's id."`
		Event    string              `json:"event"              jsonschema:"The event's name; a new name makes a new event."`
		UserTime database.TimeMillis `json:"user_time,omitzero" jsonschema:"When it happened; now if left out."`
	} `json:"eventlog"`
	Foodlogs []FoodLogIn `json:"foodlogs" jsonschema:"Every food in the event; they replace the old ones."`
}

// UpdateEventFoodLog replaces a logged event's name, time, blood sugar, insulin and foods, and
// answers with it and its totals.
var UpdateEventFoodLog = action.New(action.Spec{
	Name: string(database.PermUpdateEventFoodLog),
	Description: "Replace a logged event's name, time, blood sugar, insulin and foods, as list_event_food_logs " +
		"gives it with your changes: foods left out are removed. Answers with the event and its totals.",
}, updateEventFoodLog)

func updateEventFoodLog(
	ctx context.Context,
	c action.Call,
	in UpdateEventFoodLogIn,
) (database.UserEventFoodLog, error) {

	if in.Eventlog.ID <= 0 {
		return database.UserEventFoodLog{}, eventNotFound()
	}

	name := strings.TrimSpace(in.Eventlog.Event)
	foods, errs := foodRows(in.Foodlogs, "#/foodlogs")

	if name == "" {
		errs = append([]api.FieldProblem{{
			Pointer: "#/eventlog/event", Code: api.CodeEventNameRequired, Detail: "Enter a name for the event.",
		}}, errs...)
	}

	if len(errs) > 0 {
		return database.UserEventFoodLog{}, action.Invalid(errs...)
	}

	// The database replaces the event's foods without checking whose event it is, so check first.
	var current database.UserEventFoodLog

	err := c.Db.LoadUserEventFoodLog(ctx, c.User.ID, in.Eventlog.ID, &current)
	if errors.Is(err, sql.ErrNoRows) {
		return database.UserEventFoodLog{}, eventNotFound()
	}

	if err != nil {
		log.Warn().
			Err(err).
			Str("user", c.User.Name).
			Int("eventLogID", in.Eventlog.ID).
			Msg("failed to read a logged event")

		return database.UserEventFoodLog{}, eventSaveFailed()
	}

	ev := in.Eventlog
	update := database.UpdateUserEventLog{
		Eventlog: database.TblUserEventLog{
			ID:                       ev.ID,
			UserID:                   c.User.ID,
			Event:                    name,
			UserTime:                 ev.UserTime,
			BloodGlucose:             ev.BloodGlucose,
			BloodGlucoseTarget:       ev.BloodGlucoseTarget,
			InsulinSensitivityFactor: ev.InsulinSensitivityFactor,
			InsulinToCarbRatio:       ev.InsulinToCarbRatio,
			RecommendedInsulinAmount: ev.RecommendedInsulinAmount,
			ActualInsulinTaken:       ev.ActualInsulinTaken,
		},
		Foodlogs: foods,
	}

	err = c.Db.UpdateUserEventFoodLog(ctx, &update)

	var rowErr *database.FoodLogRowError
	if errors.As(err, &rowErr) {
		return database.UserEventFoodLog{}, foodNotSaved(rowErr, "#/foodlogs")
	}

	if err != nil {
		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to update a logged event")
		return database.UserEventFoodLog{}, eventSaveFailed()
	}

	// Read back, so the foods carry the ids the database gave them.
	var out database.UserEventFoodLog

	if err := c.Db.LoadUserEventFoodLog(ctx, c.User.ID, ev.ID, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("eventLogID", ev.ID).Msg("failed to load an updated event")

		return database.UserEventFoodLog{}, action.Internal(
			api.CodeEventSavedLoadFailed,
			"The event was saved, but could not be loaded back. Reload the page to see it.",
		)
	}

	return out, nil
}
