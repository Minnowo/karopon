// set_timespan_tags: replace the tags of a timespan.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// SetTimespanTagsIn is a timespan's new tags.
type SetTimespanTagsIn struct {
	Timespan struct {
		ID int `json:"id" jsonschema:"The timespan's id."`
	} `json:"timespan"`
	Tags []TagIn `json:"tags"     jsonschema:"Every tag it should have; they replace the old ones."`
}

// SetTimespanTags replaces a timespan's tags.
var SetTimespanTags = action.New(action.Spec{
	Name:        string(database.PermSetTimespanTags),
	Description: "Replace a timespan's tags. A tag the user does not have yet is added.",
}, setTimespanTags)

func setTimespanTags(ctx context.Context, c action.Call, in SetTimespanTagsIn) (action.None, error) {

	if in.Timespan.ID <= 0 {
		return action.None{}, timerNotFound()
	}

	if err := c.Db.SetUserTimespanTags(ctx, c.User.ID, in.Timespan.ID, tagRows(in.Tags)); err != nil {

		log.Error().
			Err(err).
			Str("user", c.User.Name).
			Int("timespanID", in.Timespan.ID).
			Msg("failed to set timespan tags")

		return action.None{}, action.Internal(
			api.CodeTimerTagsSaveFailed,
			"The timer's tags could not be saved. Try again.",
		)
	}

	return action.None{}, nil
}
