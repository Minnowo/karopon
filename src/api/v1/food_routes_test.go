// Tests for the food routes on a real database: logging an event with saved foods, the paging of
// logged events, and that an event can only be changed by its owner.

package v1

import (
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/api/actions/food"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventLogRoundTrip(t *testing.T) {

	a, _ := newSqliteAPI(t)

	rr := sendAsUser(
		t,
		a.serve(food.CreateFood).ServeHTTP,
		`{"name":"Oats","unit":"g","portion":100,"carb":60,"fibre":10}`,
	)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	rr = sendAsUser(t, a.serve(food.CreateEventLog).ServeHTTP,
		`{"event":{"name":" breakfast "},"foods":[{"name":"Oats","unit":"g","portion":50,"carb":30,"fibre":5}]}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	var logged database.UserEventFoodLog
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &logged))
	assert.Equal(t, "breakfast", logged.Eventlog.Event)
	assert.InDelta(t, 30, logged.TotalCarb, 0)
	assert.InDelta(t, 25, logged.Eventlog.NetCarbs, 0)

	rr = sendAsUser(t, a.serve(food.CreateEventLog).ServeHTTP,
		`{"event":{"name":"lunch"},"foods":[{"name":"Toast","unit":"slice","portion":1}]}`)
	require.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Equal(t, []string{"#/foods/0/name"}, problemPointers(t, rr))
	assert.Equal(t, []api.ErrorCode{api.CodeEventFoodNotSaved}, problemCodes(t, rr))

	id := strconv.Itoa(logged.Eventlog.ID)
	rr = sendAsUser(t, a.serve(food.UpdateEventFoodLog).ServeHTTP,
		`{"eventlog":{"id":`+id+`,"event":"brunch"},"foodlogs":[{"name":"Oats","unit":"g","portion":100,"carb":60}]}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	var updated database.UserEventFoodLog
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &updated))
	require.Len(t, updated.Foodlogs, 1)
	assert.Positive(t, updated.Foodlogs[0].ID, "the answer's foods carry their new ids, which the page keys rows by")
	assert.InDelta(t, 60, updated.TotalCarb, 0)

	rr = getAsUser(t, a.serve(food.ListEventFoodLogs).ServeHTTP)
	var list []database.UserEventFoodLog
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &list))
	require.Len(t, list, 1)
	assert.Equal(t, "brunch", list[0].Eventlog.Event)
	assert.InDelta(t, 60, list[0].TotalCarb, 0)
}

// TestUpdateEventLogOfAnotherUser checks that a user cannot write foods into another user's event
// by its id: the database replaces foods without checking the owner.
func TestUpdateEventLogOfAnotherUser(t *testing.T) {

	a, db := newSqliteAPI(t)

	rr := sendAsUser(t, a.serve(food.CreateFood).ServeHTTP, `{"name":"Oats","unit":"g","portion":1}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = sendAsUser(t, a.serve(food.CreateEventLog).ServeHTTP,
		`{"event":{"name":"breakfast"},"foods":[{"name":"Oats","unit":"g","portion":40}]}`)
	require.Equal(t, http.StatusOK, rr.Code)
	var logged database.UserEventFoodLog
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &logged))

	bob := database.NewDefaultTblUser("bob", []byte("x"))
	bobID, err := db.AddUser(t.Context(), &bob)
	require.NoError(t, err)
	bob.ID = bobID

	body := `{"eventlog":{"id":` + strconv.Itoa(logged.Eventlog.ID) + `,"event":"mine"},"foodlogs":[]}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req = auth.PutUser(req, &bob)
	rr = httptest.NewRecorder()
	a.serve(food.UpdateEventFoodLog).ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code, rr.Body.String())
	assert.Equal(t, api.CodeEventNotFound, decodeProblem(t, rr).Code)

	var still database.UserEventFoodLog
	require.NoError(t, db.LoadUserEventFoodLog(t.Context(), 1, logged.Eventlog.ID, &still))
	assert.Equal(t, "breakfast", still.Eventlog.Event)
	assert.Len(t, still.Foodlogs, 1, "alice's foods are untouched")
}

func TestListEventFoodLogsPaging(t *testing.T) {

	a, _ := newSqliteAPI(t)
	list := a.serve(food.ListEventFoodLogs).ServeHTTP

	for _, q := range []string{"", "?n=0", "?n=-1", "?n=2&offset=1"} {
		rr := getAsUser(t, withQuery(list, q))
		require.Equal(t, http.StatusOK, rr.Code, q)
		assert.JSONEq(t, `[]`, rr.Body.String(), q)
	}

	for _, q := range []string{"?n=x", "?offset=-1"} {
		rr := getAsUser(t, withQuery(list, q))
		require.Equal(t, http.StatusBadRequest, rr.Code, q)
		assert.Equal(t, api.CodeEventsRequestUnreadable, decodeProblem(t, rr).Code, q)
	}
}

func TestDeleteEventLogAndCharts(t *testing.T) {

	a, _ := newSqliteAPI(t)

	rr := sendAsUser(t, a.serve(food.CreateFood).ServeHTTP, `{"name":"Oats","unit":"g","portion":1,"carb":0.6}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = sendAsUser(t, a.serve(food.CreateEventLog).ServeHTTP,
		`{"event":{"name":"breakfast"},"blood_glucose":6,"foods":[{"name":"Oats","unit":"g","portion":50,"carb":30}]}`)
	require.Equal(t, http.StatusOK, rr.Code)
	var logged database.UserEventFoodLog
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &logged))

	week := `{"start":"now-7d","end":"now","groupby":"DAY","aggregate":"SUM","timezone":"UTC"}`
	for _, act := range []*action.Action{food.GetMacroStats, food.GetEventLogStats} {
		rr = sendAsUser(t, a.serve(act).ServeHTTP, week)
		require.Equal(t, http.StatusOK, rr.Code, act.Name)
		assert.NotEqual(t, "[]\n", rr.Body.String(), "%s has today's event", act.Name)
	}

	rr = sendAsUser(t, a.serve(food.DeleteEventLog).ServeHTTP, `{"id":0}`)
	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeEventNotFound, decodeProblem(t, rr).Code)

	rr = sendAsUser(t, a.serve(food.DeleteEventLog).ServeHTTP, `{"id":`+strconv.Itoa(logged.Eventlog.ID)+`}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = getAsUser(t, a.serve(food.ListEventLogs).ServeHTTP)
	assert.JSONEq(t, `[]`, rr.Body.String())
}
