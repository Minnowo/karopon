// create_body_log: log body measurements, such as weight.

package body

import (
	"context"
	"errors"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"time"

	"github.com/rs/zerolog/log"
)

// CreateBodyLogIn is a body log to save.
type CreateBodyLogIn struct {
	BodyLog struct {
		UserTime database.TimeMillis `json:"user_time,omitzero" jsonschema:"When it was measured; now if left out."`
	} `json:"bodylog,omitzero"`
	Metrics []ValueIn `json:"metrics"          jsonschema:"The values measured. At least one."`
}

// CreateBodyLog saves a body log and answers with it, id included.
var CreateBodyLog = action.New(action.Spec{
	Name: string(database.PermCreateBodyLog),
	Description: "Log body measurements, each a value of a metric by id from list_body_metrics. " +
		"log_body_measurements is simpler: it takes metric names. Answers with the log and its id.",
}, createBodyLog)

func createBodyLog(ctx context.Context, c action.Call, in CreateBodyLogIn) (database.UserBodyLog, error) {

	when := in.BodyLog.UserTime
	if when.Time().IsZero() {
		when = database.TimeMillis(time.Now().UTC())
	}

	entry, err := buildBodyLog(c.User.ID, 0, when, in.Metrics)
	if err != nil {
		return database.UserBodyLog{}, err
	}

	id, err := c.Db.AddUserBodyLogs(ctx, &entry)

	if errors.Is(err, database.ErrInvalidBodyMetric) {
		return database.UserBodyLog{}, metricMissing()
	}

	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to save a body log")
		return database.UserBodyLog{}, action.Internal(
			api.CodeBodyLogSaveFailed,
			"The body log could not be saved. Try again.",
		)
	}

	entry.BodyLog.ID = id
	for i := range entry.Metrics {
		entry.Metrics[i].BodyLogID = id
	}

	return entry, nil
}
