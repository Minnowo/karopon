// What the dashboard (saved stats view) actions take, and the checks a view must pass. A view is a
// name and the stats page's own description of its charts.

package goals

import (
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"
)

// DashboardIn is a saved stats view.
type DashboardIn struct {
	ID   int    `json:"id,omitempty" jsonschema:"The view's id; only for update."`
	Name string `json:"name"         jsonschema:"The view's name."`
	Data string `json:"data"         jsonschema:"The view's charts, as JSON the stats page writes; see list_dashboards."`
}

// buildDashboard checks a stats view, which needs a name, and makes the row to store.
func buildDashboard(userID int, id int, in DashboardIn) (database.TblUserDashboard, error) {

	d := database.TblUserDashboard{ID: id, UserID: userID, Name: strings.TrimSpace(in.Name), Data: in.Data}

	if d.Name == "" {
		return d, action.Invalid(api.FieldProblem{
			Pointer: "#/name", Code: api.CodeDashboardNameRequired, Detail: "Enter a name for the view.",
		})
	}

	return d, nil
}

// dashboardNotFound answers a view id that cannot be one of the user's.
func dashboardNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeDashboardNotFound,
		"This view could not be found. Reload the page and try again.",
	)
}

// dashboardSaveFailed answers a view the database could not save.
func dashboardSaveFailed() error {
	return action.Internal(api.CodeDashboardSaveFailed, "The dashboard could not be saved. Try again.")
}
