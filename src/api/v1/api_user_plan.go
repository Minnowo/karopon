package v1

import (
	"errors"
	"karopon/src/database"
	"math"
	"strings"
)

var (
	ErrPlanEmptyName              = errors.New("plan cannot have an empty name")
	ErrPlanStructureTooLarge      = errors.New("plan structure is too large")
	ErrPlanStructureInvalid       = errors.New("plan structure is not valid")
	ErrPlanNoSlots                = errors.New("plan must have at least one workout")
	ErrPlanInvalidPosition        = errors.New("plan week and slot must be >= 1")
	ErrWorkoutLogInvalidPlanPlace = errors.New("workout log plan week and slot must be >= 1 with a plan")
)

// maxPlanStructureLen caps the size of a plan's structure blob.
const maxPlanStructureLen = 256 * 1024

// maxPlanWeeks caps how many weeks a plan has, a year.
const maxPlanWeeks = 52

// maxPlanWeightPct caps a weight given as a percent of a training max.
const maxPlanWeightPct = 1000

// validPlanValue reports whether v is a target a plan change may set: nil (not changed) or a
// finite number of at least 0.
func validPlanValue(v *float64) bool {
	return v == nil || (!math.IsNaN(*v) && !math.IsInf(*v, 0) && *v >= 0)
}

func validatePlanChange(c database.PlanChange, weeks int) bool {

	if c.Week < 1 || c.Week > weeks || c.ExerciseID < 1 || c.Nth < 1 {
		return false
	}

	if c.Rounds != nil && *c.Rounds < 1 {
		return false
	}

	if c.Weight != nil && c.WeightPct != nil {
		return false
	}

	if c.WeightPct != nil && *c.WeightPct > maxPlanWeightPct {
		return false
	}

	return validPlanValue(c.Seconds) && validPlanValue(c.Reps) &&
		validPlanValue(c.Weight) && validPlanValue(c.WeightPct) && validPlanValue(c.Distance)
}

// validatePlanTMs reports whether every training max names an exercise, at most once, with a
// weight and a step per cycle of at least 0, in a weight unit.
func validatePlanTMs(tms []database.PlanTM) bool {

	seen := make(map[int]bool, len(tms))

	for _, tm := range tms {

		if tm.ExerciseID < 1 || seen[tm.ExerciseID] {
			return false
		}

		seen[tm.ExerciseID] = true

		if !validPlanValue(&tm.Weight) || !validPlanValue(&tm.Step) || !tm.Unit.ValidFor(database.StepKindWeighted) {
			return false
		}
	}

	return true
}

// validatePlanRules reports whether every rule names an exercise, at most once, with a known kind,
// a step of at least 0 in a weight unit, and for double progression a rep range from at least 1.
func validatePlanRules(rules []database.PlanRule) bool {

	seen := make(map[int]bool, len(rules))

	for _, r := range rules {

		if r.ExerciseID < 1 || seen[r.ExerciseID] {
			return false
		}

		seen[r.ExerciseID] = true

		if !validPlanValue(&r.Step) || !r.Unit.ValidFor(database.StepKindWeighted) {
			return false
		}

		switch r.Kind {
		case database.PlanRuleLinear:
		case database.PlanRuleDouble:
			if r.MinReps < 1 || r.MaxReps < r.MinReps {
				return false
			}
		default:
			return false
		}
	}

	return true
}

func validatePlan(p *database.TblUserPlan) error {

	p.Name = strings.TrimSpace(p.Name)

	if p.Name == "" {
		return ErrPlanEmptyName
	}

	if len(p.Structure) > maxPlanStructureLen {
		return ErrPlanStructureTooLarge
	}

	if p.Structure == "" {
		return ErrPlanNoSlots
	}

	s, err := database.ParsePlanStructure(p.Structure)

	if err != nil {
		return ErrPlanStructureInvalid
	}

	if len(s.Slots) == 0 {
		return ErrPlanNoSlots
	}

	// Weeks are a number input in the plan builder with these bounds, so a bad one means a stale page.
	if s.Weeks < 1 || s.Weeks > maxPlanWeeks {
		return ErrPlanStructureInvalid
	}

	if !validatePlanTMs(s.TMs) || !validatePlanRules(s.Rules) {
		return ErrPlanStructureInvalid
	}

	for _, slot := range s.Slots {

		if slot.WorkoutID < 1 {
			return ErrPlanStructureInvalid
		}

		for _, c := range slot.Changes {
			if !validatePlanChange(c, s.Weeks) {
				return ErrPlanStructureInvalid
			}
		}
	}

	return nil
}
