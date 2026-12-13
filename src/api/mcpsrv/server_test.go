package mcpsrv

import (
	"encoding/json"
	"fmt"
	"karopon/src/api/actions"
	"karopon/src/api/userreg"
	v1 "karopon/src/api/v1"
	"karopon/src/database"
	"karopon/src/database/sqlite"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testServer is the real API and MCP server on an in-memory database holding the sample data.
type testServer struct {
	router *mux.Router
	reg    *userreg.UserRegistry
	userID int
}

func newTestServer(t *testing.T) *testServer {

	t.Helper()
	ctx := t.Context()

	db, err := sqlite.OpenSqliteDatabase(ctx, ":memory:")
	require.NoError(t, err)
	require.NoError(t, db.Migrate(ctx))

	user := database.NewDefaultTblUser("sample", []byte("x"))
	userID, err := db.AddUser(ctx, &user)
	require.NoError(t, err)
	require.NoError(t, database.CreateSampleData(ctx, db, "sample", database.DefaultSampleSeed, 60))

	reg := userreg.NewRegistry(db, []byte("test key"))
	api := &v1.APIV1{Db: db, UserReg: reg}
	r := mux.NewRouter()
	api.Register(r)
	New(r, reg, db, actions.All()).Register(r)

	return &testServer{router: r, reg: reg, userID: userID}
}

func (s *testServer) token(t *testing.T, scopes string) string {

	t.Helper()
	sc, err := database.ParseAccessScopes(scopes)
	require.NoError(t, err)
	secret, _, err := s.reg.NewAccessToken(t.Context(), s.userID, "test", sc, time.Time{})
	require.NoError(t, err)

	return secret
}

// rpc sends one JSON-RPC request to /mcp and returns the HTTP status and decoded result.
func (s *testServer) rpc(t *testing.T, token, method string, params any) (int, map[string]any) {

	t.Helper()

	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	require.NoError(t, err)

	req := httptest.NewRequest(
		http.MethodPost,
		"/mcp?token="+token+"&tz=America/Toronto",
		strings.NewReader(string(body)),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rr := httptest.NewRecorder()
	s.router.ServeHTTP(rr, req)

	var out map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &out)

	return rr.Code, out
}

// callTool calls a tool and returns its text and whether it is an error result.
func (s *testServer) callTool(t *testing.T, token, name string, args map[string]any) (string, bool) {

	t.Helper()

	code, out := s.rpc(t, token, "tools/call", map[string]any{"name": name, "arguments": args})
	require.Equal(t, http.StatusOK, code, out)
	res, ok := out["result"].(map[string]any)
	require.True(t, ok, "no result: %v", out)

	content, _ := res["content"].([]any)
	require.NotEmpty(t, content)
	text, _ := content[0].(map[string]any)["text"].(string)
	isErr, _ := res["isError"].(bool)

	return text, isErr
}

func TestMCPNeedsAToken(t *testing.T) {

	s := newTestServer(t)

	code, _ := s.rpc(t, "", "tools/list", map[string]any{})
	assert.Equal(t, http.StatusUnauthorized, code)

	code, _ = s.rpc(t, "kp_nope", "tools/list", map[string]any{})
	assert.Equal(t, http.StatusUnauthorized, code)
}

func TestMCPWorkoutTools(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "workout:read")

	code, out := s.rpc(t, tok, "tools/list", map[string]any{})
	require.Equal(t, http.StatusOK, code, out)
	tools, _ := out["result"].(map[string]any)["tools"].([]any)
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	assert.ElementsMatch(
		t,
		[]string{
			"get_settings", "summarize_workouts", "summarize_workout_runs", "summarize_exercise_history",
			"summarize_plans", "list_exercises", "list_workouts", "list_plans", "list_workout_runs",
			"get_exercise_history", "get_exercise_stats",
		},
		names,
	)

	text, isErr := s.callTool(t, tok, "get_settings", nil)
	require.False(t, isErr, text)
	assert.Contains(t, text, `"access":"workout:read"`)
	assert.Contains(t, text, `"time_zone":"America/Toronto"`)

	text, isErr = s.callTool(t, tok, "summarize_workout_runs", nil)
	require.False(t, isErr, text)
	var runs []runView
	require.NoError(t, json.Unmarshal([]byte(text), &runs))
	require.NotEmpty(t, runs)
	assert.NotEmpty(t, runs[0].Exercises)
	inPlan := false
	for _, r := range runs {
		inPlan = inPlan || r.Plan != ""
	}
	assert.True(t, inPlan, "runs done as part of a plan name it")
	for _, r := range runs {
		assert.GreaterOrEqual(t, r.Date, time.Now().AddDate(0, 0, -32).Format("2006-01-02"), "only the last 30 days")
	}

	text, isErr = s.callTool(
		t,
		tok,
		"summarize_exercise_history",
		map[string]any{"exercise": "Deadlift", "sessions": 2},
	)
	require.False(t, isErr, text)
	var hist historyView
	require.NoError(t, json.Unmarshal([]byte(text), &hist))
	assert.Equal(t, "deadlift", hist.Exercise)
	assert.Len(t, hist.Sessions, 2)
	assert.True(t, hist.MoreSessions)
	assert.Contains(t, hist.Heaviest, "kg")

	text, isErr = s.callTool(t, tok, "summarize_exercise_history", map[string]any{"exercise": "curls"})
	assert.True(t, isErr)
	assert.Contains(t, text, "deadlift", "lists the exercises there are")

	text, isErr = s.callTool(t, tok, "summarize_plans", nil)
	require.False(t, isErr, text)
	assert.Contains(
		t,
		text,
		`"name":"strength base","note":"deadlift up 2.5 kg a session","position":"week 4 of 6","next_workout":"deadlift day"`,
	)
	assert.Contains(t, text, `"position":"cycle 2, week 3 of 4"`)
}

