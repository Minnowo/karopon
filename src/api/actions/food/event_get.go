// get_event: one of the user's event names, by id.

package food

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

// GetEventIn names the event.
type GetEventIn struct {
	ID int `json:"id" jsonschema:"The event's id, from list_events."`
}

// GetEvent answers one event name.
var GetEvent = action.NewWithHTTP(action.Spec{
	Name:        string(database.PermGetEvent),
	Description: "Get one event name by its id.",
}, getEventHTTP, getEvent)

func getEvent(ctx context.Context, c action.Call, in GetEventIn) (database.TblUserEvent, error) {

	var out database.TblUserEvent

	if err := c.Db.LoadUserEvent(ctx, c.User.ID, in.ID, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("eventID", in.ID).Msg("failed to read user event")

		return out, action.Internal(
			api.CodeEventLoadFailed,
			"Your events could not be loaded. Reload the page to try again.",
		)
	}

	return out, nil
}

// getEventHTTP reads the event id from the path.
func getEventHTTP(r *http.Request) (GetEventIn, error) {

	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		return GetEventIn{}, action.Failed(
			http.StatusBadRequest,
			api.CodeEventRequestUnreadable,
			"The request could not be read. Reload the page and try again.",
		)
	}

	return GetEventIn{ID: id}, nil
}
