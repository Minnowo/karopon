// Tests for reading stored workout and plan structures, including blobs written by older versions.

package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseWorkoutStructureFillsWhatOldBlobsLack(t *testing.T) {

	s, err := ParseWorkoutStructure(`{"v":1,"sets":[{"name":"A","tags":["x"]},{"rounds":3,"steps":[` +
		`{"exercise_id":2,"kind":"reps","reps":10}]}],"cues":{"beeps":false}}`)
	require.NoError(t, err)

	assert.Equal(t, WorkoutStructureVersion, s.V)
	assert.Len(t, s.Sets, 2)
	assert.Equal(t, 1, s.Sets[0].Rounds, "a set without rounds has one")
	assert.NotNil(t, s.Sets[0].Steps, "a set without steps has an empty list, not null")
	assert.Equal(t, 3, s.Sets[1].Rounds)
	assert.InDelta(t, 10, s.Sets[1].Steps[0].Reps, 0)

	want := DefaultCues()
	want.Beeps = false
	assert.Equal(t, want, s.Cues, "cues the blob leaves out take their defaults")
	assert.NotContains(t, s.String(), "tags", "unknown fields are dropped")
}

func TestParseWorkoutStructureOfBadBlobsIsEmpty(t *testing.T) {

	for _, blob := range []string{``, `not json`, `[]`, `{"v":1}`, `{"sets":"x"}`} {
		s, err := ParseWorkoutStructure(blob)
		assert.Error(t, err, blob)
		assert.Empty(t, s.Sets, blob)
		assert.NotNil(t, s.Sets, blob)
		assert.Equal(t, DefaultCues(), s.Cues, blob)
	}
}

func TestWorkoutStructureRoundTrips(t *testing.T) {

	blob := `{"v":1,"sets":[{"name":"","rounds":2,"betweenRoundsSeconds":30,"steps":[` +
		`{"exercise_id":1,"kind":"weighted","seconds":0,"reps":5,"weight":102.5,"distance":0,"unit":"kg"}]}],` +
		`"cues":{"beeps":true,"sayStep":false,"sayNext":true,"nextSeconds":3,"sayCountdown":true,` +
		`"saySetStart":true,"saySetEnd":false,"sayDone":true,"betweenSetsSeconds":90}}`

	s, err := ParseWorkoutStructure(blob)
	require.NoError(t, err)
	assert.JSONEq(t, blob, s.String())
}

func TestParseWorkoutStructureKeepsSetsWhenCuesDoNotRead(t *testing.T) {

	s, err := ParseWorkoutStructure(`{"sets":[{"steps":[]}],"cues":{"beeps":"yes"}}`)
	require.Error(t, err)
	assert.Len(t, s.Sets, 1)
	assert.Equal(t, DefaultCues(), s.Cues)
}

func TestReadPlanStructure(t *testing.T) {

	s, err := ReadPlanStructure(`{"weeks":3,"slots":[{"workout_id":2}]}`)
	require.NoError(t, err)
	assert.Equal(t, PlanStructure{
		Weeks: 3,
		Slots: []PlanSlot{{WorkoutID: 2, Changes: []PlanChange{}}},
		TMs:   []PlanTM{},
		Rules: []PlanRule{},
	}, s, "every list is present, not null")

	s, err = ReadPlanStructure(`{`)
	require.Error(t, err)
	assert.Equal(t, 1, s.Weeks)
	assert.Empty(t, s.Slots)
	assert.NotNil(t, s.Slots)
}
