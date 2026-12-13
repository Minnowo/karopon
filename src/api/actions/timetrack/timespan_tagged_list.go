// list_tagged_timespans: tracked time with tags, newest first, a page at a time.

package timetrack

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strconv"

	"github.com/rs/zerolog/log"
)

// ListTaggedTimespansIn is a page of timespans.
type ListTaggedTimespansIn struct {
	N      int `json:"n,omitempty"      jsonschema:"How many; the user's history setting if left out, all if negative."`
	Offset int `json:"offset,omitempty" jsonschema:"How many of the newest to skip."`
}

// ListTaggedTimespans lists timespans with their tags, a page at a time.
var ListTaggedTimespans = action.NewWithHTTP(action.Spec{
	Name: string(database.PermListTaggedTimespans),
	Description: "List tracked time, newest first, with tags, a page at a time. A stop_time of 0 is a " +
		"running timer. summarize_timespans is shorter, by date range.",
}, listTaggedTimespansHTTP, listTaggedTimespans)

func listTaggedTimespans(
	ctx context.Context,
	c action.Call,
	in ListTaggedTimespansIn,
) ([]database.TaggedTimespan, error) {

	if in.Offset < 0 {
		return nil, timersRequestUnreadable()
	}

	out := []database.TaggedTimespan{}

	if err := c.Db.LoadUserTimespansWithTagsN(ctx, c.User.ID, historyCount(c.User, in.N), in.Offset, &out); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to read tagged timespans")
		return nil, timersLoadFailed()
	}

	if out == nil {
		out = []database.TaggedTimespan{}
	}

	return out, nil
}

// listTaggedTimespansHTTP reads ?n= and ?offset=.
func listTaggedTimespansHTTP(r *http.Request) (ListTaggedTimespansIn, error) {

	n, err := listTimespansHTTP(r)
	in := ListTaggedTimespansIn{N: n.N}

	if err != nil {
		return in, err
	}

	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil || offset < 0 {
			return in, timersRequestUnreadable()
		}
		in.Offset = offset
	}

	return in, nil
}
