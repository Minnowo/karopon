// Tests for actions served as MCP tools.

package mcpsrv

import (
	"encoding/json"
	"karopon/src/api/actions"
	"karopon/src/api/actions/food"
	"karopon/src/api/actions/workout"
	"karopon/src/database"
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

// TestWorkoutActionsAsTools builds a workout the way an AI would: steps with only the fields their
// kind uses, then reads it back, changes one set and sends it all back.
func TestWorkoutActionsAsTools(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "workout:write")

	text, isErr := s.callTool(t, tok, "create_exercise", map[string]any{"name": "Goblet squat"})
	require.False(t, isErr, text)
	var ex struct {
		ID int `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(text), &ex))

	text, isErr = s.callTool(t, tok, "create_workout", map[string]any{
		"name": "Legs",
		"structure": map[string]any{"sets": []any{
			map[string]any{
				"rounds": 3,
				"steps": []any{
					map[string]any{"exercise_id": ex.ID, "kind": "weighted", "reps": 10, "weight": 24, "unit": "kg"},
				},
			},
		}},
	})
	require.False(t, isErr, text)

	var made workout.Workout
	require.NoError(t, json.Unmarshal([]byte(text), &made))
	assert.Equal(t, 3, made.Structure.Sets[0].Rounds)
	assert.True(t, made.Structure.Cues.Beeps, "a new workout gets the default cues")

	text, isErr = s.callTool(t, tok, "list_workouts", nil)
	require.False(t, isErr, text)
	var list []workout.Workout
	require.NoError(t, json.Unmarshal([]byte(text), &list))

	var sent map[string]any
	for _, w := range list {
		if w.ID == made.ID {
			w.Structure.Sets[0].Steps[0].Reps = 12
			b, err := json.Marshal(w)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(b, &sent))
		}
	}
	require.NotNil(t, sent, "the new workout is listed")

	text, isErr = s.callTool(t, tok, "update_workout", sent)
	require.False(t, isErr, "what list_workouts gives is what update_workout takes: %s", text)

	text, _ = s.callTool(t, tok, "summarize_workouts", nil)
	assert.Contains(t, text, "Goblet squat: 12 x 24 kg")

	text, isErr = s.callTool(t, tok, "create_workout", map[string]any{"name": "Empty", "structure": map[string]any{}})
	assert.True(t, isErr)
	assert.Contains(t, text, "This workout is empty.")
}

// TestPlanActionsAsTools builds a plan on a new workout the way an AI would, reads it back, sends
// it back changed, moves it on and checks the summary.
func TestPlanActionsAsTools(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "workout:write")

	text, isErr := s.callTool(t, tok, "create_exercise", map[string]any{"name": "Front squat"})
	require.False(t, isErr, text)
	var ex struct {
		ID int `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(text), &ex))

	text, isErr = s.callTool(t, tok, "create_workout", map[string]any{
		"name": "Squat day",
		"structure": map[string]any{"sets": []any{
			map[string]any{
				"steps": []any{
					map[string]any{"exercise_id": ex.ID, "kind": "weighted", "reps": 5, "weight": 80, "unit": "kg"},
				},
			},
		}},
	})
	require.False(t, isErr, text)
	var w workout.Workout
	require.NoError(t, json.Unmarshal([]byte(text), &w))

	text, isErr = s.callTool(t, tok, "create_plan", map[string]any{
		"name": "Squat block",
		"structure": map[string]any{
			"weeks": 3,
			"slots": []any{map[string]any{"workout_id": w.ID, "changes": []any{
				map[string]any{"week": 2, "exercise_id": ex.ID, "nth": 1, "weight_pct": 80},
			}}},
			"tms":   []any{map[string]any{"exercise_id": ex.ID, "weight": 100, "unit": "kg"}},
			"rules": []any{map[string]any{"exercise_id": ex.ID, "kind": "linear", "step": 2.5, "unit": "kg"}},
		},
	})
	require.False(t, isErr, text)
	var made workout.Plan
	require.NoError(t, json.Unmarshal([]byte(text), &made))
	assert.Equal(t, 1, made.Week)

	text, isErr = s.callTool(t, tok, "list_plans", nil)
	require.False(t, isErr, text)
	var plans []workout.Plan
	require.NoError(t, json.Unmarshal([]byte(text), &plans))

	var sent map[string]any
	for _, p := range plans {
		if p.ID == made.ID {
			p.Structure.Weeks = 4
			b, err := json.Marshal(p)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(b, &sent))
		}
	}
	require.NotNil(t, sent, "the new plan is listed")

	text, isErr = s.callTool(t, tok, "update_plan", sent)
	require.False(t, isErr, "what list_plans gives is what update_plan takes: %s", text)

	text, isErr = s.callTool(t, tok, "set_plan_position", map[string]any{"id": made.ID, "week": 2, "slot": 1})
	require.False(t, isErr, text)

	text, _ = s.callTool(t, tok, "summarize_plans", nil)
	assert.Contains(t, text, `"name":"Squat block"`)
	assert.Contains(t, text, "week 2 of 4")
	assert.Contains(t, text, "Front squat: 100 kg")

	text, isErr = s.callTool(t, tok, "create_plan", map[string]any{"name": "x", "structure": map[string]any{
		"weeks": 2, "slots": []any{map[string]any{"workout_id": w.ID, "changes": []any{
			map[string]any{"week": 3, "exercise_id": ex.ID, "nth": 1},
		}}},
	}})
	assert.True(t, isErr)
	assert.Contains(t, text, "Workout 1, change 1: week must be 1 to 2.", "an AI is told what to fix")
}

