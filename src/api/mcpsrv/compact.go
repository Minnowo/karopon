// Compact shapes of API answers for MCP tools: what an AI needs to talk about the data, in far
// fewer tokens than the API's own JSON. Dates are local to the tool's time zone, sets are grouped
// by exercise, units are given once, and internal ids are left out except the ones a later call
// needs.

package mcpsrv

import (
	"karopon/src/database"
	"strconv"
	"time"
)

// dateLayout is how tools write a date and time, in the time zone of the MCP URL.
const dateLayout = "2006-01-02 15:04"

// runView is one workout run.
type runView struct {
	ID        int            `json:"id"`
	Date      string         `json:"date"`
	Workout   string         `json:"workout"`
	Minutes   int            `json:"minutes"`
	Completed bool           `json:"completed"`
	Plan      string         `json:"plan,omitempty"`
	Note      string         `json:"note,omitempty"`
	Exercises []exerciseView `json:"exercises"`
}

// exerciseView is the sets of one exercise in a run, in order. Target is given once when every
// set had the same one, else Targets holds each set's. Weights and distances are in Unit.
type exerciseView struct {
	Name    string   `json:"name"`
	Unit    string   `json:"unit,omitempty"`
	Target  string   `json:"target,omitempty"`
	Targets []string `json:"targets,omitempty"`
	Done    []string `json:"done"`
}

// num writes a number without trailing zeros: 100, 102.5.
func num(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// stepTarget and stepDone write a set's target and what was done, by kind: "5 x 100" for
// weighted, "15" for reps, "45s" for timed, "5.2" for distance.
func stepTarget(s database.TblUserWorkoutStepLog) string {

	switch s.Kind {
	case database.StepKindWeighted:
		return strconv.Itoa(s.TargetReps) + " x " + num(s.TargetWeight)
	case database.StepKindReps:
		return strconv.Itoa(s.TargetReps)
	case database.StepKindTimed:
		return strconv.Itoa(s.TargetSeconds) + "s"
	case database.StepKindDistance:
		return num(s.TargetDistance)
	default:
		return ""
	}
}

func stepDone(s database.TblUserWorkoutStepLog) string {

	if s.ActualSeconds == 0 {
		return "skipped"
	}

	switch s.Kind {
	case database.StepKindWeighted:
		return strconv.Itoa(s.ActualReps) + " x " + num(s.ActualWeight)
	case database.StepKindReps:
		return strconv.Itoa(s.ActualReps)
	case database.StepKindTimed:
		return strconv.Itoa(s.ActualSeconds) + "s"
	case database.StepKindDistance:
		return num(s.ActualDistance)
	default:
		return ""
	}
}

// compactRun shapes a run. planNames names the user's plans by id, for runs done as part of one.
func compactRun(l database.WorkoutLogWithSteps, tz *time.Location, planNames map[int]string) runView {

	w := l.WorkoutLog
	active := w.StopTime.Time().Sub(w.StartTime.Time()) - time.Duration(w.PausedMs)*time.Millisecond

	out := runView{
		ID:        w.ID,
		Date:      w.StartTime.Time().In(tz).Format(dateLayout),
		Workout:   w.Name,
		Minutes:   int(active / time.Minute),
		Completed: w.Completed,
		Note:      w.Note,
		Exercises: groupSets(l.Steps),
	}

	if w.PlanID != nil {
		if name, ok := planNames[*w.PlanID]; ok {
			out.Plan = name + ", week " + strconv.Itoa(w.PlanWeek)
		}
	}

	return out
}

// groupSets groups steps by exercise name, in the order each first appears.
func groupSets(steps []database.TblUserWorkoutStepLog) []exerciseView {

	var out []exerciseView
	index := map[string]int{}

	for _, s := range steps {
		i, ok := index[s.Name]
		if !ok {
			i = len(out)
			index[s.Name] = i
			out = append(out, exerciseView{Name: s.Name, Unit: s.Unit})
		}
		out[i].Targets = append(out[i].Targets, stepTarget(s))
		out[i].Done = append(out[i].Done, stepDone(s))
	}

	for i := range out {
		if allSame(out[i].Targets) {
			out[i].Target = out[i].Targets[0]
			out[i].Targets = nil
		}
	}

	return out
}

func allSame(xs []string) bool {

	for _, x := range xs {
		if x != xs[0] {
			return false
		}
	}

	return len(xs) > 0
}

// maxEstimateReps is the most reps a set may have to give a one rep max estimate (decision D5).
const maxEstimateReps = 12

// estimatedMax is the Brzycki estimate of the one rep max from a set, or 0 when the set has no
// weight or more than maxEstimateReps reps.
func estimatedMax(weight float64, reps int) float64 {

	if weight <= 0 || reps < 1 || reps > maxEstimateReps {
		return 0
	}

	return weight * 36 / float64(37-reps)
}
