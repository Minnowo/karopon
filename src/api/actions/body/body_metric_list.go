// list_body_metrics: the things the user measures, such as weight, with their units.

package body

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListBodyMetrics lists the user's body metrics.
var ListBodyMetrics = action.New(action.Spec{
	Name:        string(database.PermListBodyMetrics),
	Description: "List the things the user measures, such as weight or waist, with their ids and units.",
}, listBodyMetrics)

func listBodyMetrics(ctx context.Context, c action.Call, _ struct{}) ([]database.TblUserBodyMetric, error) {

	out := []database.TblUserBodyMetric{}

	if err := c.Db.LoadUserBodyMetrics(ctx, c.User.ID, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user body metrics")

		return nil, action.Internal(
			api.CodeBodyMetricsLoadFailed,
			"Your body metrics could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.TblUserBodyMetric{}
	}

	return out, nil
}