// TestRunActionsAsTools reads runs, one exercise's history and an exercise chart over MCP, with the
// paging, ids and time zone an AI sends as JSON.
func TestRunActionsAsTools(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "workout:read")

	text, isErr := s.callTool(t, tok, "list_workout_runs", map[string]any{"n": 2})
	require.False(t, isErr, text)
	var runs []database.WorkoutLogWithSteps
	require.NoError(t, json.Unmarshal([]byte(text), &runs))
	require.Len(t, runs, 2)

	// An exercise with reps, for the reps chart below: which run is latest, and so whether its
	// last step is a timed one, depends on the day the test runs.
	exerciseID := 0
	for _, step := range runs[0].Steps {
		if step.ExerciseID != nil && step.ActualReps > 0 {
			exerciseID = *step.ExerciseID
		}
	}
	require.Positive(t, exerciseID, "the sample runs name their exercises and have reps")

	text, isErr = s.callTool(t, tok, "get_exercise_history", map[string]any{"id": exerciseID, "n": 1})
	require.False(t, isErr, text)
	var history []database.WorkoutLogWithSteps
	require.NoError(t, json.Unmarshal([]byte(text), &history))
	assert.Len(t, history, 1)

	text, isErr = s.callTool(t, tok, "get_exercise_stats", map[string]any{
		"exercises": []int{exerciseID}, "measure": "REPS", "start": "now-90d", "end": "now",
		"groupby": "WEEK", "aggregate": "SUM", "timezone": "America/Toronto",
	})
	require.False(t, isErr, text)
	assert.NotEqual(t, "[]", text, "the sample data has reps in the last 90 days")

	text, isErr = s.callTool(t, tok, "get_exercise_stats", map[string]any{
		"exercises": []int{exerciseID}, "measure": "REPS", "start": "yesterday", "end": "now",
		"groupby": "WEEK", "aggregate": "SUM", "timezone": "America/Toronto",
	})
	assert.True(t, isErr)
	assert.Contains(t, text, "start time could not be understood")
}

// TestTimesAreIntegersInSchemas checks that times, sent as Unix milliseconds, are described as
// integers rather than as the empty object their Go type would give.
func TestTimesAreIntegersInSchemas(t *testing.T) {

	var schema struct {
		Properties struct {
			WorkoutLog struct {
				Properties map[string]struct {
					Type any `json:"type"`
				} `json:"properties"`
			} `json:"workoutlog"`
		} `json:"properties"`
	}
	require.NoError(t, json.Unmarshal(workout.CreateWorkoutRun.Schema, &schema))
	assert.Equal(t, "integer", schema.Properties.WorkoutLog.Properties["start_time"].Type)
}

// TestFoodActionsAsTools saves a food, logs it and reads a macro chart over MCP, whose input has
// the chart range at the top level.
func TestFoodActionsAsTools(t *testing.T) {

	s := newTestServer(t)
	tok := s.token(t, "food:write")

	text, isErr := s.callTool(
		t,
		tok,
		"create_food",
		map[string]any{"name": "Lentils", "unit": "g", "portion": 100, "carb": 20},
	)
	require.False(t, isErr, text)
	assert.Contains(t, text, `"portion":1`, "a saved food is stored per 1 unit")

	text, isErr = s.callTool(t, tok, "create_event_log", map[string]any{
		"event": map[string]any{"name": "dinner"},
		"foods": []any{map[string]any{"name": "Lentils", "unit": "g", "portion": 150, "carb": 30}},
	})
	require.False(t, isErr, text)
	assert.Contains(t, text, `"total_carb":30`)

	text, isErr = s.callTool(t, tok, "get_macro_stats", map[string]any{
		"start": "now-7d", "end": "now", "groupby": "DAY", "aggregate": "SUM", "timezone": "America/Toronto",
	})
	require.False(t, isErr, text)
	assert.NotEqual(t, "[]", text)

	var schema struct {
		Properties map[string]any `json:"properties"`
	}
	require.NoError(t, json.Unmarshal(food.GetMacroStats.Schema, &schema))
	assert.Contains(t, schema.Properties, "start", "the embedded range is flattened, as JSON decoding reads it")
}
