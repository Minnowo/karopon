// search_tags: the user's tags in a category whose names are like a search, for the tag picker.

package timetrack

import (
	"context"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/rs/zerolog/log"
)

// maxTagSearchLength caps a tag search and its category, in bytes.
const maxTagSearchLength = 128

// defaultTagSearchLimit is how many tags a search gives when it asks for none in particular.
const defaultTagSearchLimit = 30

// SearchTagsIn is a tag search.
type SearchTagsIn struct {
	Namespace string `json:"namespace"   jsonschema:"The category to search in."`
	S         string `json:"s,omitempty" jsonschema:"Part of the name; empty gives every tag in the category."`
	N         int    `json:"n,omitempty" jsonschema:"How many to give; 30 if left out, all if negative."`
}

// SearchTags answers the tags of a category named like the search.
var SearchTags = action.NewWithHTTP(action.Spec{
	Name:        string(database.PermSearchTags),
	Description: "Search the user's tags in one category by part of the name.",
}, searchTagsHTTP, searchTags)

func searchTags(ctx context.Context, c action.Call, in SearchTagsIn) ([]database.TblUserTag, error) {

	namespace := strings.TrimSpace(in.Namespace)
	query := strings.TrimSpace(in.S)

	if namespace == "" || len(namespace) > maxTagSearchLength {
		return nil, action.Failed(
			http.StatusBadRequest,
			api.CodeTagRequestUnreadable,
			"The request could not be read. Reload the page and try again.",
		)
	}

	if len(query) > maxTagSearchLength {
		return nil, &action.Error{Problem: api.Problem{
			Title:  http.StatusText(http.StatusBadRequest),
			Status: http.StatusBadRequest,
			Code:   api.CodeTagSearchTooLong,
			Params: api.Params{"max": maxTagSearchLength},
			Detail: fmt.Sprintf("Search for at most %d characters.", maxTagSearchLength),
		}}
	}

	limit := in.N
	switch {
	case limit == 0:
		limit = defaultTagSearchLimit
	case limit < 0:
		limit = math.MaxInt
	}

	out := []database.TblUserTag{}

	if err := c.Db.LoadUserNamespaceTagsLikeN(ctx, c.User.ID, namespace, query, limit, &out); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to search user tags")
		return nil, action.Internal(api.CodeTagSearchFailed, "The tag search failed. Try again.")
	}

	if out == nil {
		out = []database.TblUserTag{}
	}

	return out, nil
}

// searchTagsHTTP reads ?namespace=, ?s= and ?n=. An n that is not a number, like none, means all.
func searchTagsHTTP(r *http.Request) (SearchTagsIn, error) {

	query := r.URL.Query()
	in := SearchTagsIn{Namespace: query.Get("namespace"), S: query.Get("s"), N: -1}

	if n, err := strconv.Atoi(strings.TrimSpace(query.Get("n"))); err == nil {
		in.N = n
	}

	return in, nil
}
