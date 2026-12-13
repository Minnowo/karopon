// create_dashboard: save a stats view.

package goals

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// CreateDashboard adds a stats view and answers with it.
var CreateDashboard = action.New(action.Spec{
	Name:        string(database.PermCreateDashboard),
	Description: "Save a stats view: a name and its charts, in the JSON list_dashboards shows.",
}, createDashboard)

func createDashboard(ctx context.Context, c action.Call, in DashboardIn) (database.TblUserDashboard, error) {

	d, err := buildDashboard(c.User.ID, 0, in)
	if err != nil {
		return d, err
	}

	id, err := c.Db.AddUserDashboard(ctx, &d)
	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to add a dashboard")
		return d, dashboardSaveFailed()
	}

	d.ID = id

	return d, nil
}
