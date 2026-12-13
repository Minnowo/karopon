// list_data_sources: the food databases the server can search for nutrition.

package food

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListDataSources lists the food databases.
var ListDataSources = action.New(action.Spec{
	Name:        string(database.PermListDataSources),
	Description: "List the food databases this server can search for nutrition, with their ids.",
}, listDataSources)

func listDataSources(ctx context.Context, c action.Call, _ struct{}) ([]database.TblDataSource, error) {

	out := []database.TblDataSource{}

	if err := c.Db.LoadDataSources(ctx, &out); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read data sources")

		return nil, action.Internal(
			api.CodeDataSourceLoadFailed,
			"The food data sources could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.TblDataSource{}
	}

	return out, nil
}
