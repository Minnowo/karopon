// The structure of a workout: its sets and steps, and what the runner says while it plays. Stored
// as a JSON blob in TblUserWorkout.Structure; the API sends it as an object of these types.

package database

import (
	"encoding/json"
	"errors"
)

// ErrNoWorkoutSets is a workout structure blob without a list of sets.
var ErrNoWorkoutSets = errors.New("workout structure has no sets")

// WorkoutStructureVersion is the version written in every workout structure.
const WorkoutStructureVersion = 1

// WorkoutStructure is the JSON blob in TblUserWorkout.Structure.
type WorkoutStructure struct {
	V    int          `json:"v"`
	Sets []WorkoutSet `json:"sets"`
	Cues CueSettings  `json:"cues"`
}

// WorkoutSet is a group of steps done Rounds times in a row, resting BetweenRoundsSeconds between
// rounds.
type WorkoutSet struct {
	Name                 string        `json:"name"`
	Rounds               int           `json:"rounds"`
	BetweenRoundsSeconds float64       `json:"betweenRoundsSeconds"`
	Steps                []WorkoutStep `json:"steps"`
}

// WorkoutStep is one exercise in a set and its target. Kind says which target counts: seconds for
// timed, reps for reps, reps and weight for weighted, distance for distance. Unit is the weight's
// or distance's unit, empty for the other kinds.
type WorkoutStep struct {
	ExerciseID int         `json:"exercise_id"`
	Kind       StepKind    `json:"kind"`
	Seconds    float64     `json:"seconds"`
	Reps       float64     `json:"reps"`
	Weight     float64     `json:"weight"`
	Distance   float64     `json:"distance"`
	Unit       WorkoutUnit `json:"unit"`
}

// CueSettings is what the runner plays while the workout runs.
type CueSettings struct {
	Beeps        bool    `json:"beeps"        jsonschema:"Beep in the countdown and as each step starts."`
	SayStep      bool    `json:"sayStep"      jsonschema:"Say each exercise as it starts."`
	SayNext      bool    `json:"sayNext"      jsonschema:"Say the next exercise before it starts."`
	NextSeconds  float64 `json:"nextSeconds"  jsonschema:"How many seconds before, for sayNext."`
	SayCountdown bool    `json:"sayCountdown" jsonschema:"Count down 3, 2, 1."`
	SaySetStart  bool    `json:"saySetStart"  jsonschema:"Say when a set starts."`
	SaySetEnd    bool    `json:"saySetEnd"    jsonschema:"Say when a set completes."`
	SayDone      bool    `json:"sayDone"      jsonschema:"Say when the workout is complete."`
	// BetweenSetsSeconds is the wait between sets, 0 for none.
	BetweenSetsSeconds float64 `json:"betweenSetsSeconds" jsonschema:"Rest between sets, in seconds; 0 for none."`
}

// DefaultCues are the cue settings of a new workout.
func DefaultCues() CueSettings {
	return CueSettings{
		Beeps:        true,
		SayStep:      true,
		SayNext:      true,
		NextSeconds:  5,
		SayCountdown: true,
	}
}

// ParseWorkoutStructure reads a workout's structure blob: cue settings it lacks take their
// defaults, a set without rounds has one, and fields it does not know (from older versions) are
// dropped. A blob that does not parse is returned as an empty workout, with the error.
func ParseWorkoutStructure(s string) (WorkoutStructure, error) {

	out := WorkoutStructure{V: WorkoutStructureVersion, Sets: []WorkoutSet{}, Cues: DefaultCues()}

	var parsed struct {
		Sets []struct {
			WorkoutSet

			Rounds *int `json:"rounds"`
		} `json:"sets"`
		Cues json.RawMessage `json:"cues"`
	}

	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return out, err
	}

	if parsed.Sets == nil {
		return out, ErrNoWorkoutSets
	}

	// Decoding over the defaults keeps them for every cue the blob leaves out. Cues that do not
	// read leave the defaults, and the sets are still read.
	var cueErr error
	if len(parsed.Cues) > 0 {
		cues := DefaultCues()
		cueErr = json.Unmarshal(parsed.Cues, &cues)
		if cueErr == nil {
			out.Cues = cues
		}
	}

	for _, set := range parsed.Sets {

		next := set.WorkoutSet
		next.Rounds = 1

		if set.Rounds != nil {
			next.Rounds = *set.Rounds
		}

		if next.Steps == nil {
			next.Steps = []WorkoutStep{}
		}

		out.Sets = append(out.Sets, next)
	}

	return out, cueErr
}

// String writes the structure as the blob ParseWorkoutStructure reads.
func (s WorkoutStructure) String() string {

	b, err := json.Marshal(s)
	if err != nil {
		// Every field is a plain number, string, bool or slice of them, and the numbers come from JSON
		// so are never NaN or infinite, so this cannot fail.
		return ""
	}

	return string(b)
}
