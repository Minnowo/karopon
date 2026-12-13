// What the workout actions send and take: a workout with its structure as an object, and the
// checks a workout must pass to be saved.

package workout

import (
	"encoding/json"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"
)

// maxWorkoutStructureLen caps the size of a workout's stored structure, in bytes.
const maxWorkoutStructureLen = 256 * 1024

// Workout is a saved workout as the API sends it.
type Workout struct {
	ID        int                       `json:"id"`
	UserID    int                       `json:"user_id"`
	Name      string                    `json:"name"`
	Note      string                    `json:"note"`
	Structure database.WorkoutStructure `json:"structure"`
}

// StructureIn is a workout's sets as a client sends them. Cues may be left out: a new workout gets
// the defaults and an edited one keeps its own. Apps made before the structure was an object send
// it as a JSON string, which is read the same way.
type StructureIn struct {
	Sets []SetIn               `json:"sets"           jsonschema:"The workout's sets in order. At least one."`
	Cues *database.CueSettings `json:"cues,omitempty" jsonschema:"What the runner says and plays. Leave out to keep them."`
}

// UnmarshalJSON reads the structure as an object, or as a JSON string holding one, as the Android
// app and older pages send it. An empty string is a workout with no sets.
func (s *StructureIn) UnmarshalJSON(b []byte) error {

	// A plain type, so decoding into it does not call this method again.
	type object StructureIn

	if len(b) == 0 || b[0] != '"' {
		return json.Unmarshal(b, (*object)(s))
	}

	var text string
	if err := json.Unmarshal(b, &text); err != nil {
		return err
	}

	if text == "" {
		*s = StructureIn{}
		return nil
	}

	return json.Unmarshal([]byte(text), (*object)(s))
}

// SetIn is one set of a workout.
type SetIn struct {
	Name                 string   `json:"name,omitempty"                 jsonschema:"Optional name, e.g. Warm up."`
	Rounds               int      `json:"rounds,omitempty"               jsonschema:"Times the steps are done in a row; 1 if left out."` //nolint:lll // a struct tag cannot wrap
	BetweenRoundsSeconds float64  `json:"betweenRoundsSeconds,omitempty" jsonschema:"Rest between rounds, in seconds."`
	Steps                []StepIn `json:"steps"                          jsonschema:"The steps in order. At least one."`
}

// StepIn is one step of a set: an exercise and its target.
type StepIn struct {
	ExerciseID int                  `json:"exercise_id"        jsonschema:"The exercise's id, from list_exercises."`
	Kind       database.StepKind    `json:"kind"               jsonschema:"timed, reps, weighted (reps and weight) or distance."` //nolint:lll // a struct tag cannot wrap
	Seconds    float64              `json:"seconds,omitempty"  jsonschema:"Target seconds, for a timed step."`
	Reps       float64              `json:"reps,omitempty"     jsonschema:"Target reps, for a reps or weighted step."`
	Weight     float64              `json:"weight,omitempty"   jsonschema:"Target weight in unit, for a weighted step."`
	Distance   float64              `json:"distance,omitempty" jsonschema:"Target distance in unit, for a distance step."`
	Unit       database.WorkoutUnit `json:"unit,omitempty"     jsonschema:"kg or lb if weighted; m, km, mi or yd if distance."` //nolint:lll // a struct tag cannot wrap
}

// toWorkout is a stored workout as the API sends it.
func toWorkout(w database.TblUserWorkout) Workout {
	return Workout{
		ID:        w.ID,
		UserID:    w.UserID,
		Name:      w.Name,
		Note:      w.Note,
		Structure: database.ParseWorkoutStructure(w.Structure),
	}
}

