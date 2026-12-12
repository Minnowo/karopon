package mcpsrv

import (
	"karopon/src/database"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T { return &v }

func step(name string, kind database.StepKind, round int) database.TblUserWorkoutStepLog {
	return database.TblUserWorkoutStepLog{
		Name:          name,
		Kind:          kind,
		SetNumber:     1,
		Round:         round,
		Step:          1,
		ActualSeconds: 10,
	}
}

func TestCompactRun(t *testing.T) {

	tz := time.FixedZone("test", -5*3600)
	start := time.Date(2026, 12, 11, 22, 55, 0, 0, time.UTC)

	lift := func(round, reps int, weight float64) database.TblUserWorkoutStepLog {
		s := step("deadlift", database.StepKindWeighted, round)
		s.TargetReps, s.TargetWeight, s.Unit = 5, 100, "kg"
		s.ActualReps, s.ActualWeight = reps, weight

		return s
	}
	skipped := lift(3, 0, 0)
	skipped.ActualSeconds = 0

	plank := step("plank", database.StepKindTimed, 1)
	plank.TargetSeconds, plank.ActualSeconds = 45, 40

	run := step("run", database.StepKindDistance, 1)
	run.TargetDistance, run.ActualDistance, run.Unit = 5, 5.2, "km"

	pushup := step("push-up", database.StepKindReps, 1)
	pushup.TargetReps, pushup.ActualReps = 15, 12

	log := database.WorkoutLogWithSteps{
		WorkoutLog: database.TblUserWorkoutLog{
			ID: 5, Name: "deadlift day", Completed: true, Note: "felt good",
			StartTime: database.TimeMillis(start),
			StopTime:  database.TimeMillis(start.Add(18 * time.Minute)),
			PausedMs:  60_000,
			PlanID:    ptr(2), PlanWeek: 3, PlanSlot: 1,
		},
		Steps: []database.TblUserWorkoutStepLog{lift(1, 4, 100), lift(2, 5, 102.5), skipped, plank, run, pushup},
	}

	got := compactRun(log, tz, map[int]string{2: "strength base"})

	assert.Equal(t, runView{
		ID: 5, Date: "2026-12-11 17:55", Workout: "deadlift day", Minutes: 17, Completed: true,
		Note: "felt good", Plan: "strength base, week 3",
		Exercises: []exerciseView{
			{Name: "deadlift", Unit: "kg", Target: "5 x 100", Done: []string{"4 x 100", "5 x 102.5", "skipped"}},
			{Name: "plank", Target: "45s", Done: []string{"40s"}},
			{Name: "run", Unit: "km", Target: "5", Done: []string{"5.2"}},
			{Name: "push-up", Target: "15", Done: []string{"12"}},
		},
	}, got)
}

func TestCompactRunTargetsDiffer(t *testing.T) {

	set := func(round, reps int, weight float64) database.TblUserWorkoutStepLog {
		s := step("bench press", database.StepKindWeighted, round)
		s.TargetReps, s.TargetWeight, s.Unit = reps, weight, "kg"
		s.ActualReps, s.ActualWeight = reps, weight

		return s
	}

	log := database.WorkoutLogWithSteps{
		Steps: []database.TblUserWorkoutStepLog{set(1, 5, 52.5), set(2, 5, 60), set(3, 8, 67.5)},
	}
	log.Steps[2].TargetReps = 5

	got := compactRun(log, time.UTC, nil)

	require.Len(t, got.Exercises, 1)
	assert.Empty(t, got.Exercises[0].Target)
	assert.Equal(t, []string{"5 x 52.5", "5 x 60", "5 x 67.5"}, got.Exercises[0].Targets)
	assert.Equal(t, []string{"5 x 52.5", "5 x 60", "8 x 67.5"}, got.Exercises[0].Done)
}

func TestEstimatedMax(t *testing.T) {

	assert.InDelta(t, 112.5, estimatedMax(100, 5), 0.01)
	assert.InDelta(t, 100, estimatedMax(100, 1), 0.01)
	assert.Zero(t, estimatedMax(100, 13), "over 12 reps gives no estimate")
	assert.Zero(t, estimatedMax(0, 5))
}
