// delete_dashboard: remove a stats view.

package goals

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// DeleteDashboardIn names the view to delete.
type DeleteDashboardIn struct {
	ID int `json:"id" jsonschema:"The view's id, from list_dashboards."`
}

// DeleteDashboard removes a stats view.
var DeleteDashboard = action.New(action.Spec{
	Name:        string(database.PermDeleteDashboard),
	Description: "Delete a saved stats view.",
}, deleteDashboard)

func deleteDashboard(ctx context.Context, c action.Call, in DeleteDashboardIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, dashboardNotFound()
	}

	if err := c.Db.DeleteUserDashboard(ctx, c.User.ID, in.ID); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Int("dashboardID", in.ID).Msg("failed to delete a dashboard")
		return action.None{}, action.Internal(
			api.CodeDashboardDeleteFailed,
			"The dashboard could not be deleted. Try again.",
		)
	}

	return action.None{}, nil
}
