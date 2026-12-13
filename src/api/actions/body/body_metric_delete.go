// delete_body_metric: remove a body metric with every value logged for it.

package body

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

// DeleteBodyMetricIn names the body metric to delete.
type DeleteBodyMetricIn struct {
	ID int `json:"id" jsonschema:"The metric's id, from list_body_metrics."`
}

// DeleteBodyMetric removes a body metric and every value logged for it.
var DeleteBodyMetric = action.New(action.Spec{
	Name:        string(database.PermDeleteBodyMetric),
	Description: "Delete a body metric and every value logged for it, in every body log.",
}, deleteBodyMetric)

func deleteBodyMetric(ctx context.Context, c action.Call, in DeleteBodyMetricIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, action.Failed(
			http.StatusBadRequest,
			api.CodeBodyMetricNotFound,
			"This body metric could not be found. Reload the page and try again.",
		)
	}

	if err := c.Db.DeleteUserBodyMetric(ctx, c.User.ID, in.ID); err != nil {

		log.Error().Err(err).Str("user", c.User.Name).Int("metricID", in.ID).Msg("failed to delete a body metric")

		return action.None{}, action.Internal(
			api.CodeBodyMetricDeleteFailed,
			"The body metric could not be deleted. Try again.",
		)
	}

	return action.None{}, nil
}
