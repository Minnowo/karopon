// list_events: the names the user logs events under, such as breakfast.

package food

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListEvents lists the user's event names.
var ListEvents = action.New(action.Spec{
	Name:        string(database.PermListEvents),
	Description: "List the names the user logs events under, such as breakfast or lunch, with their ids.",
}, listEvents)

func listEvents(ctx context.Context, c action.Call, _ struct{}) ([]database.TblUserEvent, error) {

	out := []database.TblUserEvent{}

	if err := c.Db.LoadUserEvents(ctx, c.User.ID, &out); err != nil {
		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user events")
		return nil, eventsLoadFailed()
	}

	if out == nil {
		out = []database.TblUserEvent{}
	}

	return out, nil
}
