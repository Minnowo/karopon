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
	TMs []PlanTM `json:"tms,omitempty"`
}

// PlanTM is the training max of one exercise in a plan, in kg or lb.
type PlanTM struct {
	ExerciseID int         `json:"exercise_id"`
	Weight     float64     `json:"weight"`
	Unit       WorkoutUnit `json:"unit"`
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

// NextPlanPosition returns the position after week and slot in a plan of the given weeks and
// slots: the next slot, or the first slot of the next week after the last. A week past weeks
// means the plan is done.
func NextPlanPosition(weeks, slots, week, slot int) (int, int) {
	return ClampPlanPosition(weeks, slots, week, slot+1)
}

// ClampPlanPosition returns week and slot moved into a plan of the given weeks and slots, for
// example after the plan was edited: a slot past the last moves to the first slot of the next
// week, and a week past the end becomes the done position (weeks + 1, slot 1).
func ClampPlanPosition(weeks, slots, week, slot int) (int, int) {

	if slots < 1 {
		return weeks + 1, 1
	}

	week = max(week, 1)
	slot = max(slot, 1)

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

// PlanPositionAfterLog returns where a plan at week and slot moves to after a log run as its
// logWeek and logSlot: on to the next workout when the log was the plan's next workout, else
// unchanged, so an old or repeated run does not move the plan.
func PlanPositionAfterLog(s PlanStructure, week, slot, logWeek, logSlot int) (int, int) {

	if logWeek != week || logSlot != slot {
		return week, slot
	}

	return NextPlanPosition(s.Weeks, len(s.Slots), week, slot)
}
