// Tests for LoadUserExerciseTimeData: measures, aggregation, skipped steps and user scoping.

package database_test

import (
	"karopon/src/database"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testLoadUserExerciseTimeData(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	ctx := t.Context()
	db := newTestDB(t)
	userID := getTestUser(t, db)
	otherID := getTestUser2(t, db)

	squatID, err := db.AddUserExercise(ctx, &database.TblUserExercise{UserID: userID, Name: "Squat"})
	require.NoError(t, err)

	jacksID, err := db.AddUserExercise(ctx, &database.TblUserExercise{UserID: userID, Name: "Jacks"})
	require.NoError(t, err)

	otherSquatID, err := db.AddUserExercise(ctx, &database.TblUserExercise{UserID: otherID, Name: "Squat"})
	require.NoError(t, err)

	day1 := time.Date(2024, 3, 4, 10, 0, 0, 0, time.UTC)
	day2 := day1.AddDate(0, 0, 1)

	// Day 1: two squat sets, a skipped squat set and a timed jacks step.
	addExerciseTestLog(t, db, userID, day1, []exerciseTestStep{
		{exerciseID: squatID, kind: database.StepKindWeighted, reps: 5, weight: 100, seconds: 30},
		{exerciseID: squatID, kind: database.StepKindWeighted, reps: 3, weight: 110, seconds: 25},
		{exerciseID: squatID, kind: database.StepKindWeighted, reps: 0, weight: 0, seconds: 0},
		{exerciseID: jacksID, kind: database.StepKindTimed, seconds: 20},
	})

	// Day 2: one heavier squat set.
	addExerciseTestLog(t, db, userID, day2, []exerciseTestStep{
		{exerciseID: squatID, kind: database.StepKindWeighted, reps: 5, weight: 120, seconds: 40},
	})

	// Another user's run, which must never show up for userID.
	addExerciseTestLog(t, db, otherID, day1, []exerciseTestStep{
		{exerciseID: otherSquatID, kind: database.StepKindWeighted, reps: 10, weight: 50, seconds: 30},
	})

	load := func(
		user int,
		ids []int,
		measure database.ExerciseMeasure,
		agg database.AggregationFunc,
	) []database.ExercisePoint {
		var out []database.ExercisePoint
		require.NoError(t, db.LoadUserExerciseTimeData(
			ctx, user, day1.Add(-time.Hour), day2.Add(time.Hour),
			ids, measure, database.WorkoutUnitKg, agg, database.GroupByDay, database.Timezone{}, 0, &out,
		))

		return out
	}

	type point struct {
		id    int
		day   time.Time
		value float64
	}

	flatten := func(points []database.ExercisePoint) []point {
		out := make([]point, len(points))
		for i, p := range points {
			out[i] = point{p.ExerciseID, p.Bucket.Time().UTC(), p.Value}
		}

		return out
	}

	day1Bucket := time.Date(2024, 3, 4, 0, 0, 0, 0, time.UTC)
	day2Bucket := time.Date(2024, 3, 5, 0, 0, 0, 0, time.UTC)

	// Volume adds reps x weight per step.
	assert.Equal(t, []point{
		{squatID, day1Bucket, 830},
		{squatID, day2Bucket, 600},
	}, flatten(load(userID, []int{squatID}, database.ExerciseMeasureVolume, database.AggregationSum)))

	// The skipped set (weight 0) is left out, so the minimum is the lighter real set.
	assert.Equal(t, []point{
		{squatID, day1Bucket, 100},
		{squatID, day2Bucket, 120},
	}, flatten(load(userID, []int{squatID}, database.ExerciseMeasureWeight, database.AggregationMin)))

	assert.Equal(t, []point{
		{squatID, day1Bucket, 110},
		{squatID, day2Bucket, 120},
	}, flatten(load(userID, []int{squatID}, database.ExerciseMeasureWeight, database.AggregationMax)))

	assert.Equal(t, []point{
		{squatID, day1Bucket, 4},
		{squatID, day2Bucket, 5},
	}, flatten(load(userID, []int{squatID}, database.ExerciseMeasureReps, database.AggregationAvg)))

	// Time covers every kind, one series per exercise, ordered by bucket then exercise.
	wantTime := []point{{squatID, day1Bucket, 55}, {jacksID, day1Bucket, 20}, {squatID, day2Bucket, 40}}
	if jacksID < squatID {
		wantTime[0], wantTime[1] = wantTime[1], wantTime[0]
	}
	assert.Equal(t,
		wantTime,
		flatten(load(userID, []int{squatID, jacksID}, database.ExerciseMeasureTime, database.AggregationSum)),
	)

	// Reps don't apply to timed steps.
	assert.Empty(t, load(userID, []int{jacksID}, database.ExerciseMeasureReps, database.AggregationSum))

	// No exercises gives an empty, non-nil result.
	empty := load(userID, nil, database.ExerciseMeasureTime, database.AggregationSum)
	assert.NotNil(t, empty)
	assert.Empty(t, empty)

	// Users only see their own runs, whatever IDs they ask for.
	assert.Empty(t, load(userID, []int{otherSquatID}, database.ExerciseMeasureVolume, database.AggregationSum))
	assert.Empty(t, load(otherID, []int{squatID}, database.ExerciseMeasureVolume, database.AggregationSum))
	assert.Equal(t, []point{{otherSquatID, day1Bucket, 500}},
		flatten(load(otherID, []int{otherSquatID}, database.ExerciseMeasureVolume, database.AggregationSum)))

	// Bad input is rejected.
	var out []database.ExercisePoint
	err = db.LoadUserExerciseTimeData(ctx, userID, day1, day2, []int{squatID}, "NOPE", database.WorkoutUnitKg,
		database.AggregationSum, database.GroupByDay, database.Timezone{}, 0, &out)
	assert.ErrorIs(t, err, database.ErrInvalidExerciseMeasure)

	err = db.LoadUserExerciseTimeData(ctx, userID, day1, day2, []int{squatID}, database.ExerciseMeasureTime,
		database.WorkoutUnitKg, "NOPE", database.GroupByDay, database.Timezone{}, 0, &out)
	assert.ErrorIs(t, err, database.ErrInvalidAggregation)

	for _, unit := range []database.WorkoutUnit{"", "km", "stone"} {
		err = db.LoadUserExerciseTimeData(ctx, userID, day1, day2, []int{squatID}, database.ExerciseMeasureWeight,
			unit, database.AggregationSum, database.GroupByDay, database.Timezone{}, 0, &out)
		assert.ErrorIs(t, err, database.ErrInvalidWeightUnit, "unit %q", unit)
	}
}

// testLoadUserExerciseTimeDataUnits checks weights logged in kg and lb are converted to the unit
// asked for before they are aggregated.
func testLoadUserExerciseTimeDataUnits(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	ctx := t.Context()
	db := newTestDB(t)
	userID := getTestUser(t, db)

	benchID, err := db.AddUserExercise(ctx, &database.TblUserExercise{UserID: userID, Name: "Bench"})
	require.NoError(t, err)

	day := time.Date(2024, 3, 4, 10, 0, 0, 0, time.UTC)
	addExerciseTestLog(t, db, userID, day, []exerciseTestStep{
		{exerciseID: benchID, kind: database.StepKindWeighted, reps: 5, weight: 100, unit: "lb", seconds: 30},
		{exerciseID: benchID, kind: database.StepKindWeighted, reps: 5, weight: 50, unit: "kg", seconds: 30},
	})

	load := func(measure database.ExerciseMeasure, unit database.WorkoutUnit, agg database.AggregationFunc) float64 {
		var out []database.ExercisePoint
		require.NoError(t, db.LoadUserExerciseTimeData(
			ctx, userID, day.Add(-time.Hour), day.Add(time.Hour),
			[]int{benchID}, measure, unit, agg, database.GroupByDay, database.Timezone{}, 0, &out,
		))
		require.Len(t, out, 1)

		return out[0].Value
	}

	const (
		weight = database.ExerciseMeasureWeight
		volume = database.ExerciseMeasureVolume
		kg     = database.WorkoutUnitKg
		lb     = database.WorkoutUnitLb
	)

	// 100 lb is 45.36 kg, so the 50 kg set is the heaviest in both units.
	assert.InDelta(t, 50, load(weight, kg, database.AggregationMax), 0.001)
	assert.InDelta(t, 110.231, load(weight, lb, database.AggregationMax), 0.001)
	assert.InDelta(t, 45.359, load(weight, kg, database.AggregationMin), 0.001)
	assert.InDelta(t, 100, load(weight, lb, database.AggregationMin), 0.001)

	// Volume adds 5 x 100 lb and 5 x 50 kg in one unit.
	assert.InDelta(t, 476.796, load(volume, kg, database.AggregationSum), 0.001)
	assert.InDelta(t, 1051.156, load(volume, lb, database.AggregationSum), 0.001)
}

type exerciseTestStep struct {
	exerciseID int
	kind       database.StepKind
	reps       int
	weight     float64
	unit       string
	// Time spent on the step; 0 makes it a skipped step.
	seconds int
}

// addExerciseTestLog saves a run starting at start, with each step's time as one segment.
func addExerciseTestLog(t *testing.T, db database.DB, userID int, start time.Time, steps []exerciseTestStep) {

	t.Helper()

	log := &database.NewWorkoutLog{
		WorkoutLog: database.TblUserWorkoutLog{
			UserID:    userID,
			Name:      "Run",
			StartTime: database.TimeMillis(start),
			StopTime:  database.TimeMillis(start.Add(time.Hour)),
			Completed: true,
		},
	}

	cursor := start

	for i, s := range steps {

		id := s.exerciseID
		step := database.NewWorkoutLogStep{
			Step: database.TblUserWorkoutStepLog{
				ExerciseID:   &id,
				Name:         "step",
				Kind:         s.kind,
				SetNumber:    1,
				Round:        i + 1,
				Step:         1,
				ActualReps:   s.reps,
				ActualWeight: s.weight,
				Unit:         s.unit,
			},
		}

		if s.seconds > 0 {
			stop := cursor.Add(time.Duration(s.seconds) * time.Second)
			step.Segments = []database.TimeSegment{{
				StartTime: database.TimeMillis(cursor),
				StopTime:  database.TimeMillis(stop),
			}}
			cursor = stop
		}

		log.Steps = append(log.Steps, step)
	}

	_, err := db.AddUserWorkoutLog(t.Context(), log)
	require.NoError(t, err)
}
