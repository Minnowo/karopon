// delete_body_log: remove a body log and its values.

package body

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteBodyLogIn names the body log to delete.
type DeleteBodyLogIn struct {
	ID int `json:"id" jsonschema:"The body log's id, from list_body_logs or summarize_body_logs."`
}

// DeleteBodyLog removes a body log with its values.
var DeleteBodyLog = action.New(action.Spec{
	Name:        string(database.PermDeleteBodyLog),
	Description: "Delete a body log with every value in it.",
}, deleteBodyLog)

func deleteBodyLog(ctx context.Context, c action.Call, in DeleteBodyLogIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, bodyLogNotFound()
	}

	if err := c.Db.DeleteUserBodyLog(ctx, c.User.ID, in.ID); err != nil {

		log.Error().Err(err).Str("user", c.User.Name).Int("bodylogID", in.ID).Msg("failed to delete a body log")

		return action.None{}, action.Internal(
			api.CodeBodyLogDeleteFailed,
			"The body log could not be deleted. Try again.",
		)
	}

	return action.None{}, nil
}
