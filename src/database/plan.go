// The structure of a training plan and the order its workouts come in.

package database

import "encoding/json"

// PlanStructure is the JSON blob in TblUserPlan.Structure.
type PlanStructure struct {
	// Weeks is how many times the slots are done in turn.
	Weeks int `json:"weeks"`
	// Slots are the plan's workouts in the order they are done each week.
	Slots []PlanSlot `json:"slots"`
	// TMs are the training maxes that weights given as a percent are taken from, at most one per
	// exercise.
	TMs []PlanTM `json:"tms"`
	// Rules move an exercise's weight and reps on from the plan's past runs, at most one per
	// exercise. They are worked out when a run starts; nothing about them is stored.
	Rules []PlanRule `json:"rules"`
	// Repeat starts the weeks over after the last one instead of finishing the plan. The plan's
	// week keeps counting, so week Weeks+1 is the first week of the second cycle.
	Repeat bool `json:"repeat"`
}

// MaxPlanWeeks caps how many weeks a plan has, a year.
const MaxPlanWeeks = 52

// MaxPlanWeek is the furthest week a repeating plan moves to, so its week cannot overflow.
const MaxPlanWeek = 10000

// PlanRuleKind is how a rule moves an exercise on.
type PlanRuleKind string

const (
	// PlanRuleLinear adds Step after every run that hit its targets.
	PlanRuleLinear PlanRuleKind = "linear"
	// PlanRuleDouble adds a rep after every run that hit its targets, and past MaxReps adds Step
	// and starts again at MinReps.
	PlanRuleDouble PlanRuleKind = "double"
)

// PlanRule is the progression rule of one exercise in a plan. Step is in Unit, kg or lb.
type PlanRule struct {
	ExerciseID int          `json:"exercise_id"`
	Kind       PlanRuleKind `json:"kind"`
	Step       float64      `json:"step"`
	Unit       WorkoutUnit  `json:"unit"`
	MinReps    int          `json:"min_reps,omitempty"`
	MaxReps    int          `json:"max_reps,omitempty"`
}

// PlanTM is the training max of one exercise in a plan, in kg or lb. Step is added to it once for
// each cycle a repeating plan has done.
type PlanTM struct {
	ExerciseID int         `json:"exercise_id"`
	Weight     float64     `json:"weight"`
	Unit       WorkoutUnit `json:"unit"`
	Step       float64     `json:"step,omitempty"`
}

// PlanSlot is one workout of a plan week, with what each week changes in it.
type PlanSlot struct {
	WorkoutID int          `json:"workout_id"`
	Changes   []PlanChange `json:"changes"`
}

// PlanChange sets values of one step of a slot's workout for one week and the weeks after it,
// until a later change. The step is the Nth step (counting from 1) of ExerciseID in the workout,
// so it stays on the same exercise when other steps are added or moved. Nil values are not changed.
// Rounds is the number of rounds of the set holding the step. WeightPct gives the weight as a
// percent of the exercise's training max instead of Weight; a change has at most one of the two.
type PlanChange struct {
	Week       int      `json:"week"`
	ExerciseID int      `json:"exercise_id"`
	Nth        int      `json:"nth"`
	Rounds     *int     `json:"rounds,omitempty"`
	Seconds    *float64 `json:"seconds,omitempty"`
	Reps       *float64 `json:"reps,omitempty"`
	Weight     *float64 `json:"weight,omitempty"`
	WeightPct  *float64 `json:"weight_pct,omitempty"`
	Distance   *float64 `json:"distance,omitempty"`
}

// ParsePlanStructure reads a plan's structure blob.
func ParsePlanStructure(s string) (PlanStructure, error) {

	var out PlanStructure

	err := json.Unmarshal([]byte(s), &out)

	return out, err
}

// ReadPlanStructure reads a stored plan's structure blob for sending, with every list present
// (empty, not null) and weeks within 1 and MaxPlanWeeks. A blob that does not parse is returned as
// a plan of one week with no workouts, with the error.
func ReadPlanStructure(s string) (PlanStructure, error) {

	out, err := ParsePlanStructure(s)
	if err != nil {
		out = PlanStructure{}
	}

	out.Weeks = min(max(out.Weeks, 1), MaxPlanWeeks)

	if out.Slots == nil {
		out.Slots = []PlanSlot{}
	}

	for i := range out.Slots {
		if out.Slots[i].Changes == nil {
			out.Slots[i].Changes = []PlanChange{}
		}
	}

	if out.TMs == nil {
		out.TMs = []PlanTM{}
	}

	if out.Rules == nil {
		out.Rules = []PlanRule{}
	}

	return out, err
}

// NextPlanPosition returns the position after week and slot in plan s: the next slot, or the
// first slot of the next week after the last. A week past the plan's weeks means a plan that does
// not repeat is done.
func NextPlanPosition(s PlanStructure, week, slot int) (int, int) {
	return ClampPlanPosition(s, week, slot+1)
}

// ClampPlanPosition returns week and slot moved into plan s, for example after the plan was
// edited: a slot past the last moves to the first slot of the next week. In a plan that does not
// repeat a week past the end becomes the done position (weeks + 1, slot 1); a repeating plan goes
// on up to MaxPlanWeek.
func ClampPlanPosition(s PlanStructure, week, slot int) (int, int) {

	weeks, slots := s.Weeks, len(s.Slots)

	if slots < 1 {
		return weeks + 1, 1
	}

	week = max(week, 1)
	slot = max(slot, 1)

	if s.Repeat {
		return clampRepeatingPosition(slots, week, slot)
	}

	// Checked before moving on a week, so a huge week cannot overflow.
	if week > weeks {
		return weeks + 1, 1
	}

	if slot > slots {
		week++
		slot = 1
	}

	if week > weeks {
		return weeks + 1, 1
	}

	return week, slot
}

// clampRepeatingPosition is ClampPlanPosition for a repeating plan with slots workouts. Week and
// slot are at least 1.
func clampRepeatingPosition(slots, week, slot int) (int, int) {

	// Checked before moving on a week, so a huge week cannot overflow.
	if week > MaxPlanWeek {
		return MaxPlanWeek, min(slot, slots)
	}

	if slot <= slots {
		return week, slot
	}

	if week == MaxPlanWeek {
		return MaxPlanWeek, slots
	}

	return week + 1, 1
}

// PlanPositionAfterLog returns where a plan at week and slot moves to after a log run as its
// logWeek and logSlot: on to the next workout when the log was the plan's next workout, else
// unchanged, so an old or repeated run does not move the plan.
func PlanPositionAfterLog(s PlanStructure, week, slot, logWeek, logSlot int) (int, int) {

	if logWeek != week || logSlot != slot {
		return week, slot
	}

	return NextPlanPosition(s, week, slot)
}
