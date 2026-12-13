// update_dashboard: change a stats view.

package goals

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// UpdateDashboard replaces a stats view.
var UpdateDashboard = action.New(action.Spec{
	Name:        string(database.PermUpdateDashboard),
	Description: "Replace a stats view's name and charts.",
}, updateDashboard)

func updateDashboard(ctx context.Context, c action.Call, in DashboardIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, dashboardNotFound()
	}

	d, err := buildDashboard(c.User.ID, in.ID, in)
	if err != nil {
		return action.None{}, err
	}

	if err := c.Db.UpdateUserDashboard(ctx, &d); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("dashboardID", in.ID).Msg("failed to update a dashboard")
		return action.None{}, dashboardSaveFailed()
	}

	return action.None{}, nil
}
