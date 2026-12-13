// list_event_food_logs: logged events with their foods and totals, newest first, a page at a time.

package food

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"math"
	"net/http"
	"strconv"

	"github.com/rs/zerolog/log"
)

// ListEventFoodLogsIn is a page of logged events.
type ListEventFoodLogsIn struct {
	N      int `json:"n,omitempty"      jsonschema:"How many; the user's history setting if left out, all if negative."`
	Offset int `json:"offset,omitempty" jsonschema:"How many of the newest to skip."`
}

// ListEventFoodLogs lists logged events with their foods, newest first.
var ListEventFoodLogs = action.NewWithHTTP(action.Spec{
	Name: string(database.PermListEventFoodLogs),
	Description: "List logged events (meals), newest first, each with its foods and total protein, carb, " +
		"fibre and fat. summarize_food_logs is shorter, by date range.",
}, listEventFoodLogsHTTP, listEventFoodLogs)

func listEventFoodLogs(
	ctx context.Context,
	c action.Call,
	in ListEventFoodLogsIn,
) ([]database.UserEventFoodLog, error) {

	if in.Offset < 0 {
		return nil, eventsRequestUnreadable()
	}

	n := in.N
	switch {
	case n < 0:
		n = math.MaxInt
	case n == 0:
		n = c.User.EventHistoryFetchLimit
	}

	out := []database.UserEventFoodLog{}

	if err := c.Db.LoadUserEventFoodLogsN(ctx, c.User.ID, n, in.Offset, &out); err != nil {
		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user event logs and their food")
		return nil, eventsLoadFailed()
	}

	if out == nil {
		out = []database.UserEventFoodLog{}
	}

	return out, nil
}

// listEventFoodLogsHTTP reads ?n= and ?offset=.
func listEventFoodLogsHTTP(r *http.Request) (ListEventFoodLogsIn, error) {

	var in ListEventFoodLogsIn
	query := r.URL.Query()

	if raw := query.Get("n"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return in, eventsRequestUnreadable()
		}
		in.N = n
	}

	if raw := query.Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil || offset < 0 {
			return in, eventsRequestUnreadable()
		}
		in.Offset = offset
	}

	return in, nil
}

// eventsRequestUnreadable answers paging values that cannot be read.
func eventsRequestUnreadable() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeEventsRequestUnreadable,
		"The request could not be read. Reload the page and try again.",
	)
}