func TestMCPToolsKeepToTheTokensScopes(t *testing.T) {

	s := newTestServer(t)

	code, out := s.rpc(t, s.token(t, "food:read"), "tools/call", map[string]any{"name": "list_workouts"})
	require.Equal(t, http.StatusOK, code)
	assert.Contains(t, fmt.Sprint(out["error"]), "not found", "a tool outside the token's scopes is not there")
}

func TestMCPReadTools(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "food:read,body:read,time:read,goals:read")

	text, isErr := s.callTool(t, tok, "summarize_food_logs", map[string]any{"totals_only": true})
	require.False(t, isErr, text)
	var food foodLogsView
	require.NoError(t, json.Unmarshal([]byte(text), &food))
	assert.NotEmpty(t, food.Days)
	assert.Empty(t, food.Logs, "totals only")
	assert.Positive(t, food.Days[0].Calories)

	text, isErr = s.callTool(
		t,
		tok,
		"summarize_food_logs",
		map[string]any{"from": time.Now().AddDate(0, 0, -2).Format("2006-01-02")},
	)
	require.False(t, isErr, text)
	require.NoError(t, json.Unmarshal([]byte(text), &food))
	assert.NotEmpty(t, food.Logs)
	assert.LessOrEqual(t, len(food.Days), 3)

	text, isErr = s.callTool(t, tok, "summarize_body_logs", nil)
	require.False(t, isErr, text)
	assert.Contains(t, text, `"values":[`)

	text, isErr = s.callTool(t, tok, "summarize_timespans", nil)
	require.False(t, isErr, text)
	assert.Contains(t, text, `"tags":[`)

	for _, name := range []string{"summarize_foods", "summarize_activities", "summarize_reminders", "summarize_goals"} {
		text, isErr = s.callTool(t, tok, name, nil)
		require.False(t, isErr, name+": "+text)
		assert.NotContains(t, text, "user_id", name)
		assert.True(t, strings.HasPrefix(text, "["), name)
	}

	text, isErr = s.callTool(t, tok, "summarize_food_logs", map[string]any{"from": "last week"})
	assert.True(t, isErr)
	assert.Contains(t, text, "YYYY-MM-DD")

}

// TestEveryToolDeclaresItsScope fails when a tool is added without s.add, which would hide it
// from every token.
func TestEveryToolDeclaresItsScope(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "food:write,body:write,workout:write,time:write,goals:write")

	code, out := s.rpc(t, tok, "tools/list", map[string]any{})
	require.Equal(t, http.StatusOK, code)
	listed, _ := out["result"].(map[string]any)["tools"].([]any)
	assert.Len(t, listed, 94, "every tool is listed for a token with every scope")
}

