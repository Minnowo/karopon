// delete_timespan: remove a timespan.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteTimespanIn names the timespan to delete.
type DeleteTimespanIn struct {
	ID int `json:"id" jsonschema:"The timespan's id."`
}

// DeleteTimespan removes a timespan.
var DeleteTimespan = action.New(action.Spec{
	Name:        string(database.PermDeleteTimespan),
	Description: "Delete a timespan or a running timer.",
}, deleteTimespan)

func deleteTimespan(ctx context.Context, c action.Call, in DeleteTimespanIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, timerNotFound()
	}

	if err := c.Db.DeleteUserTimespan(ctx, c.User.ID, in.ID); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("timespanID", in.ID).Msg("failed to delete a timespan")
		return action.None{}, action.Internal(api.CodeTimerDeleteFailed, "The timer could not be deleted. Try again.")
	}

	return action.None{}, nil
}
