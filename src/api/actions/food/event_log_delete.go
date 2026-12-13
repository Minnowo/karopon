// delete_event_log: remove a logged event and its foods.

package food

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteEventLogIn names the logged event to delete.
type DeleteEventLogIn struct {
	ID int `json:"id" jsonschema:"The logged event's id, from list_event_food_logs."`
}

// DeleteEventLog removes a logged event with its foods.
var DeleteEventLog = action.New(action.Spec{
	Name:        string(database.PermDeleteEventLog),
	Description: "Delete a logged event, such as a meal, with the foods logged in it.",
}, deleteEventLog)

func deleteEventLog(ctx context.Context, c action.Call, in DeleteEventLogIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, eventNotFound()
	}

	if err := c.Db.DeleteUserEventLog(ctx, c.User.ID, in.ID); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("eventLogID", in.ID).Msg("failed to delete a logged event")

		return action.None{}, action.Internal(api.CodeEventDeleteFailed, "The event could not be deleted. Try again.")
	}

	return action.None{}, nil
}
