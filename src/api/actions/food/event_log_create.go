// create_event_log: log an event, such as a meal, with the foods eaten.

package food

import (
	"context"
	"database/sql"
	"errors"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

// CreateEventLogIn is an event to log.
type CreateEventLogIn struct {
	InsulinIn

	Event struct {
		Name string `json:"name" jsonschema:"The event's name, e.g. lunch. A new name makes a new event."`
	} `json:"event"`
	Foods       []FoodLogIn         `json:"foods"                 jsonschema:"The foods eaten, each a saved food."`
	CreatedTime database.TimeMillis `json:"created_time,omitzero" jsonschema:"When it happened; now if left out."`
}

// CreateEventLog logs an event with its foods and answers with it, totals included.
var CreateEventLog = action.New(action.Spec{
	Name: string(database.PermCreateEventLog),
	Description: "Log an event, such as a meal, with the foods eaten: each a saved food by name and unit, " +
		"with the amount and the macros in that amount. log_meal is simpler: it works the macros out. " +
		"Answers with the logged event and its totals.",
}, createEventLog)

func createEventLog(ctx context.Context, c action.Call, in CreateEventLogIn) (database.UserEventFoodLog, error) {

	name := strings.TrimSpace(in.Event.Name)
	foods, errs := foodRows(in.Foods, "#/foods")

	if name == "" {
		errs = append([]api.FieldProblem{{
			Pointer: "#/event/name", Code: api.CodeEventNameRequired, Detail: "Enter a name for the event.",
		}}, errs...)
	}

	if len(errs) > 0 {
		return database.UserEventFoodLog{}, action.Invalid(errs...)
	}

	event, err := loadOrAddEvent(ctx, c, name)
	if err != nil {
		return database.UserEventFoodLog{}, err
	}

	row := database.TblUserEventLog{
		UserID:                   c.User.ID,
		EventID:                  event.ID,
		Event:                    event.Name,
		UserTime:                 in.CreatedTime,
		BloodGlucose:             in.BloodGlucose,
		BloodGlucoseTarget:       in.BloodGlucoseTarget,
		InsulinSensitivityFactor: in.InsulinSensitivityFactor,
		InsulinToCarbRatio:       in.InsulinToCarbRatio,
		ActualInsulinTaken:       in.ActualInsulinTaken,
		RecommendedInsulinAmount: in.RecommendedInsulinAmount,
	}

	if row.UserTime.Time().IsZero() {
		row.UserTime = database.TimeMillis(time.Now().UTC())
	}

	id, err := c.Db.AddUserEventLogWith(ctx, &row, foods)

	var rowErr *database.FoodLogRowError
	if errors.As(err, &rowErr) {
		return database.UserEventFoodLog{}, foodNotSaved(rowErr, "#/foods")
	}

	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Str("event", name).Msg("failed to log an event")
		return database.UserEventFoodLog{}, eventSaveFailed()
	}

	var out database.UserEventFoodLog

	if err := c.Db.LoadUserEventFoodLog(ctx, c.User.ID, id, &out); err != nil {

		log.Error().Err(err).Str("user", c.User.Name).Int("eventLogID", id).Msg("failed to load a logged event")

		return database.UserEventFoodLog{}, action.Internal(
			api.CodeEventSavedLoadFailed,
			"The event was saved, but could not be loaded back. Reload the page to see it.",
		)
	}

	return out, nil
}

// loadOrAddEvent finds the user's event by name, or adds it.
func loadOrAddEvent(ctx context.Context, c action.Call, name string) (database.TblUserEvent, error) {

	event := database.TblUserEvent{UserID: c.User.ID, Name: name}

	err := c.Db.LoadUserEventByName(ctx, c.User.ID, name, &event)
	if err == nil {
		return event, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		log.Error().Err(err).Str("user", c.User.Name).Str("event", name).Msg("failed to read an event")
		return event, eventSaveFailed()
	}

	id, err := c.Db.AddUserEvent(ctx, &event)
	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Str("event", name).Msg("failed to add an event")
		return event, eventSaveFailed()
	}

	event.ID = id

	return event, nil
}
