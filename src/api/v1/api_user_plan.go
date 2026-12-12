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

	return validPlanValue(c.Seconds) && validPlanValue(c.Reps) &&
		validPlanValue(c.Weight) && validPlanValue(c.Distance)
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
