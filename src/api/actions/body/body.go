// What the body log actions take, and the checks a body log must pass. A body log is a time with
// values of the user's body metrics, such as weight.

package body

import (
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
)

// ValueIn is one measurement of a body log.
type ValueIn struct {
	BodyMetricID int     `json:"body_metric_id" jsonschema:"The metric's id, from list_body_metrics."`
	Value        float64 `json:"value"          jsonschema:"The value, in the metric's unit."`
}

// buildBodyLog checks a body log a client sent and makes the entry to store: it needs a value.
func buildBodyLog(userID int, id int, when database.TimeMillis, values []ValueIn) (database.UserBodyLog, error) {

	entry := database.UserBodyLog{
		BodyLog: database.TblUserBodyLog{ID: id, UserID: userID, UserTime: when},
		Metrics: make([]database.TblUserBodyLogMetric, 0, len(values)),
	}

	if len(values) == 0 {
		return entry, action.Invalid(api.FieldProblem{
			Pointer: "#/metrics", Code: api.CodeBodyLogMetricsRequired, Detail: "Enter at least one value.",
		})
	}

	for _, v := range values {
		entry.Metrics = append(entry.Metrics, database.TblUserBodyLogMetric{
			BodyLogID: id, BodyMetricID: v.BodyMetricID, Value: v.Value,
		})
	}

	return entry, nil
}

// metricMissing answers a value for a body metric that is not, or no longer, the user's.
func metricMissing() error {
	return action.Failed(
		http.StatusConflict,
		api.CodeBodyLogMetricMissing,
		"One of these body metrics no longer exists. Reload the page and try again.",
	)
}

// bodyLogNotFound answers a body log id that cannot be one of the user's.
func bodyLogNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeBodyLogNotFound,
		"This body log could not be found. Reload the page and try again.",
	)
}
