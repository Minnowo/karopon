package database

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClampPlanPosition(t *testing.T) {

	cases := []struct {
		name               string
		weeks, slots       int
		week, slot         int
		wantWeek, wantSlot int
	}{
		{"inside", 4, 3, 2, 2, 2, 2},
		{"slot past the last moves to the next week", 4, 3, 2, 4, 3, 1},
		{"last slot of the last week is done", 4, 3, 4, 4, 5, 1},
		{"week past the end is done", 4, 3, 9, 2, 5, 1},
		{"below one starts at one", 4, 3, 0, 0, 1, 1},
		{"no slots is done", 4, 0, 1, 1, 5, 1},
		{"huge values do not overflow", 4, 3, math.MaxInt, math.MaxInt, 5, 1},
		{"huge slot moves on one week", 4, 3, 2, math.MaxInt, 3, 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			week, slot := ClampPlanPosition(planOf(c.weeks, c.slots, false), c.week, c.slot)
			assert.Equal(t, c.wantWeek, week)
			assert.Equal(t, c.wantSlot, slot)
		})
	}
}

func TestClampPlanPositionRepeating(t *testing.T) {

	cases := []struct {
		name               string
		week, slot         int
		wantWeek, wantSlot int
	}{
		{"inside the first cycle", 2, 2, 2, 2},
		{"last slot of the last week goes on to the next cycle", 4, 4, 5, 1},
		{"a later cycle", 9, 2, 9, 2},
		{"below one starts at one", 0, 0, 1, 1},
		{"huge week stops at the last week a plan can reach", math.MaxInt, 1, MaxPlanWeek, 1},
		{"huge slot moves on one week", 6, math.MaxInt, 7, 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			week, slot := ClampPlanPosition(planOf(4, 3, true), c.week, c.slot)
			assert.Equal(t, c.wantWeek, week)
			assert.Equal(t, c.wantSlot, slot)
		})
	}

	// A repeating plan without workouts has nothing to do, like one that does not repeat.
	week, slot := ClampPlanPosition(planOf(4, 0, true), 1, 1)
	assert.Equal(t, 5, week)
	assert.Equal(t, 1, slot)
}

func TestNextPlanPosition(t *testing.T) {

	week, slot := NextPlanPosition(planOf(2, 3, false), 1, 2)
	assert.Equal(t, 1, week)
	assert.Equal(t, 3, slot)

	week, slot = NextPlanPosition(planOf(2, 3, false), 1, 3)
	assert.Equal(t, 2, week)
	assert.Equal(t, 1, slot)

	week, slot = NextPlanPosition(planOf(2, 3, false), 2, 3)
	assert.Equal(t, 3, week)
	assert.Equal(t, 1, slot)

	week, slot = NextPlanPosition(planOf(2, 3, true), 2, 3)
	assert.Equal(t, 3, week)
	assert.Equal(t, 1, slot)

	week, slot = NextPlanPosition(planOf(2, 3, true), MaxPlanWeek, 3)
	assert.Equal(t, MaxPlanWeek, week)
	assert.Equal(t, 3, slot)
}

func TestParsePlanStructure(t *testing.T) {

	s, err := ParsePlanStructure(
		`{"weeks":3,"slots":[{"workout_id":7,"changes":[{"week":2,"exercise_id":5,"nth":1,"weight":105}]}]}`,
	)

	assert.NoError(t, err)
	assert.Equal(t, 3, s.Weeks)
	assert.Len(t, s.Slots, 1)
	assert.Equal(t, 7, s.Slots[0].WorkoutID)
	assert.Equal(t, 105.0, *s.Slots[0].Changes[0].Weight)
	assert.Nil(t, s.Slots[0].Changes[0].Reps)

	s, err = ParsePlanStructure(
		`{"weeks":4,"repeat":true,"slots":[],"tms":[{"exercise_id":5,"weight":100,"unit":"kg","step":5}]}`,
	)

	assert.NoError(t, err)
	assert.True(t, s.Repeat)
	assert.Equal(t, 5.0, s.TMs[0].Step)

	_, err = ParsePlanStructure(`not json`)
	assert.Error(t, err)
}

func TestPlanPositionAfterLog(t *testing.T) {

	s := PlanStructure{Weeks: 2, Slots: []PlanSlot{{WorkoutID: 1}, {WorkoutID: 2}}}

	week, slot := PlanPositionAfterLog(s, 1, 2, 1, 2)
	assert.Equal(t, 2, week)
	assert.Equal(t, 1, slot)

	// A run of an earlier slot leaves the plan where it is.
	week, slot = PlanPositionAfterLog(s, 1, 2, 1, 1)
	assert.Equal(t, 1, week)
	assert.Equal(t, 2, slot)
}

// planOf returns a plan of weeks weeks and slots workouts.
func planOf(weeks, slots int, repeat bool) PlanStructure {
	return PlanStructure{Weeks: weeks, Slots: make([]PlanSlot, slots), Repeat: repeat}
}