func TestMCPHidesToolsATokenCannotUse(t *testing.T) {

	s := newTestServer(t)

	code, out := s.rpc(t, s.token(t, "food:read"), "tools/list", map[string]any{})
	require.Equal(t, http.StatusOK, code)
	tools, _ := out["result"].(map[string]any)["tools"].([]any)
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	assert.ElementsMatch(t, []string{
		"get_settings", "summarize_food_logs", "summarize_foods", "list_foods", "list_events", "get_event",
		"list_event_logs", "list_event_food_logs", "list_data_sources", "search_data_source", "get_macro_stats",
		"get_event_log_stats",
	}, names)
}

// TestMCPListsToolsBySinglePermission checks that a tool is listed only when the token has every
// permission it uses: summarize_workouts reads exercises too, so the list_workouts permission alone is not enough.
func TestMCPListsToolsBySinglePermission(t *testing.T) {

	s := newTestServer(t)

	names := func(scopes string) []string {
		code, out := s.rpc(t, s.token(t, scopes), "tools/list", map[string]any{})
		require.Equal(t, http.StatusOK, code)
		tools, _ := out["result"].(map[string]any)["tools"].([]any)
		got := make([]string, 0, len(tools))
		for _, tool := range tools {
			got = append(got, tool.(map[string]any)["name"].(string))
		}

		return got
	}

	assert.ElementsMatch(t, []string{"get_settings", "delete_workout_run"}, names("delete_workout_run"))
	assert.ElementsMatch(t, []string{"get_settings", "list_workouts"}, names("list_workouts"))
	assert.ElementsMatch(t,
		[]string{
			"get_settings", "summarize_workouts", "log_workout_run", "list_exercises", "list_workouts",
			"create_workout_run",
		},
		names("list_workouts,list_exercises,create_workout_run"),
	)
}

