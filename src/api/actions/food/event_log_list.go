// list_event_logs: every logged event, without its foods.

package food

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListEventLogs lists every logged event, without foods.
var ListEventLogs = action.New(action.Spec{
	Name: string(database.PermListEventLogs),
	Description: "List every logged event (meal) the user has, with time, net carbs, blood sugar and insulin, " +
		"but not its foods. list_event_food_logs gives the foods, a page at a time.",
}, listEventLogs)

func listEventLogs(ctx context.Context, c action.Call, _ struct{}) ([]database.TblUserEventLog, error) {

	out := []database.TblUserEventLog{}

	if err := c.Db.LoadUserEventLogs(ctx, c.User.ID, &out); err != nil {
		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user event logs")
		return nil, eventsLoadFailed()
	}

	if out == nil {
		out = []database.TblUserEventLog{}
	}

	return out, nil
}
