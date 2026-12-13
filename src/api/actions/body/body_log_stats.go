// get_body_log_stats: body metric values over time, for the stats charts.

package body

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/api/actions/chart"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// BodyLogStatsIn is one body chart.
type BodyLogStatsIn struct {
	chart.RangeIn

	Metrics []string `json:"metrics" jsonschema:"Body metric names, one series each."`
}

// GetBodyLogStats answers the points of a body chart.
var GetBodyLogStats = action.New(action.Spec{
	Name: string(database.PermGetBodyLogStats),
	Description: "Chart data from body logs: values of the named metrics over time, grouped and added up " +
		"as asked.",
}, getBodyLogStats)

func getBodyLogStats(ctx context.Context, c action.Call, in BodyLogStatsIn) ([]database.BodyLogMetricPoint, error) {

	r, err := in.Read(c.User)
	if err != nil {
		return nil, err
	}

	out := []database.BodyLogMetricPoint{}

	err = c.Db.LoadUserBodyLogTimeData(
		ctx, c.User.ID, r.Start, r.End, in.Metrics, r.Aggregation, r.GroupBy, r.Timezone, r.Shift, &out,
	)

	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to load body chart")
		return nil, chart.LoadFailed()
	}

	if out == nil {
		out = []database.BodyLogMetricPoint{}
	}

	return out, nil
}
