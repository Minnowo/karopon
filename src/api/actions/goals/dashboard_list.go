// list_dashboards: the saved views of the stats page.

package goals

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListDashboards lists the user's stats views.
var ListDashboards = action.New(action.Spec{
	Name:        string(database.PermListDashboards),
	Description: "List the user's saved stats views, each a name and its charts as the stats page's JSON.",
}, listDashboards)

func listDashboards(ctx context.Context, c action.Call, _ struct{}) ([]database.TblUserDashboard, error) {

	out := []database.TblUserDashboard{}

	if err := c.Db.LoadUserDashboards(ctx, c.User.ID, &out); err != nil {

		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to read dashboards")

		return nil, action.Internal(
			api.CodeDashboardLoadFailed,
			"Your dashboards could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.TblUserDashboard{}
	}

	return out, nil
}
