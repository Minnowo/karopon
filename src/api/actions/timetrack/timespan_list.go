// list_timespans: tracked time, newest first, without tags.

package timetrack

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"
	"math"
	"net/http"
	"strconv"

	"github.com/rs/zerolog/log"
)

// ListTimespansIn is how many timespans to give.
type ListTimespansIn struct {
	N int `json:"n,omitempty" jsonschema:"How many; the user's history setting if left out, all if negative."`
}

// ListTimespans lists the newest timespans, without tags.
var ListTimespans = action.NewWithHTTP(action.Spec{
	Name:        string(database.PermListTimespans),
	Description: "List tracked time, newest first, without tags. A stop_time of 0 is a running timer.",
}, listTimespansHTTP, listTimespans)

func listTimespans(ctx context.Context, c action.Call, in ListTimespansIn) ([]database.TblUserTimespan, error) {

	out := []database.TblUserTimespan{}

	if err := c.Db.LoadUserTimespansN(ctx, c.User.ID, historyCount(c.User, in.N), &out); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to read timespans")
		return nil, timersLoadFailed()
	}

	if out == nil {
		out = []database.TblUserTimespan{}
	}

	return out, nil
}

// historyCount is how many timespans to give for n: the user's history setting for 0, all for a
// negative n.
func historyCount(user *database.TblUser, n int) int {

	switch {
	case n == 0:
		return user.TimespanHistoryFetchLimit
	case n < 0:
		return math.MaxInt
	default:
		return n
	}
}

// listTimespansHTTP reads ?n=.
func listTimespansHTTP(r *http.Request) (ListTimespansIn, error) {

	var in ListTimespansIn

	if raw := r.URL.Query().Get("n"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return in, timersRequestUnreadable()
		}
		in.N = n
	}

	return in, nil
}
