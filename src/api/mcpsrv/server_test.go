package mcpsrv

import (
	"encoding/json"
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
	New(r, reg).Register(r)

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
			"get_settings", "list_workouts", "list_workout_runs", "get_exercise_history", "list_plans",
			"list_food_logs", "list_foods", "list_body_logs", "list_timespans", "list_activities", "list_reminders",
			"list_goals",
		},
		names,
	)

	text, isErr := s.callTool(t, tok, "get_settings", nil)
	require.False(t, isErr, text)
	assert.Contains(t, text, `"access":"workout:read"`)
	assert.Contains(t, text, `"time_zone":"America/Toronto"`)

	text, isErr = s.callTool(t, tok, "list_workout_runs", nil)
	require.False(t, isErr, text)
	var runs []runView
	require.NoError(t, json.Unmarshal([]byte(text), &runs))
	require.NotEmpty(t, runs)
	assert.NotEmpty(t, runs[0].Exercises)
	for _, r := range runs {
		assert.GreaterOrEqual(t, r.Date, time.Now().AddDate(0, 0, -32).Format("2006-01-02"), "only the last 30 days")
	}

	text, isErr = s.callTool(t, tok, "get_exercise_history", map[string]any{"exercise": "Deadlift", "sessions": 2})
	require.False(t, isErr, text)
	var hist historyView
	require.NoError(t, json.Unmarshal([]byte(text), &hist))
	assert.Equal(t, "deadlift", hist.Exercise)
	assert.Len(t, hist.Sessions, 2)
	assert.True(t, hist.MoreSessions)
	assert.Contains(t, hist.Heaviest, "kg")

	text, isErr = s.callTool(t, tok, "get_exercise_history", map[string]any{"exercise": "curls"})
	assert.True(t, isErr)
	assert.Contains(t, text, "deadlift", "lists the exercises there are")

	text, isErr = s.callTool(t, tok, "list_plans", nil)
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
	tok := s.token(t, "food:read")

	text, isErr := s.callTool(t, tok, "list_workouts", nil)
	assert.True(t, isErr)
	assert.Contains(t, text, "not allowed")
}

func TestMCPReadTools(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "food:read,body:read,time:read,goals:read")

	text, isErr := s.callTool(t, tok, "list_food_logs", map[string]any{"totals_only": true})
	require.False(t, isErr, text)
	var food foodLogsView
	require.NoError(t, json.Unmarshal([]byte(text), &food))
	assert.NotEmpty(t, food.Days)
	assert.Empty(t, food.Logs, "totals only")
	assert.Positive(t, food.Days[0].Calories)

	text, isErr = s.callTool(
		t,
		tok,
		"list_food_logs",
		map[string]any{"from": time.Now().AddDate(0, 0, -2).Format("2006-01-02")},
	)
	require.False(t, isErr, text)
	require.NoError(t, json.Unmarshal([]byte(text), &food))
	assert.NotEmpty(t, food.Logs)
	assert.LessOrEqual(t, len(food.Days), 3)

	text, isErr = s.callTool(t, tok, "list_body_logs", nil)
	require.False(t, isErr, text)
	assert.Contains(t, text, `"values":[`)

	text, isErr = s.callTool(t, tok, "list_timespans", nil)
	require.False(t, isErr, text)
	assert.Contains(t, text, `"tags":[`)

	for _, name := range []string{"list_foods", "list_activities", "list_reminders", "list_goals"} {
		text, isErr = s.callTool(t, tok, name, nil)
		require.False(t, isErr, name+": "+text)
		assert.NotContains(t, text, "user_id", name)
		assert.True(t, strings.HasPrefix(text, "["), name)
	}

	text, isErr = s.callTool(t, tok, "list_food_logs", map[string]any{"from": "last week"})
	assert.True(t, isErr)
	assert.Contains(t, text, "YYYY-MM-DD")

	text, isErr = s.callTool(t, s.token(t, "food:read"), "list_body_logs", nil)
	assert.True(t, isErr)
	assert.Contains(t, text, "not allowed")
}
