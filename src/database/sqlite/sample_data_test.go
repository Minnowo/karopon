package sqlite

import (
	"testing"

	"karopon/src/database"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCreateSampleDataPlans checks the sample plans: each parses, has runs logged as its
// workouts, and points at the workout after its last run.
func TestCreateSampleDataPlans(t *testing.T) {
	ctx := t.Context()
	db := openMemoryDB(t)
	require.NoError(t, db.Migrate(ctx))

	user := database.NewDefaultTblUser("sample", []byte("x"))
	userID, err := db.AddUser(ctx, &user)
	require.NoError(t, err)

	require.NoError(t, database.CreateSampleData(ctx, db, "sample", database.DefaultSampleSeed, 60))

	var plans []database.TblUserPlan
	require.NoError(t, db.LoadUserPlans(ctx, userID, &plans))
	require.Len(t, plans, 2)

	var logs []database.WorkoutLogWithSteps
	require.NoError(t, db.LoadUserWorkoutLogsN(ctx, userID, 1000, 0, &logs))

	positions := map[string][2]int{}
	for _, p := range plans {
		s, err := database.ParsePlanStructure(p.Structure)
		require.NoError(t, err, p.Name)
		assert.NotEmpty(t, s.Slots, p.Name)
		assert.NotEmpty(t, append(s.Rules, make([]database.PlanRule, len(s.TMs))...), p.Name)

		runs := 0
		for _, l := range logs {
			if l.WorkoutLog.PlanID != nil && *l.WorkoutLog.PlanID == p.ID {
				runs++
			}
		}
		assert.Positive(t, runs, p.Name)
		positions[p.Name] = [2]int{p.Week, p.Slot}
	}

	assert.Equal(t, map[string][2]int{"strength base": {4, 2}, "bench 5/3/1": {7, 1}}, positions)
}