// buildWorkout checks a workout a client sent and makes the row to store, with cues as given or
// else the ones passed in.
func buildWorkout(
	userID int,
	id int,
	name string,
	note string,
	in StructureIn,
	cues database.CueSettings,
) (database.TblUserWorkout, error) {

	row := database.TblUserWorkout{ID: id, UserID: userID, Name: strings.TrimSpace(name), Note: note}

	if row.Name == "" {
		return row, action.Invalid(api.FieldProblem{
			Pointer: "#/name",
			Code:    api.CodeWorkoutNameRequired,
			Detail:  "Enter a name for the workout.",
		})
	}

	if in.Cues != nil {
		cues = *in.Cues
	}

	structure, err := buildStructure(in, cues)
	if err != nil {
		return row, err
	}

	row.Structure = structure.String()

	if len(row.Structure) > maxWorkoutStructureLen {
		return row, action.Failed(
			http.StatusUnprocessableEntity,
			api.CodeWorkoutTooLarge,
			"This workout is too large to save. Remove some steps and try again.",
		)
	}

	return row, nil
}

// buildStructure checks the sets a client sent: at least one, each with a step, each step with a
// known kind, a unit its kind can use, and no negative numbers.
func buildStructure(in StructureIn, cues database.CueSettings) (database.WorkoutStructure, error) {

	out := database.WorkoutStructure{V: database.WorkoutStructureVersion, Sets: []database.WorkoutSet{}, Cues: cues}

	if len(in.Sets) == 0 {
		return out, action.Failed(
			http.StatusUnprocessableEntity,
			api.CodeWorkoutEmpty,
			"This workout is empty. Add a set with at least one step.",
		)
	}

	if cues.NextSeconds < 0 || cues.BetweenSetsSeconds < 0 {
		return out, unreadable("Cue seconds cannot be negative.")
	}

	for i, set := range in.Sets {

		if len(set.Steps) == 0 {
			return out, &action.Error{Problem: api.Problem{
				Title:  http.StatusText(http.StatusUnprocessableEntity),
				Status: http.StatusUnprocessableEntity,
				Code:   api.CodeWorkoutSetEmpty,
				Params: api.Params{"set": i + 1},
				Detail: fmt.Sprintf("Set %d has no steps. Add a step to it or remove the set.", i+1),
			}}
		}

		rounds := set.Rounds
		if rounds == 0 {
			rounds = 1
		}

		if rounds < 1 || set.BetweenRoundsSeconds < 0 {
			return out, unreadable(fmt.Sprintf("Set %d needs at least 1 round and no negative rest.", i+1))
		}

		next := database.WorkoutSet{
			Name:                 set.Name,
			Rounds:               rounds,
			BetweenRoundsSeconds: set.BetweenRoundsSeconds,
			Steps:                []database.WorkoutStep{},
		}

		for j, step := range set.Steps {

			if err := checkStep(i+1, j+1, step); err != nil {
				return out, err
			}

			next.Steps = append(next.Steps, database.WorkoutStep(step))
		}

		out.Sets = append(out.Sets, next)
	}

	return out, nil
}

// checkStep checks one step; set and step count from 1, for the message.
func checkStep(set int, step int, s StepIn) error {

	where := fmt.Sprintf("Set %d, step %d", set, step)

	switch {
	case !s.Kind.Valid():
		return unreadable(where + " needs a kind: timed, reps, weighted or distance.")
	case !s.Unit.ValidFor(s.Kind):
		return unreadable(where + " has a unit its kind cannot use.")
	case s.Seconds < 0 || s.Reps < 0 || s.Weight < 0 || s.Distance < 0:
		return unreadable(where + " has a negative target.")
	}

	return nil
}

// unreadable is a workout the builder could not have sent, so for the UI it means a stale page.
// detail says what is wrong, for an AI or a script that sent it.
func unreadable(detail string) error {
	return action.Failed(http.StatusBadRequest, api.CodeWorkoutUnreadable, detail)
}

// workoutNotFound answers a workout id that cannot be one of the user's.
func workoutNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeWorkoutNotFound,
		"This workout could not be found. Reload the page and try again.",
	)
}
