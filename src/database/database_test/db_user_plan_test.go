package database_test

import (
	"karopon/src/database"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testPlanStructure is a plan of the given weeks doing workouts in turn.
func testPlanStructure(weeks int, workouts ...int) string {

	slots := make([]string, len(workouts))

	for i, w := range workouts {
		slots[i] = `{"workout_id":` + strconv.Itoa(w) + `,"changes":[]}`
	}

	return `{"weeks":` + strconv.Itoa(weeks) + `,"slots":[` + strings.Join(slots, ",") + `]}`
}

func loadTestPlan(t *testing.T, db database.DB, userID, planID int) database.TblUserPlan {

	var plans []database.TblUserPlan
	require.NoError(t, db.LoadUserPlans(t.Context(), userID, &plans))

	for _, p := range plans {
		if p.ID == planID {
			return p
		}
	}

	require.FailNow(t, "plan not found")

	return database.TblUserPlan{}
}

func testPlanCRUD(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	ctx := t.Context()
	db := newTestDB(t)
	userID := getTestUser(t, db)

	var out []database.TblUserPlan
	require.NoError(t, db.LoadUserPlans(ctx, userID, &out))
	assert.NotNil(t, out)
	assert.Empty(t, out)

	p := &database.TblUserPlan{UserID: userID, Name: "PPL", Note: "n", Structure: testPlanStructure(4, 1, 2, 3)}

	id, err := db.AddUserPlan(ctx, p)
	require.NoError(t, err)
	require.NotZero(t, id)

	got := loadTestPlan(t, db, userID, id)
	assert.Equal(t, "PPL", got.Name)
	assert.Equal(t, "n", got.Note)
	assert.Equal(t, p.Structure, got.Structure)
	assert.Equal(t, 1, got.Week, "a new plan starts at its first workout")
	assert.Equal(t, 1, got.Slot)

	require.NoError(t, db.SetUserPlanPosition(ctx, userID, id, 2, 3))
	got = loadTestPlan(t, db, userID, id)
	assert.Equal(t, 2, got.Week)
	assert.Equal(t, 3, got.Slot)

	// Removing the third workout moves the plan to the first workout of the next week.
	got.Name = "PP"
	got.Structure = testPlanStructure(4, 1, 2)
	require.NoError(t, db.UpdateUserPlan(ctx, &got))
	got = loadTestPlan(t, db, userID, id)
	assert.Equal(t, "PP", got.Name)
	assert.Equal(t, 3, got.Week)
	assert.Equal(t, 1, got.Slot)

	// A position past the end is the done position.
	require.NoError(t, db.SetUserPlanPosition(ctx, userID, id, 99, 1))
	got = loadTestPlan(t, db, userID, id)
	assert.Equal(t, 5, got.Week)
	assert.Equal(t, 1, got.Slot)

	require.NoError(t, db.DeleteUserPlan(ctx, userID, id))
	require.NoError(t, db.LoadUserPlans(ctx, userID, &out))
	assert.Empty(t, out)
}

func testPlanAdvancesOnLog(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	ctx := t.Context()
	db := newTestDB(t)
	userID := getTestUser(t, db)

	wID, err := db.AddUserWorkout(ctx, &database.TblUserWorkout{UserID: userID, Name: "Legs"})
	require.NoError(t, err)

	planID, err := db.AddUserPlan(ctx, &database.TblUserPlan{
		UserID: userID, Name: "Plan", Structure: testPlanStructure(2, wID, wID),
	})
	require.NoError(t, err)

	addLog := func(week, slot int) int {
		l := newTestWorkoutLog(userID, &wID, nil)
		l.WorkoutLog.PlanID = &planID
		l.WorkoutLog.PlanWeek = week
		l.WorkoutLog.PlanSlot = slot
		id, err := db.AddUserWorkoutLog(ctx, l)
		require.NoError(t, err)

		return id
	}

	logID := addLog(1, 1)
	got := loadTestPlan(t, db, userID, planID)
	assert.Equal(t, 1, got.Week)
	assert.Equal(t, 2, got.Slot)

	var saved database.WorkoutLogWithSteps
	require.NoError(t, db.LoadUserWorkoutLog(ctx, userID, logID, &saved))
	require.NotNil(t, saved.WorkoutLog.PlanID)
	assert.Equal(t, planID, *saved.WorkoutLog.PlanID)
	assert.Equal(t, 1, saved.WorkoutLog.PlanWeek)
	assert.Equal(t, 1, saved.WorkoutLog.PlanSlot)

	// Running an earlier workout again does not move the plan.
	addLog(1, 1)
	got = loadTestPlan(t, db, userID, planID)
	assert.Equal(t, 1, got.Week)
	assert.Equal(t, 2, got.Slot)

	// The last workout of a week moves to the next week.
	addLog(1, 2)
	got = loadTestPlan(t, db, userID, planID)
	assert.Equal(t, 2, got.Week)
	assert.Equal(t, 1, got.Slot)

	addLog(2, 1)
	addLog(2, 2)
	got = loadTestPlan(t, db, userID, planID)
	assert.Equal(t, 3, got.Week, "after the last week the plan is done")
	assert.Equal(t, 1, got.Slot)

	// A log outside a plan has no plan position.
	plain := newTestWorkoutLog(userID, &wID, nil)
	plain.WorkoutLog.PlanWeek = 4
	plainID, err := db.AddUserWorkoutLog(ctx, plain)
	require.NoError(t, err)
	require.NoError(t, db.LoadUserWorkoutLog(ctx, userID, plainID, &saved))
	assert.Nil(t, saved.WorkoutLog.PlanID)
	assert.Zero(t, saved.WorkoutLog.PlanWeek)

	// Deleting the plan keeps its logs with a null plan.
	require.NoError(t, db.DeleteUserPlan(ctx, userID, planID))
	require.NoError(t, db.LoadUserWorkoutLog(ctx, userID, logID, &saved))
	assert.Nil(t, saved.WorkoutLog.PlanID)
	assert.Equal(t, 1, saved.WorkoutLog.PlanWeek)
}

func testPlanUserScoping(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	ctx := t.Context()
	db := newTestDB(t)
	userID := getTestUser(t, db)
	otherID := getTestUser2(t, db)

	planID, err := db.AddUserPlan(ctx, &database.TblUserPlan{
		UserID: userID, Name: "Plan", Structure: testPlanStructure(2, 1),
	})
	require.NoError(t, err)

	err = db.UpdateUserPlan(ctx, &database.TblUserPlan{
		ID: planID, UserID: otherID, Name: "x", Structure: testPlanStructure(2, 1),
	})
	assert.ErrorIs(t, err, database.ErrUserDoesNotHaveThisID)
	assert.ErrorIs(t, db.SetUserPlanPosition(ctx, otherID, planID, 2, 1), database.ErrUserDoesNotHaveThisID)

	var out []database.TblUserPlan
	require.NoError(t, db.LoadUserPlans(ctx, otherID, &out))
	assert.Empty(t, out)

	// Another user's log can't point at the plan or move it.
	l := newTestWorkoutLog(otherID, nil, nil)
	l.WorkoutLog.PlanID = &planID
	l.WorkoutLog.PlanWeek = 1
	l.WorkoutLog.PlanSlot = 1
	logID, err := db.AddUserWorkoutLog(ctx, l)
	require.NoError(t, err)

	var saved database.WorkoutLogWithSteps
	require.NoError(t, db.LoadUserWorkoutLog(ctx, otherID, logID, &saved))
	assert.Nil(t, saved.WorkoutLog.PlanID)
	assert.Zero(t, saved.WorkoutLog.PlanSlot)

	got := loadTestPlan(t, db, userID, planID)
	assert.Equal(t, 1, got.Week)
	assert.Equal(t, 1, got.Slot)

	require.NoError(t, db.DeleteUserPlan(ctx, otherID, planID))
	loadTestPlan(t, db, userID, planID)
}
