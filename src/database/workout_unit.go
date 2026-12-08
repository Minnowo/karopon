// Units of workout steps: the fixed list a weighted or distance step can use.

package database

// WorkoutUnit is the unit of a workout step's weight or distance.
// Timed and reps steps have no unit, stored as "".
type WorkoutUnit string

const (
	WorkoutUnitKg WorkoutUnit = "kg"
	WorkoutUnitLb WorkoutUnit = "lb"
	WorkoutUnitM  WorkoutUnit = "m"
	WorkoutUnitKm WorkoutUnit = "km"
	WorkoutUnitMi WorkoutUnit = "mi"
	WorkoutUnitYd WorkoutUnit = "yd"
)

// ValidFor reports whether u is a unit a step of the given kind may have:
// kg or lb for weighted steps, m, km, mi or yd for distance steps, and none
// for every other kind.
func (u WorkoutUnit) ValidFor(kind StepKind) bool {
	switch kind {
	case StepKindWeighted:
		return u == WorkoutUnitKg || u == WorkoutUnitLb
	case StepKindDistance:
		return u == WorkoutUnitM || u == WorkoutUnitKm || u == WorkoutUnitMi || u == WorkoutUnitYd
	case StepKindTimed, StepKindReps:
		return u == ""
	default:
		return u == ""
	}
}
