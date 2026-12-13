// get_event_log_stats: blood glucose and insulin from logged events over time, for the stats
// charts.

package food

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/api/actions/chart"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// EventLogStatsIn is one logged event chart.
type EventLogStatsIn struct {
	chart.RangeIn
}

// GetEventLogStats answers the points of a logged event chart.
var GetEventLogStats = action.New(action.Spec{
	Name: string(database.PermGetEventLogStats),
	Description: "Chart data from logged events: blood glucose, and insulin recommended and taken, over " +
		"time, grouped and added up as asked.",
}, getEventLogStats)

func getEventLogStats(ctx context.Context, c action.Call, in EventLogStatsIn) ([]database.EventLogPoint, error) {

	r, err := in.Read(c.User)
	if err != nil {
		return nil, err
	}

	out := []database.EventLogPoint{}

	err = c.Db.LoadUserEventLogTimeData(
		ctx, c.User.ID, r.Start, r.End, r.Aggregation, r.GroupBy, r.Timezone, r.Shift, &out,
	)

	if err != nil {
		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to load event chart")
		return nil, chart.LoadFailed()
	}

	if out == nil {
		out = []database.EventLogPoint{}
	}

	return out, nil
}
