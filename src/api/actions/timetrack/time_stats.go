// get_time_stats: time tracked per tag over time, for the stats charts.

package timetrack

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/api/actions/chart"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// TimeStatsIn is one time chart.
type TimeStatsIn struct {
	chart.RangeIn

	Tags []string `json:"tags" jsonschema:"Tags as category:name, one series each; none gives no points."`
}

// GetTimeStats answers the points of a time chart.
var GetTimeStats = action.New(action.Spec{
	Name:        string(database.PermGetTimeStats),
	Description: "Chart data from tracked time: time per tag over time, grouped and added up as asked.",
}, getTimeStats)

func getTimeStats(ctx context.Context, c action.Call, in TimeStatsIn) ([]database.TimespanTagDurationPoint, error) {

	r, err := in.Read(c.User)
	if err != nil {
		return nil, err
	}

	out := []database.TimespanTagDurationPoint{}

	err = c.Db.LoadUserTimeData(
		ctx,
		c.User.ID,
		r.Start,
		r.End,
		in.Tags,
		r.Aggregation,
		r.GroupBy,
		r.Timezone,
		r.Shift,
		&out,
	)
	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to load time chart")
		return nil, chart.LoadFailed()
	}

	if out == nil {
		out = []database.TimespanTagDurationPoint{}
	}

	return out, nil
}
