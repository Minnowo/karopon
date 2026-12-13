// list_body_logs: every body log with its values, such as weight.

package body

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListBodyLogs lists the user's body logs.
var ListBodyLogs = action.New(action.Spec{
	Name: string(database.PermListBodyLogs),
	Description: "List every body log the user has, each a time with values by metric id " +
		"(see list_body_metrics). summarize_body_logs is shorter, by date range, with metric names.",
}, listBodyLogs)

func listBodyLogs(ctx context.Context, c action.Call, _ struct{}) ([]database.UserBodyLog, error) {

	out := []database.UserBodyLog{}

	if err := c.Db.LoadUserBodyLogs(ctx, c.User.ID, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user body logs")

		return nil, action.Internal(
			api.CodeBodyLogsLoadFailed,
			"Your body logs could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.UserBodyLog{}
	}

	return out, nil
}
