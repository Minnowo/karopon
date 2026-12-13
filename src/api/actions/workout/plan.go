// What the plan actions send and take: a plan with its structure as an object, and the checks a
// plan must pass to be saved.

package workout

import (
	"encoding/json"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"math"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

// maxPlanStructureLen caps the size of a plan's stored structure, in bytes.
const maxPlanStructureLen = 256 * 1024

// maxPlanWeightPct caps a weight given as a percent of a training max.
const maxPlanWeightPct = 1000

// Plan is a saved plan as the API sends it. Week and Slot are the next workout, counting from 1; a
// week past the plan's last means a plan that does not repeat is done.
type Plan struct {
	ID        int                    `json:"id"`
	UserID    int                    `json:"user_id"`
	Name      string                 `json:"name"`
	Note      string                 `json:"note"`
	Structure database.PlanStructure `json:"structure"`
	Week      int                    `json:"week"`
	Slot      int                    `json:"slot"`
}

// PlanStructureIn is a plan's weeks, workouts and progression as a client sends them.
type PlanStructureIn struct {
	Weeks  int      `json:"weeks"            jsonschema:"How many weeks the plan runs, 1 to 52."`
	Slots  []SlotIn `json:"slots"            jsonschema:"The workouts done each week, in order. At least one."`
	TMs    []TMIn   `json:"tms,omitempty"    jsonschema:"Training maxes that weight_pct changes are taken from."`
	Rules  []RuleIn `json:"rules,omitempty"  jsonschema:"Progression rules, at most one per exercise."`
	Repeat bool     `json:"repeat,omitempty" jsonschema:"Start the weeks over after the last one."`
}

// SlotIn is one workout of each plan week, with what the weeks change in it.
type SlotIn struct {
	WorkoutID int        `json:"workout_id"        jsonschema:"The workout's id, from list_workouts."`
	Changes   []ChangeIn `json:"changes,omitempty" jsonschema:"Changes to the workout's steps from a week on."`
}

// ChangeIn sets targets of one step of a slot's workout from Week on, until a later change. The
// step is the Nth step of ExerciseID in the workout, counting from 1.
type ChangeIn struct {
	Week       int      `json:"week"                 jsonschema:"The first week the change applies to."`
	ExerciseID int      `json:"exercise_id"          jsonschema:"The step's exercise id."`
	Nth        int      `json:"nth"                  jsonschema:"Which step of that exercise in the workout, from 1."`
	Rounds     *int     `json:"rounds,omitempty"     jsonschema:"Rounds of the set holding the step."`
	Seconds    *float64 `json:"seconds,omitempty"    jsonschema:"Target seconds."`
	Reps       *float64 `json:"reps,omitempty"       jsonschema:"Target reps."`
	Weight     *float64 `json:"weight,omitempty"     jsonschema:"Target weight, in the step's unit."`
	WeightPct  *float64 `json:"weight_pct,omitempty" jsonschema:"Target weight as a percent of the training max."`
	Distance   *float64 `json:"distance,omitempty"   jsonschema:"Target distance, in the step's unit."`
}

// TMIn is the training max of one exercise.
type TMIn struct {
	ExerciseID int                  `json:"exercise_id"    jsonschema:"The exercise's id."`
	Weight     float64              `json:"weight"         jsonschema:"The training max."`
	Unit       database.WorkoutUnit `json:"unit"           jsonschema:"kg or lb."`
	Step       float64              `json:"step,omitempty" jsonschema:"Added each cycle of a repeating plan."`
}

// RuleIn is how one exercise's weight and reps move on from the plan's past runs.
type RuleIn struct {
	ExerciseID int                   `json:"exercise_id"        jsonschema:"The exercise's id."`
	Kind       database.PlanRuleKind `json:"kind"               jsonschema:"linear: weight up, the usual way to progress; double: reps up, then weight."`                                                                                                                                 //nolint:lll // a struct tag cannot wrap
	Step       float64               `json:"step"               jsonschema:"Weight added. Linear: after each run that hit every target, per run, not per week; a miss keeps the weight and a 3rd miss in a row takes off 10% of that run's top weight. Double: when reps pass max_reps."` //nolint:lll // a struct tag cannot wrap
	Unit       database.WorkoutUnit  `json:"unit"               jsonschema:"kg or lb."`
	MinReps    int                   `json:"min_reps,omitempty" jsonschema:"For double: the reps to start from."`
	MaxReps    int                   `json:"max_reps,omitempty" jsonschema:"For double: the reps before weight goes up."`
}

// toPlan is a stored plan as the API sends it. A structure that does not read is logged and sent
// as an empty plan, so one bad row does not hide the others.
func toPlan(p database.TblUserPlan) Plan {

	structure, err := database.ReadPlanStructure(p.Structure)
	if err != nil {
		log.Error().Err(err).Int("planID", p.ID).Msg("stored plan structure does not read")
	}

	return Plan{
		ID: p.ID, UserID: p.UserID, Name: p.Name, Note: p.Note, Structure: structure, Week: p.Week, Slot: p.Slot,
	}
}

// buildPlan checks a plan a client sent and makes the row to store. The position is left at 0;
// the database sets it.
func buildPlan(userID int, id int, name string, note string, in PlanStructureIn) (database.TblUserPlan, error) {

	row := database.TblUserPlan{ID: id, UserID: userID, Name: strings.TrimSpace(name), Note: note}

	if row.Name == "" {
		return row, action.Invalid(api.FieldProblem{
			Pointer: "#/name",
			Code:    api.CodePlanNameRequired,
			Detail:  "Enter a name for the plan.",
		})
	}

	structure, err := buildPlanStructure(in)
	if err != nil {
		return row, err
	}

	b, err := json.Marshal(structure)
	if err != nil {
		return row, action.Internal(api.CodePlanSaveFailed, "The plan could not be saved. Try again.")
	}

	row.Structure = string(b)

	if len(row.Structure) > maxPlanStructureLen {
		return row, action.Failed(
			http.StatusUnprocessableEntity,
			api.CodePlanTooLarge,
			"This plan is too large to save. Remove some workouts or weeks and try again.",
		)
	}

	return row, nil
}

// buildPlanStructure checks a plan's structure: weeks in range, at least one slot, each with a
// workout, and valid changes, training maxes and rules.
func buildPlanStructure(in PlanStructureIn) (database.PlanStructure, error) {

	out := database.PlanStructure{
		Weeks:  in.Weeks,
		Slots:  []database.PlanSlot{},
		TMs:    []database.PlanTM{},
		Rules:  []database.PlanRule{},
		Repeat: in.Repeat,
	}

	if len(in.Slots) == 0 {
		return out, action.Failed(
			http.StatusUnprocessableEntity,
			api.CodePlanEmpty,
			"This plan is empty. Add at least one workout.",
		)
	}

	if in.Weeks < 1 || in.Weeks > database.MaxPlanWeeks {
		return out, planUnreadable(fmt.Sprintf("A plan has 1 to %d weeks.", database.MaxPlanWeeks))
	}

	for i, slot := range in.Slots {

		if slot.WorkoutID < 1 {
			return out, planUnreadable(fmt.Sprintf("Workout %d of the week needs a workout id.", i+1))
		}

		next := database.PlanSlot{WorkoutID: slot.WorkoutID, Changes: []database.PlanChange{}}

		for j, c := range slot.Changes {
			if problem := checkPlanChange(c, in.Weeks); problem != "" {
				return out, planUnreadable(fmt.Sprintf("Workout %d, change %d: %s.", i+1, j+1, problem))
			}
			next.Changes = append(next.Changes, database.PlanChange(c))
		}

		out.Slots = append(out.Slots, next)
	}

	tms, err := checkPlanTMs(in.TMs)
	if err != nil {
		return out, err
	}

	rules, err := checkPlanRules(in.Rules)
	if err != nil {
		return out, err
	}

	out.TMs = tms
	out.Rules = rules

	return out, nil
}

// checkPlanChange says what is wrong with a change of a plan of weeks weeks, or "" when nothing is.
func checkPlanChange(c ChangeIn, weeks int) string {

	switch {
	case c.Week < 1 || c.Week > weeks:
		return fmt.Sprintf("week must be 1 to %d", weeks)
	case c.ExerciseID < 1:
		return "it needs an exercise id"
	case c.Nth < 1:
		return "nth counts from 1"
	case c.Rounds != nil && *c.Rounds < 1:
		return "rounds must be at least 1"
	case c.Weight != nil && c.WeightPct != nil:
		return "give weight or weight_pct, not both"
	case c.WeightPct != nil && *c.WeightPct > maxPlanWeightPct:
		return fmt.Sprintf("weight_pct is at most %d", maxPlanWeightPct)
	case !targetOK(c.Seconds) || !targetOK(c.Reps) || !targetOK(c.Weight) || !targetOK(c.WeightPct) ||
		!targetOK(c.Distance):
		return "targets cannot be negative"
	}

	return ""
}

// checkPlanTMs checks the training maxes: each names an exercise once, with a weight and step of
// at least 0, in a weight unit.
func checkPlanTMs(in []TMIn) ([]database.PlanTM, error) {

	out := make([]database.PlanTM, 0, len(in))
	seen := make(map[int]bool, len(in))

	for i, tm := range in {

		where := fmt.Sprintf("Training max %d", i+1)

		switch {
		case tm.ExerciseID < 1:
			return nil, planUnreadable(where + " needs an exercise id.")
		case seen[tm.ExerciseID]:
			return nil, planUnreadable(where + " is for an exercise that already has one.")
		case !targetOK(&tm.Weight) || !targetOK(&tm.Step):
			return nil, planUnreadable(where + " cannot be negative.")
		case !tm.Unit.ValidFor(database.StepKindWeighted):
			return nil, planUnreadable(where + " needs kg or lb.")
		}

		seen[tm.ExerciseID] = true
		out = append(out, database.PlanTM(tm))
	}

	return out, nil
}

// checkPlanRules checks the rules: each names an exercise once, with a known kind, a step of at
// least 0 in a weight unit, and for double progression a rep range from at least 1.
func checkPlanRules(in []RuleIn) ([]database.PlanRule, error) {

	out := make([]database.PlanRule, 0, len(in))
	seen := make(map[int]bool, len(in))

	for i, r := range in {

		where := fmt.Sprintf("Rule %d", i+1)

		switch {
		case r.ExerciseID < 1:
			return nil, planUnreadable(where + " needs an exercise id.")
		case seen[r.ExerciseID]:
			return nil, planUnreadable(where + " is for an exercise that already has one.")
		case !targetOK(&r.Step):
			return nil, planUnreadable(where + " cannot have a negative step.")
		case !r.Unit.ValidFor(database.StepKindWeighted):
			return nil, planUnreadable(where + " needs kg or lb.")
		case r.Kind != database.PlanRuleLinear && r.Kind != database.PlanRuleDouble:
			return nil, planUnreadable(where + " needs a kind: linear or double.")
		case r.Kind == database.PlanRuleDouble && (r.MinReps < 1 || r.MaxReps < r.MinReps):
			return nil, planUnreadable(where + " needs min_reps of at least 1 and max_reps of at least min_reps.")
		}

		seen[r.ExerciseID] = true
		out = append(out, database.PlanRule(r))
	}

	return out, nil
}

// targetOK reports whether v is nil (not set) or a finite number of at least 0.
func targetOK(v *float64) bool {
	return v == nil || (!math.IsNaN(*v) && !math.IsInf(*v, 0) && *v >= 0)
}

// planUnreadable is a plan the builder could not have sent, so for the UI it means a stale page.
// detail says what is wrong, for an AI or a script that sent it.
func planUnreadable(detail string) error {
	return action.Failed(http.StatusBadRequest, api.CodePlanUnreadable, detail)
}

// planNotFound answers a plan id that cannot be one of the user's.
func planNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodePlanNotFound,
		"This plan could not be found. Reload the page and try again.",
	)
}

// planGone answers a change to a plan that is not, or no longer, the user's.
func planGone() error {
	return action.Failed(
		http.StatusConflict,
		api.CodePlanNoLongerExists,
		"This plan no longer exists. Reload the page and try again.",
	)
}
