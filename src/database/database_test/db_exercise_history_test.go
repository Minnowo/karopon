// An exercise's history is every log of the user with a done step of that exercise, newest
// first, holding only those steps.

package database_test

import (
	"karopon/src/database"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testExerciseHistory(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	ctx := t.Context()
	db := newTestDB(t)
	userID := getTestUser(t, db)
	otherID := getTestUser2(t, db)

	squatID, err := db.AddUserExercise(ctx, &database.TblUserExercise{UserID: userID, Name: "Squat"})
	require.NoError(t, err)
	benchID, err := db.AddUserExercise(ctx, &database.TblUserExercise{UserID: userID, Name: "Bench"})
	require.NoError(t, err)

	// The time spent on a step comes from its segments; a step without any was skipped.
	step := func(exerciseID *int, n int, reps int, seconds int) database.NewWorkoutLogStep {
		var segments []database.TimeSegment
		if seconds > 0 {
			segments = []database.TimeSegment{{StartTime: ms(0), StopTime: ms(int64(seconds) * 1000)}}
		}

		return database.NewWorkoutLogStep{
			Step: database.TblUserWorkoutStepLog{
				ExerciseID: exerciseID, Name: "Step", Kind: database.StepKindWeighted, SetNumber: 1, Round: 1, Step: n,
				ActualReps: reps, ActualWeight: 100, Unit: "lb",
			},
			Segments: segments,
		}
	}
	addLog := func(userID int, start int64, steps ...database.NewWorkoutLogStep) int {
		log := database.TblUserWorkoutLog{UserID: userID, Name: "Run", StartTime: ms(start), StopTime: ms(start)}
		id, err := db.AddUserWorkoutLog(ctx, &database.NewWorkoutLog{WorkoutLog: log, Steps: steps})
		require.NoError(t, err)

		return id
	}

	oldest := addLog(userID, 1_000, step(&squatID, 1, 5, 30), step(&benchID, 2, 8, 30))
	addLog(userID, 2_000, step(&squatID, 1, 5, 0)) // squat skipped
	addLog(userID, 3_000, step(&benchID, 1, 8, 30))
	newest := addLog(userID, 4_000, step(&squatID, 1, 5, 30), step(&squatID, 2, 3, 30))
	// Another user's log naming this user's exercise; saving it drops an exercise ID the user does
	// not own. And a log of the other user's own exercise, which this user must never see.
	addLog(otherID, 5_000, step(&squatID, 1, 9, 30))
	otherSquatID, err := db.AddUserExercise(ctx, &database.TblUserExercise{UserID: otherID, Name: "Squat"})
	require.NoError(t, err)
	addLog(otherID, 6_000, step(&otherSquatID, 1, 7, 30))

	var out []database.WorkoutLogWithSteps
	require.NoError(t, db.LoadUserExerciseHistory(ctx, userID, squatID, -1, &out))

	require.Len(t, out, 2)
	assert.Equal(t, newest, out[0].WorkoutLog.ID)
	assert.Equal(t, oldest, out[1].WorkoutLog.ID)

	require.Len(t, out[0].Steps, 2)
	assert.Equal(t, []int{5, 3}, []int{out[0].Steps[0].ActualReps, out[0].Steps[1].ActualReps})
	require.Len(t, out[1].Steps, 1, "only the squat step of a log that also has bench")
	assert.Equal(t, squatID, *out[1].Steps[0].ExerciseID)

	// n keeps the newest logs; a skipped-only log does not count towards it.
	require.NoError(t, db.LoadUserExerciseHistory(ctx, userID, squatID, 1, &out))
	require.Len(t, out, 1)
	assert.Equal(t, newest, out[0].WorkoutLog.ID)
	require.Len(t, out[0].Steps, 2)

	require.NoError(t, db.LoadUserExerciseHistory(ctx, otherID, squatID, -1, &out))
	assert.Empty(t, out, "another user never sees this user's exercise")

	require.NoError(t, db.LoadUserExerciseHistory(ctx, userID, otherSquatID, -1, &out))
	assert.Empty(t, out, "nor this user the other user's")

	require.NoError(t, db.LoadUserExerciseHistory(ctx, otherID, otherSquatID, -1, &out))
	require.Len(t, out, 1)
	require.Len(t, out[0].Steps, 1)
	assert.Equal(t, 7, out[0].Steps[0].ActualReps)

	require.NoError(t, db.LoadUserExerciseHistory(ctx, userID, 99999, -1, &out))
	assert.NotNil(t, out)
	assert.Empty(t, out)
}
