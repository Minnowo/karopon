// search_data_source: foods in a food database with names like a search.

package food

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

// maxSearchLen caps a food search, in bytes.
const maxSearchLen = 255

// SearchDataSourceIn is a search of one food database.
type SearchDataSourceIn struct {
	ID    int    `json:"id"    jsonschema:"The food database's id, from list_data_sources."`
	Query string `json:"query" jsonschema:"What to search for, 1 to 255 characters."`
}

// SearchDataSource answers the foods of a food database named like the search.
var SearchDataSource = action.NewWithHTTP(action.Spec{
	Name:        string(database.PermSearchDataSource),
	Description: "Search a food database for foods named like the query, with their nutrition.",
}, searchDataSourceHTTP, searchDataSource)

func searchDataSource(ctx context.Context, c action.Call, in SearchDataSourceIn) ([]database.TblDataSourceFood, error) {

	query := strings.TrimSpace(in.Query)

	if query == "" || len(query) > maxSearchLen {
		return nil, action.Failed(
			http.StatusBadRequest,
			api.CodeDataSourceQueryLength,
			"Search for something between 1 and 255 characters long.",
		)
	}

	out := []database.TblDataSourceFood{}

	if err := c.Db.LoadDataSourceFoodBySimilarName(ctx, in.ID, query, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Int("dataSourceID", in.ID).Str("query", query).
			Msg("failed to read data source food")

		return nil, action.Internal(api.CodeDataSourceSearchFailed, "The search failed. Try again.")
	}

	if out == nil {
		out = []database.TblDataSourceFood{}
	}

	return out, nil
}

// searchDataSourceHTTP reads the database id and the search from the path.
func searchDataSourceHTTP(r *http.Request) (SearchDataSourceIn, error) {

	vars := mux.Vars(r)

	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		return SearchDataSourceIn{}, action.Failed(
			http.StatusBadRequest,
			api.CodeDataSourceRequestUnreadable,
			"The request could not be read. Reload the page and try again.",
		)
	}

	query, ok := vars["query"]
	if !ok {
		return SearchDataSourceIn{}, action.Failed(
			http.StatusBadRequest,
			api.CodeDataSourceQueryRequired,
			"Enter something to search for.",
		)
	}

	return SearchDataSourceIn{ID: id, Query: query}, nil
}
