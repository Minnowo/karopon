// Checks and answers shared by the workout run (workout log) actions. Runs are written by the
// workout runner, so a run that fails a check means a stale page for the UI; the detail says what
// is wrong for an AI or a script.

package workout

import (
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"
)

// RunIn is a run to save, as the workout runner writes it. Each step's segments are its start and
// stop times; they set the step's actual seconds and are not stored.
type RunIn struct {
	WorkoutLog RunLogIn    `json:"workoutlog"`
	Steps      []RunStepIn `json:"steps"      jsonschema:"The steps in the order they ran."`
}

// RunStepIn is one step of a run to save, with its segments.
type RunStepIn struct {
	Step     StepLogIn              `json:"step"`
	Segments []database.TimeSegment `json:"segments,omitempty" jsonschema:"When the step ran, without pauses."`
}

// RunUpdateIn is what can change in a saved run: its note, and what was done in its steps. The
// workout runner's edit form sends the whole run; the rest is ignored.
type RunUpdateIn struct {
	WorkoutLog RunNoteIn    `json:"workoutlog"`
	Steps      []StepDoneIn `json:"steps,omitempty" jsonschema:"Steps to change, by id; steps left out stay as they are."`
}

// RunNoteIn names a run and gives its note.
type RunNoteIn struct {
	ID   int    `json:"id"   jsonschema:"The run's id, from list_workout_runs."`
	Note string `json:"note" jsonschema:"The run's note; empty clears it."`
}

// StepDoneIn is what was done in one step of a saved run. All three are written, so send each.
type StepDoneIn struct {
	ID             int     `json:"id"              jsonschema:"The step's id, from list_workout_runs."`
	ActualReps     int     `json:"actual_reps"     jsonschema:"Reps done."`
	ActualWeight   float64 `json:"actual_weight"   jsonschema:"Weight used, in the step's unit."`
	ActualDistance float64 `json:"actual_distance" jsonschema:"Distance done, in the step's unit."`
}

// RunLogIn is the run itself. It has the fields of database.TblUserWorkoutLog, in the same order,
// so one converts to the other; only the ones every run has are required.
type RunLogIn struct {
	ID        int                 `json:"id,omitempty"         jsonschema:"Ignored: set when saved."`
	UserID    int                 `json:"user_id,omitempty"    jsonschema:"Ignored: a run is always the caller's."`
	WorkoutID *int                `json:"workout_id,omitempty" jsonschema:"The workout run, from list_workouts."`
	Created   database.TimeMillis `json:"created,omitzero"     jsonschema:"Ignored: set when saved."`
	Name      string              `json:"name"                 jsonschema:"The run's name, usually the workout's."`
	StartTime database.TimeMillis `json:"start_time"`
	StopTime  database.TimeMillis `json:"stop_time"`
	PausedMs  int64               `json:"paused_ms,omitempty"  jsonschema:"Time paused, in milliseconds."`
	Completed bool                `json:"completed,omitempty"  jsonschema:"Whether every step was done."`
	Note      string              `json:"note,omitempty"`
	PlanID    *int                `json:"plan_id,omitempty"    jsonschema:"The plan it was run as part of."`
	PlanWeek  int                 `json:"plan_week,omitempty"  jsonschema:"With plan_id: the plan week, from 1."`
	PlanSlot  int                 `json:"plan_slot,omitempty"  jsonschema:"With plan_id: that week's workout, from 1."`
}

// StepLogIn is one step of a run. It has the fields of database.TblUserWorkoutStepLog, in the same
// order, so one converts to the other; only where it was and what it was are required.
type StepLogIn struct {
	ID             int               `json:"id,omitempty"`
	UserID         int               `json:"user_id,omitempty"`
	WorkoutLogID   int               `json:"workoutlog_id,omitempty"`
	ExerciseID     *int              `json:"exercise_id,omitempty"     jsonschema:"The exercise, from list_exercises."`
	Name           string            `json:"name"                      jsonschema:"The exercise's name when it ran."`
	Kind           database.StepKind `json:"kind"                      jsonschema:"timed, reps, weighted or distance."`
	SetNumber      int               `json:"set"                       jsonschema:"The set, from 1."`
	Round          int               `json:"round"                     jsonschema:"The round of the set, from 1."`
	Step           int               `json:"step"                      jsonschema:"The step of the set, from 1."`
	TargetSeconds  int               `json:"target_seconds,omitempty"`
	TargetReps     int               `json:"target_reps,omitempty"`
	TargetWeight   float64           `json:"target_weight,omitempty"`
	TargetDistance float64           `json:"target_distance,omitempty"`
	ActualReps     int               `json:"actual_reps,omitempty"`
	ActualWeight   float64           `json:"actual_weight,omitempty"`
	ActualDistance float64           `json:"actual_distance,omitempty"`
	Unit           string            `json:"unit,omitempty"            jsonschema:"kg, lb, m, km, mi or yd, or empty."`
	ActualSeconds  int               `json:"actual_seconds,omitempty"  jsonschema:"Time on the step; 0 means skipped."`
}

