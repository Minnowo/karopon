// update_timespan: change a timespan's times and note, such as to stop a timer.

package timetrack

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// UpdateTimespanIn is a timespan's new times and note.
type UpdateTimespanIn struct {
	TimespanIn

	ID int `json:"id" jsonschema:"The timespan's id."`
}

// UpdateTimespan replaces a timespan's start, stop and note. Its tags stay.
var UpdateTimespan = action.New(action.Spec{
	Name: string(database.PermUpdateTimespan),
	Description: "Replace a timespan's start, stop time and note; a note left out is cleared. " +
		"Give a stop time to stop a running timer. Tags are changed with set_timespan_tags.",
}, updateTimespan)

func updateTimespan(ctx context.Context, c action.Call, in UpdateTimespanIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, timerNotFound()
	}

	row, err := buildTimespan(c.User.ID, in.ID, in.TimespanIn, "#/stop_time")
	if err != nil {
		return action.None{}, err
	}

	if err := c.Db.UpdateUserTimespan(ctx, &row); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("timespanID", in.ID).Msg("failed to update a timespan")
		return action.None{}, timerSaveFailed()
	}

	return action.None{}, nil
}