func TestMCPWriteTools(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "food:write,body:write,workout:write,time:write")

	// A meal from saved foods; the macros come from the saved food.
	text, isErr := s.callTool(t, tok, "log_meal", map[string]any{
		"event": "mcp test snack", "when": "2026-12-01 15:30",
		"foods": []any{map[string]any{"name": "Egg - Medium", "amount": 2}},
	})
	require.False(t, isErr, text)
	var meal foodLogView
	require.NoError(t, json.Unmarshal([]byte(text), &meal))
	assert.Equal(t, "2026-12-01 15:30", meal.Date)
	assert.Equal(t, []string{"egg - medium 2 egg"}, meal.Foods)
	assert.InDelta(t, 11, meal.Protein, 0.01)

	text, isErr = s.callTool(t, tok, "log_meal", map[string]any{
		"event": "snack", "foods": []any{map[string]any{"name": "dragon fruit", "amount": 1}},
	})
	assert.True(t, isErr)
	assert.Contains(t, text, "summarize_foods")

	text, isErr = s.callTool(t, tok, "delete_meal", map[string]any{"id": meal.ID})
	require.False(t, isErr, text)
	text, _ = s.callTool(t, tok, "summarize_food_logs", map[string]any{"from": "2026-12-01", "to": "2026-12-01"})
	assert.NotContains(t, text, `"event":"mcp test snack"`)

	// Body measurements by name.
	text, isErr = s.callTool(t, tok, "log_body_measurements", map[string]any{"values": map[string]any{"Weight": 80.5}})
	require.False(t, isErr, text)
	var body bodyLogView
	require.NoError(t, json.Unmarshal([]byte(text), &body))
	assert.Equal(t, []string{"weight: 80.5 kg"}, body.Values)

	text, isErr = s.callTool(t, tok, "log_body_measurements", map[string]any{"values": map[string]any{"height": 180}})
	assert.True(t, isErr)
	assert.Contains(t, text, "weight", "lists the measurements there are")

	text, isErr = s.callTool(t, tok, "delete_body_log", map[string]any{"id": body.ID})
	require.False(t, isErr, text)

	// Time: a finished entry, then a running timer stopped by id.
	text, isErr = s.callTool(
		t,
		tok,
		"log_time",
		map[string]any{"tags": []any{"jp:reading"}, "minutes": 30, "note": "ch 4"},
	)
	require.False(t, isErr, text)
	var span timespanView
	require.NoError(t, json.Unmarshal([]byte(text), &span))
	assert.Equal(
		t,
		timespanView{ID: span.ID, Start: span.Start, Minutes: 30, Tags: []string{"jp:reading"}, Note: "ch 4"},
		span,
	)

	text, isErr = s.callTool(t, tok, "log_time", map[string]any{"tags": []any{"life:cleaning"}})
	require.False(t, isErr, text)
	require.NoError(t, json.Unmarshal([]byte(text), &span))
	assert.True(t, span.Running)

	text, isErr = s.callTool(t, tok, "stop_timer", map[string]any{"id": span.ID})
	require.False(t, isErr, text)
	var stopped []timespanView
	require.NoError(t, json.Unmarshal([]byte(text), &stopped))
	require.Len(t, stopped, 1)
	assert.False(t, stopped[0].Running)

	text, isErr = s.callTool(t, tok, "stop_timer", map[string]any{"id": span.ID})
	assert.True(t, isErr, text)

	text, isErr = s.callTool(t, tok, "log_time", map[string]any{"tags": []any{"reading"}})
	assert.True(t, isErr)
	assert.Contains(t, text, "namespace:name")

	// A workout run, set by set, then a note, then deleted.
	text, isErr = s.callTool(t, tok, "log_workout_run", map[string]any{
		"name": "deadlift day", "when": "2026-12-02 18:00", "minutes": 20,
		"exercises": []any{
			map[string]any{"name": "deadlift", "sets": []any{
				map[string]any{"reps": 5, "weight": 100}, map[string]any{"reps": 5, "weight": 105},
			}},
			map[string]any{"name": "plank", "sets": []any{map[string]any{"seconds": 45}}},
		},
	})
	require.False(t, isErr, text)
	var run runView
	require.NoError(t, json.Unmarshal([]byte(text), &run))
	assert.Equal(t, "2026-12-02 18:00", run.Date)
	assert.Equal(t, 20, run.Minutes)
	assert.Equal(t, []exerciseView{
		{Name: "deadlift", Unit: "kg", Targets: []string{"5 x 100", "5 x 105"}, Done: []string{"5 x 100", "5 x 105"}},
		{Name: "plank", Target: "45s", Done: []string{"45s"}},
	}, run.Exercises)

	text, isErr = s.callTool(t, tok, "set_workout_run_note", map[string]any{"id": run.ID, "note": "felt strong"})
	require.False(t, isErr, text)
	assert.Contains(t, text, `"note":"felt strong"`)
	assert.Contains(t, text, `"5 x 105"`, "the sets are kept")

	text, isErr = s.callTool(t, tok, "delete_workout_run", map[string]any{"id": run.ID})
	require.False(t, isErr, text)

	text, isErr = s.callTool(t, tok, "log_workout_run", map[string]any{
		"name": "x", "exercises": []any{map[string]any{"name": "curls", "sets": []any{map[string]any{"reps": 5}}}},
	})
	assert.True(t, isErr)
	assert.Contains(t, text, "deadlift")
}

func TestMCPLimits(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "food:read,workout:write")

	text, isErr := s.callTool(t, tok, "summarize_food_logs", map[string]any{"from": "2015-01-01"})
	assert.True(t, isErr)
	assert.Contains(t, text, "at most a year")

	// Timed sets longer than the minutes given stretch the run instead of running past its end.
	text, isErr = s.callTool(t, tok, "log_workout_run", map[string]any{
		"name": "plank test", "minutes": 1,
		"exercises": []any{map[string]any{"name": "plank", "sets": []any{
			map[string]any{"seconds": 90}, map[string]any{"seconds": 90},
		}}},
	})
	require.False(t, isErr, text)
	var run runView
	require.NoError(t, json.Unmarshal([]byte(text), &run))
	assert.Equal(t, 3, run.Minutes)
	assert.Equal(t, []string{"90s", "90s"}, run.Exercises[0].Done)
}
