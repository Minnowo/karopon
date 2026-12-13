// update_body_log: change a body log's time and values.

package body

import (
	"context"
	"errors"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// UpdateBodyLogIn is a body log's new time and values.
type UpdateBodyLogIn struct {
	BodyLog struct {
		ID       int                 `json:"id"        jsonschema:"The body log's id, from list_body_logs."`
		UserTime database.TimeMillis `json:"user_time" jsonschema:"When it was measured."`
	} `json:"bodylog"`
	Metrics []ValueIn `json:"metrics" jsonschema:"Every value of the log; they replace the old ones."`
}

// UpdateBodyLog replaces a body log's time and values.
var UpdateBodyLog = action.New(action.Spec{
	Name: string(database.PermUpdateBodyLog),
	Description: "Replace a body log's time and values, as list_body_logs gives it with your changes: " +
		"values left out are removed.",
}, updateBodyLog)

func updateBodyLog(ctx context.Context, c action.Call, in UpdateBodyLogIn) (action.None, error) {

	if in.BodyLog.ID <= 0 {
		return action.None{}, bodyLogNotFound()
	}

	entry, err := buildBodyLog(c.User.ID, in.BodyLog.ID, in.BodyLog.UserTime, in.Metrics)
	if err != nil {
		return action.None{}, err
	}

	err = c.Db.UpdateUserBodyLog(ctx, &entry)

	if errors.Is(err, database.ErrInvalidBodyMetric) {
		return action.None{}, metricMissing()
	}

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		return action.None{}, bodyLogNotFound()
	}

	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("bodylogID", in.BodyLog.ID).Msg("failed to update a body log")
		return action.None{}, action.Internal(
			api.CodeBodyLogSaveFailed,
			"The body log could not be saved. Try again.",
		)
	}

	return action.None{}, nil
}
