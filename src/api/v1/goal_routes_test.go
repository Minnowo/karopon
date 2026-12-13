// Tests for the goal and dashboard routes on a real database.

package v1

import (
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/api/actions/goals"
	"karopon/src/database"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const calorieGoal = `"target_value":2000,"target_col":"CALORIES","aggregation_type":"SUM",` +
	`"value_comparison":"LESS_THAN","time_expr":"DAILY"`

func TestGoalRoundTrip(t *testing.T) {

	a, _ := newSqliteAPI(t)

	rr := sendAsUser(t, a.serve(goals.CreateGoal).ServeHTTP, `{"name":" Calories ",`+calorieGoal+`}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	var goal database.TblUserGoal
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &goal))
	assert.Equal(t, "Calories", goal.Name)

	rr = sendAsUser(t, a.serve(goals.CreateGoal).ServeHTTP, `{"name":"Calories",`+calorieGoal+`}`)
	require.Equal(t, http.StatusConflict, rr.Code)
	assert.Equal(t, api.CodeGoalAlreadyExists, decodeProblem(t, rr).Code)

	id := strconv.Itoa(goal.ID)
	rr = sendAsUser(t, a.serve(goals.UpdateGoal).ServeHTTP, `{"id":`+id+`,"name":"Fewer calories",`+calorieGoal+`}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Empty(t, rr.Body.String(), "an update answers with nothing")

	rr = getAsUser(t, a.serve(goals.ListGoals).ServeHTTP)
	assert.Contains(t, rr.Body.String(), "Fewer calories")

	rr = sendAsUser(t, a.serve(goals.UpdateGoal).ServeHTTP, `{"id":999,"name":"x",`+calorieGoal+`}`)
	require.Equal(t, http.StatusBadRequest, rr.Code, "a goal that is not the user's is not found")
	assert.Equal(t, api.CodeGoalNotFound, decodeProblem(t, rr).Code)

	rr = sendAsUser(t, a.serve(goals.DeleteGoal).ServeHTTP, `{"id":0}`)
	assert.Equal(t, http.StatusBadRequest, rr.Code)

	rr = sendAsUser(t, a.serve(goals.DeleteGoal).ServeHTTP, `{"id":`+id+`}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = getAsUser(t, a.serve(goals.ListGoals).ServeHTTP)
	assert.JSONEq(t, `[]`, rr.Body.String())
}

func TestDashboardRoundTrip(t *testing.T) {

	a, _ := newSqliteAPI(t)

	rr := sendAsUser(t, a.serve(goals.CreateDashboard).ServeHTTP, `{"name":" Weekly ","data":"[]"}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	var d database.TblUserDashboard
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &d))
	assert.Equal(t, "Weekly", d.Name)

	id := strconv.Itoa(d.ID)
	rr = sendAsUser(t, a.serve(goals.UpdateDashboard).ServeHTTP, `{"id":`+id+`,"name":" ","data":"[]"}`)
	require.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Equal(t, []api.ErrorCode{api.CodeDashboardNameRequired}, problemCodes(t, rr))

	rr = sendAsUser(t, a.serve(goals.UpdateDashboard).ServeHTTP, `{"id":`+id+`,"name":"Monthly","data":"[1]"}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	rr = getAsUser(t, a.serve(goals.ListDashboards).ServeHTTP)
	assert.Contains(t, rr.Body.String(), `"name":"Monthly"`)

	for _, act := range []*action.Action{goals.UpdateDashboard, goals.DeleteDashboard} {
		rr = sendAsUser(t, a.serve(act).ServeHTTP, `{"name":"x","data":"[]"}`)
		require.Equal(t, http.StatusBadRequest, rr.Code, act.Name)
		assert.Equal(t, api.CodeDashboardNotFound, decodeProblem(t, rr).Code, act.Name)
	}

	rr = sendAsUser(t, a.serve(goals.DeleteDashboard).ServeHTTP, `{"id":`+id+`}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = getAsUser(t, a.serve(goals.ListDashboards).ServeHTTP)
	assert.JSONEq(t, `[]`, rr.Body.String())
}
