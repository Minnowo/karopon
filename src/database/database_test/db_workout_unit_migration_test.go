// The workout unit migration must turn old free-text units into the fixed
// list, in logged steps and in workout structures, and be safe to run twice.

package database_test

import (
	"context"
	"karopon/src/database"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testWorkoutUnitMigration saves old-style units, then runs the unit migration again on the
// already migrated database, and puts the version back afterwards.
func testWorkoutUnitMigration(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex, migration database.Migration) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	ctx := t.Context()
	db := newTestDB(t)
	userID := getTestUser(t, db)

	structure := `{"v":1,"sets":[{"name":"","rounds":1,"betweenRoundsSeconds":0,"steps":[` +
		`{"exercise_id":1,"kind":"weighted","seconds":0,"reps":8,"weight":135,"distance":0,"unit":"pounds"},` +
		`{"exercise_id":2,"kind":"distance","seconds":0,"reps":0,"weight":0,"distance":2,"unit":"miles"},` +
		`{"exercise_id":3,"kind":"timed","seconds":30,"reps":0,"weight":0,"distance":0,"unit":""}` +
		`]}],"cues":{"beeps":true}}`
	old := &database.TblUserWorkout{UserID: userID, Name: "Old", Structure: structure}
	workoutID, err := db.AddUserWorkout(ctx, old)
	require.NoError(t, err)

	emptyID, err := db.AddUserWorkout(ctx, &database.TblUserWorkout{UserID: userID, Name: "Empty", Structure: ""})
	require.NoError(t, err)

	step := func(n int, kind database.StepKind, unit string) database.NewWorkoutLogStep {
		return database.NewWorkoutLogStep{Step: database.TblUserWorkoutStepLog{
			Name: "Step", Kind: kind, SetNumber: 1, Round: 1, Step: n, Unit: unit,
		}}
	}
	log := &database.NewWorkoutLog{
		WorkoutLog: database.TblUserWorkoutLog{UserID: userID, Name: "Old", StartTime: ms(1_000), StopTime: ms(2_000)},
		Steps: []database.NewWorkoutLogStep{
			step(1, database.StepKindWeighted, "lbs"),
			step(2, database.StepKindWeighted, "Kg"),
			step(3, database.StepKindWeighted, ""),
			step(4, database.StepKindDistance, "Yards"),
			step(5, database.StepKindDistance, "km"),
			step(6, database.StepKindReps, "kg"),
			step(7, database.StepKindTimed, ""),
			step(8, database.StepKindWeighted, "pounds"),
			step(9, database.StepKindWeighted, "kilograms"),
			step(10, database.StepKindWeighted, "plates"),
			step(11, database.StepKindDistance, "Miles"),
			step(12, database.StepKindDistance, "meters"),
			step(13, database.StepKindDistance, "laps"),
			step(14, database.StepKindDistance, "m"),
			step(15, database.StepKindDistance, "mi"),
			step(16, database.StepKindDistance, "yd"),
			step(17, database.StepKindWeighted, "lb"),
		},
	}
	logID, err := db.AddUserWorkoutLog(ctx, log)
	require.NoError(t, err)

	// Running a migration sets its version; later tests expect the newest.
	t.Cleanup(func() { require.NoError(t, db.SetVersion(context.Background(), db.GetMigrationMaxVersion())) })
	require.NoError(t, migration.MigrationFunc(ctx, db, "up"))

	var loaded database.WorkoutLogWithSteps
	require.NoError(t, db.LoadUserWorkoutLog(ctx, userID, logID, &loaded))
	units := make([]string, len(loaded.Steps))
	for i, s := range loaded.Steps {
		units[i] = s.Unit
	}
	assert.Equal(t, []string{
		"lb", "kg", "lb", "yd", "km", "", "",
		"lb", "kg", "lb", "mi", "m", "km", "m", "mi", "yd", "lb",
	}, units)

	var workouts []database.TblUserWorkout
	require.NoError(t, db.LoadUserWorkouts(ctx, userID, &workouts))
	byID := map[int]string{}
	for _, w := range workouts {
		byID[w.ID] = w.Structure
	}
	assert.JSONEq(t, `{"v":1,"sets":[{"name":"","rounds":1,"betweenRoundsSeconds":0,"steps":[`+
		`{"exercise_id":1,"kind":"weighted","seconds":0,"reps":8,"weight":135,"distance":0,"unit":"lb"},`+
		`{"exercise_id":2,"kind":"distance","seconds":0,"reps":0,"weight":0,"distance":2,"unit":"mi"},`+
		`{"exercise_id":3,"kind":"timed","seconds":30,"reps":0,"weight":0,"distance":0,"unit":""}`+
		`]}],"cues":{"beeps":true}}`, byID[workoutID])
	assert.Empty(t, byID[emptyID], "an empty structure is left alone")

	// A second run changes nothing.
	converted := byID[workoutID]
	require.NoError(t, migration.MigrationFunc(ctx, db, "up"))
	require.NoError(t, db.LoadUserWorkouts(ctx, userID, &workouts))
	for _, w := range workouts {
		if w.ID == workoutID {
			assert.Equal(t, converted, w.Structure)
		}
	}
}
