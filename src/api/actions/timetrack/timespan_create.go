// create_timespan: log a stretch of time with tags, or start a timer.

package timetrack

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// CreateTimespanIn is a timespan to save with its tags.
type CreateTimespanIn struct {
	Timespan TimespanIn `json:"timespan"`
	Tags     []TagIn    `json:"tags,omitempty" jsonschema:"Its tags. A tag the user does not have yet is added."`
}

// CreateTimespan saves a timespan with its tags and answers with it.
var CreateTimespan = action.New(action.Spec{
	Name: string(database.PermCreateTimespan),
	Description: "Log a stretch of time with tags, or start a timer by leaving out the stop time. " +
		"log_time is simpler, with tags as category:name and minutes. Answers with it and its id.",
}, createTimespan)

func createTimespan(ctx context.Context, c action.Call, in CreateTimespanIn) (database.TaggedTimespan, error) {

	row, err := buildTimespan(c.User.ID, 0, in.Timespan, "#/timespan/stop_time")
	if err != nil {
		return database.TaggedTimespan{}, err
	}

	tags := tagRows(in.Tags)

	id, err := c.Db.AddUserTimespan(ctx, &row, tags)
	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to add a timespan")
		return database.TaggedTimespan{}, timerSaveFailed()
	}

	row.ID = id

	return database.TaggedTimespan{Timespan: row, Tags: tags}, nil
}
