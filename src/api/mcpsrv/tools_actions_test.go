// Tests for actions served as MCP tools.

package mcpsrv

import (
	"encoding/json"
	"karopon/src/api/actions"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExerciseActionsAsTools(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "workout:write")

	text, isErr := s.callTool(t, tok, "create_exercise", map[string]any{"name": "  Zercher squat ", "note": "elbows"})
	require.False(t, isErr, text)

	var made struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	require.NoError(t, json.Unmarshal([]byte(text), &made))
	assert.Positive(t, made.ID)
	assert.Equal(t, "Zercher squat", made.Name, "the name is trimmed")

	text, isErr = s.callTool(t, tok, "update_exercise", map[string]any{"id": made.ID, "name": "Zercher"})
	require.False(t, isErr, text)
	assert.Equal(t, "Done.", text)

	text, isErr = s.callTool(t, tok, "list_exercises", nil)
	require.False(t, isErr, text)
	assert.Contains(t, text, `"name":"Zercher"`)

	text, isErr = s.callTool(t, tok, "create_exercise", map[string]any{"name": " "})
	assert.True(t, isErr)
	assert.Contains(t, text, "name: Enter a name for the exercise.", "field problems are spelled out")

	text, isErr = s.callTool(t, tok, "delete_exercise", map[string]any{"id": made.ID})
	require.False(t, isErr, text)
	text, _ = s.callTool(t, tok, "list_exercises", nil)
	assert.NotContains(t, text, `"id":`+strconv.Itoa(made.ID)+`,`)
}

// TestActionToolsCheckPermissions calls a tool the token cannot see, by name: it must be refused
// and change nothing.
func TestActionToolsCheckPermissions(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "workout:read")

	code, out := s.rpc(t, tok, "tools/call", map[string]any{"name": "create_exercise", "arguments": map[string]any{
		"name": "Sneaky",
	}})
	require.Equal(t, http.StatusOK, code)
	assert.Contains(t, out, "error", "a hidden tool cannot be called")

	text, _ := s.callTool(t, tok, "list_exercises", nil)
	assert.NotContains(t, text, "Sneaky")
}

func TestActionToolHints(t *testing.T) {

	s := newTestServer(t)

	code, out := s.rpc(t, s.token(t, "workout:write"), "tools/list", map[string]any{})
	require.Equal(t, http.StatusOK, code)
	tools, _ := out["result"].(map[string]any)["tools"].([]any)

	hints := map[string]map[string]any{}
	for _, tool := range tools {
		m := tool.(map[string]any)
		a, _ := m["annotations"].(map[string]any)
		hints[m["name"].(string)] = a
	}

	assert.Equal(t, true, hints["list_exercises"]["readOnlyHint"])
	assert.Equal(t, false, hints["create_exercise"]["destructiveHint"])
	assert.Equal(t, true, hints["delete_exercise"]["destructiveHint"])
}

func TestEveryActionIsDescribed(t *testing.T) {

	for _, act := range actions.All() {
		assert.NotEmpty(t, act.Description, act.Name)
		assert.NotEmpty(t, act.Perms, act.Name)

		var schema map[string]any
		require.NoError(t, json.Unmarshal(act.Schema, &schema), act.Name)
		assert.Equal(t, "object", schema["type"], "%s has no input schema", act.Name)
	}
}