// checkRun checks a new run's own fields and its steps, trimming names.
func checkRun(l *database.TblUserWorkoutLog, steps []database.TblUserWorkoutStepLog) error {

	l.Name = strings.TrimSpace(l.Name)

	switch {
	case l.Name == "":
		return runUnreadable("The run needs a name.")
	case l.StopTime.Time().Before(l.StartTime.Time()):
		return runUnreadable("The run stops before it starts.")
	case l.PausedMs < 0:
		return runUnreadable("Paused time cannot be negative.")
	case l.PlanID != nil && (l.PlanWeek < 1 || l.PlanSlot < 1):
		return runUnreadable("A run done as part of a plan needs its plan_week and plan_slot, from 1.")
	}

	for i := range steps {
		if problem := checkRunStep(&steps[i]); problem != "" {
			return runUnreadable(fmt.Sprintf("Step %d: %s.", i+1, problem))
		}
	}

	return nil
}

// newRun checks a run to save and makes it: at least one step, and segments that end after they
// start.
func newRun(in RunIn) (database.NewWorkoutLog, error) {

	out := database.NewWorkoutLog{
		WorkoutLog: database.TblUserWorkoutLog(in.WorkoutLog),
		Steps:      make([]database.NewWorkoutLogStep, 0, len(in.Steps)),
	}

	steps := make([]database.TblUserWorkoutStepLog, 0, len(in.Steps))
	for _, s := range in.Steps {
		steps = append(steps, database.TblUserWorkoutStepLog(s.Step))
	}

	if err := checkRun(&out.WorkoutLog, steps); err != nil {
		return out, err
	}

	if len(in.Steps) == 0 {
		return out, action.Failed(
			http.StatusUnprocessableEntity,
			api.CodeWorkoutLogNoSteps,
			"There is nothing to save yet. Finish at least one step first.",
		)
	}

	for i, s := range in.Steps {

		for _, seg := range s.Segments {
			if seg.StopTime.Time().Before(seg.StartTime.Time()) {
				return out, runUnreadable(fmt.Sprintf("Step %d: a segment stops before it starts.", i+1))
			}
		}

		out.Steps = append(out.Steps, database.NewWorkoutLogStep{Step: steps[i], Segments: s.Segments})
	}

	return out, nil
}

// checkRunStep says what is wrong with one step of a run, or "" when nothing is. It trims the
// step's name.
func checkRunStep(s *database.TblUserWorkoutStepLog) string {

	s.Name = strings.TrimSpace(s.Name)

	switch {
	case s.Name == "":
		return "it needs a name"
	case !s.Kind.Valid():
		return "kind must be timed, reps, weighted or distance"
	case s.SetNumber < 1 || s.Round < 1 || s.Step < 1:
		return "set, round and step count from 1"
	case !database.WorkoutUnit(s.Unit).ValidFor(s.Kind):
		return "its unit does not suit its kind"
	}

	return ""
}

// runUnreadable is a run the runner could not have written.
func runUnreadable(detail string) error {
	return action.Failed(http.StatusBadRequest, api.CodeWorkoutLogUnreadable, detail)
}

// runNotFound answers a run id that cannot be one of the user's.
func runNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeWorkoutLogNotFound,
		"This workout log could not be found. Reload the page and try again.",
	)
}

// runSavedNotLoaded answers a run that was saved but could not be read back.
func runSavedNotLoaded() error {
	return action.Internal(
		api.CodeWorkoutLogSavedNotLoaded,
		"The workout log was saved, but could not be loaded back. Reload the page to see it.",
	)
}
