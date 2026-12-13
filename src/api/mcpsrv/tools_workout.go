package mcpsrv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"karopon/src/database"
	"strconv"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// maxRangeDays caps a date range, so one call stays well inside the server's write timeout.
const maxRangeDays = 366

// errRangeTooLong is a date range over maxRangeDays.
var errRangeTooLong = errors.New("a date range covers at most a year; ask for a shorter one")

// errBadDate is a date argument that is not YYYY-MM-DD.
var errBadDate = errors.New("dates are written YYYY-MM-DD")

// defaultRangeDays is how far back a date range goes when no start is given.
const defaultRangeDays = 30

// defaultHistorySessions is how many of an exercise's latest sessions its history gives by default.
const defaultHistorySessions = 20

// workoutStructure is the part of a workout's structure blob (see structure.ts in the UI) a tool
// shows: its sets and their steps.
type workoutStructure struct {
	Sets []struct {
		Name   string `json:"name"`
		Rounds int    `json:"rounds"`
		Steps  []struct {
			ExerciseID int               `json:"exercise_id"`
			Kind       database.StepKind `json:"kind"`
			Seconds    int               `json:"seconds"`
			Reps       int               `json:"reps"`
			Weight     float64           `json:"weight"`
			Distance   float64           `json:"distance"`
			Unit       string            `json:"unit"`
		} `json:"steps"`
	} `json:"sets"`
}

type workoutView struct {
	ID   int              `json:"id"`
	Name string           `json:"name"`
	Note string           `json:"note,omitempty"`
	Sets []workoutSetView `json:"sets"`
}

type workoutSetView struct {
	Name   string   `json:"name,omitempty"`
	Rounds int      `json:"rounds"`
	Steps  []string `json:"steps"`
}

// compactWorkout shapes a saved workout: each step as "exercise: target unit".
func compactWorkout(w database.TblUserWorkout, exerciseNames map[int]string) workoutView {

	out := workoutView{ID: w.ID, Name: w.Name, Note: w.Note, Sets: []workoutSetView{}}

	var st workoutStructure
	if json.Unmarshal([]byte(w.Structure), &st) != nil {
		return out
	}

	for _, set := range st.Sets {
		v := workoutSetView{Name: set.Name, Rounds: set.Rounds, Steps: []string{}}
		for _, step := range set.Steps {
			target := stepTarget(database.TblUserWorkoutStepLog{
				Kind: step.Kind, TargetSeconds: step.Seconds, TargetReps: step.Reps,
				TargetWeight: step.Weight, TargetDistance: step.Distance,
			})
			text := exerciseNames[step.ExerciseID] + ": " + target
			if step.Unit != "" {
				text += " " + step.Unit
			}
			v.Steps = append(v.Steps, text)
		}
		out.Sets = append(out.Sets, v)
	}

	return out
}

// dateRange reads the "from" and "to" arguments, dates in tz. To is the end of its day; without
// from, the range starts defaultRangeDays before to.
func dateRange(req mcp.CallToolRequest, tz *time.Location) (time.Time, time.Time, error) {

	now := time.Now().In(tz)
	to := now

	if raw := req.GetString("to", ""); raw != "" {
		d, err := time.ParseInLocation("2006-01-02", raw, tz)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("to: %w, e.g. %s", errBadDate, now.Format("2006-01-02"))
		}
		to = d.AddDate(0, 0, 1).Add(-time.Millisecond)
	}

	from := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, tz).AddDate(0, 0, -defaultRangeDays)

	if raw := req.GetString("from", ""); raw != "" {
		d, err := time.ParseInLocation("2006-01-02", raw, tz)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("from: %w, e.g. %s", errBadDate, now.Format("2006-01-02"))
		}
		from = d
	}

	if from.Before(to.AddDate(0, 0, -maxRangeDays-1)) {
		return time.Time{}, time.Time{}, errRangeTooLong
	}

	return from, to, nil
}

// planNames loads the user's plans and names them by id. Plans are optional context for runs, so
// a failure gives no names rather than an error.
func (s *Server) planNames(ctx context.Context) map[int]string {

	var plans []database.TblUserPlan
	if s.callAPI(ctx, "GET", "/api/plans", nil, &plans) != nil {
		return nil
	}

	out := make(map[int]string, len(plans))
	for _, p := range plans {
		out[p.ID] = p.Name
	}

	return out
}

// exerciseNames loads the user's exercises and names them by id.
func (s *Server) exerciseNames(ctx context.Context) (map[int]string, []database.TblUserExercise, error) {

	var exercises []database.TblUserExercise
	if err := s.callAPI(ctx, "GET", "/api/exercises", nil, &exercises); err != nil {
		return nil, nil, err
	}

	out := make(map[int]string, len(exercises))
	for _, e := range exercises {
		out[e.ID] = e.Name
	}

	return out, exercises, nil
}

func (s *Server) addWorkoutTools(m *server.MCPServer) {

	s.add(m, needs(database.PermListWorkouts, database.PermListExercises), mcp.NewTool("summarize_workouts",
		mcp.WithDescription("The user's saved workouts: their sets, rounds and each step's target."),
		mcp.WithReadOnlyHintAnnotation(true),
	), s.listWorkouts)

	s.add(m, needs(database.PermListWorkoutRuns, database.PermListPlans), mcp.NewTool("summarize_workout_runs",
		mcp.WithDescription("Workouts the user did, newest first, with every set of every exercise: "+
			"the target and what was done (reps x weight, reps, seconds or distance; \"skipped\" for a skipped set)."),
		fromArg, toArg,
		mcp.WithReadOnlyHintAnnotation(true),
	), s.listWorkoutRuns)

	s.add(m, needs(database.PermListExercises, database.PermGetExerciseHistory), mcp.NewTool(
		"summarize_exercise_history",
		mcp.WithDescription("Every recent session of one exercise, newest first, with the heaviest set and the best "+
			"estimated one rep max (Brzycki, from sets of 12 reps or fewer)."),
		mcp.WithString(
			"exercise",
			mcp.Required(),
			mcp.Description("The exercise's name, as in summarize_workouts, or its id."),
		),
		mcp.WithNumber("sessions", mcp.Description("How many of the latest sessions to give. Defaults to 20.")),
		mcp.WithReadOnlyHintAnnotation(true),
	), s.getExerciseHistory)

	s.add(
		m,
		needs(database.PermListPlans, database.PermListWorkouts, database.PermListExercises),
		mcp.NewTool("summarize_plans",
			mcp.WithDescription("The user's training plans: their workouts in order, where each plan is up to and the "+
				"next workout, training maxes and auto progression rules."),
			mcp.WithReadOnlyHintAnnotation(true),
		),
		s.listPlans,
	)
}

func (s *Server) listWorkouts(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	names, _, err := s.exerciseNames(ctx)
	if err != nil {
		return result(nil, err)
	}

	var workouts []database.TblUserWorkout
	if err := s.callAPI(ctx, "GET", "/api/workouts", nil, &workouts); err != nil {
		return result(nil, err)
	}

	out := make([]workoutView, 0, len(workouts))
	for _, w := range workouts {
		out = append(out, compactWorkout(w, names))
	}

	return result(out, nil)
}

func (s *Server) listWorkoutRuns(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	tz := timeZone(ctx)

	from, to, err := dateRange(req, tz)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	logs, err := pageBack(ctx, s, "/api/workoutlogs", from, to,
		func(l database.WorkoutLogWithSteps) time.Time { return l.WorkoutLog.StartTime.Time() })
	if err != nil {
		return result(nil, err)
	}

	plans := s.planNames(ctx)
	out := make([]runView, 0, len(logs))
	for _, l := range logs {
		out = append(out, compactRun(l, tz, plans))
	}

	return result(out, nil)
}

// sessionView is one session of an exercise.
type sessionView struct {
	RunID   int          `json:"run_id"`
	Date    string       `json:"date"`
	Workout string       `json:"workout"`
	Sets    exerciseView `json:"sets"`
}

type historyView struct {
	Exercise     string        `json:"exercise"`
	Heaviest     string        `json:"heaviest,omitempty"`
	BestMax      string        `json:"best_estimated_max,omitempty"`
	Sessions     []sessionView `json:"sessions"`
	MoreSessions bool          `json:"more_sessions,omitempty"`
}

// findExercise finds an exercise by id or by name, ignoring case.
func findExercise(exercises []database.TblUserExercise, key string) (database.TblUserExercise, bool) {

	id, idErr := strconv.Atoi(key)

	for _, e := range exercises {
		if (idErr == nil && e.ID == id) || strings.EqualFold(e.Name, strings.TrimSpace(key)) {
			return e, true
		}
	}

	return database.TblUserExercise{}, false
}

// compactHistory shapes an exercise's history: its sessions, newest first, at most limit, with the
// heaviest set and best estimated max over every session given.
func compactHistory(
	ex database.TblUserExercise,
	logs []database.WorkoutLogWithSteps,
	tz *time.Location,
	limit int,
) historyView {

	out := historyView{Exercise: ex.Name, Sessions: []sessionView{}}

	var heaviest, best float64
	unit := ""

	for _, l := range logs {

		var steps []database.TblUserWorkoutStepLog
		for _, st := range l.Steps {
			if st.ExerciseID != nil && *st.ExerciseID == ex.ID {
				steps = append(steps, st)
			}
		}
		if len(steps) == 0 {
			continue
		}

		for _, st := range steps {
			if st.Kind != database.StepKindWeighted || st.ActualSeconds == 0 {
				continue
			}
			unit = st.Unit
			heaviest = max(heaviest, st.ActualWeight)
			best = max(best, estimatedMax(st.ActualWeight, st.ActualReps))
		}

		if len(out.Sessions) == limit {
			out.MoreSessions = true

			continue
		}

		sets := groupSets(steps)
		out.Sessions = append(out.Sessions, sessionView{
			RunID:   l.WorkoutLog.ID,
			Date:    l.WorkoutLog.StartTime.Time().In(tz).Format(dateLayout),
			Workout: l.WorkoutLog.Name,
			Sets:    sets[0],
		})
	}

	if heaviest > 0 {
		out.Heaviest = num(heaviest) + " " + unit
	}
	if best > 0 {
		out.BestMax = num(float64(int(best*10+0.5))/10) + " " + unit
	}

	return out
}

func (s *Server) getExerciseHistory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	key, err := req.RequireString("exercise")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	_, exercises, err := s.exerciseNames(ctx)
	if err != nil {
		return result(nil, err)
	}

	ex, ok := findExercise(exercises, key)
	if !ok {
		names := make([]string, 0, len(exercises))
		for _, e := range exercises {
			names = append(names, e.Name)
		}

		return mcp.NewToolResultError("No exercise is called " + strconv.Quote(key) +
			". The user's exercises are: " + strings.Join(names, ", ")), nil
	}

	var logs []database.WorkoutLogWithSteps
	if err := s.callAPI(ctx, "GET", "/api/exercises/"+strconv.Itoa(ex.ID)+"/history", nil, &logs); err != nil {
		return result(nil, err)
	}

	limit := max(1, req.GetInt("sessions", defaultHistorySessions))

	return result(compactHistory(ex, logs, timeZone(ctx), limit), nil)
}

type planView struct {
	ID              int      `json:"id"`
	Name            string   `json:"name"`
	Note            string   `json:"note,omitempty"`
	Position        string   `json:"position"`
	NextWorkout     string   `json:"next_workout,omitempty"`
	Workouts        []string `json:"workouts_in_order"`
	TrainingMaxes   []string `json:"training_maxes,omitempty"`
	AutoProgression []string `json:"auto_progression,omitempty"`
}

// compactPlan shapes a plan. Its week by week targets are worked out by the app when a run starts
// and are not given here.
func compactPlan(p database.TblUserPlan, workoutNames, exerciseNames map[int]string) planView {

	out := planView{ID: p.ID, Name: p.Name, Note: p.Note, Workouts: []string{}}

	st, err := database.ParsePlanStructure(p.Structure)
	if err != nil || st.Weeks < 1 {
		out.Position = "unreadable plan"

		return out
	}

	for _, slot := range st.Slots {
		out.Workouts = append(out.Workouts, workoutNames[slot.WorkoutID])
	}

	switch {
	case st.Repeat:
		out.Position = fmt.Sprintf("cycle %d, week %d of %d", (p.Week-1)/st.Weeks+1, (p.Week-1)%st.Weeks+1, st.Weeks)
	case p.Week > st.Weeks:
		out.Position = "finished"
	default:
		out.Position = fmt.Sprintf("week %d of %d", p.Week, st.Weeks)
	}

	if out.Position != "finished" && p.Slot >= 1 && p.Slot <= len(st.Slots) {
		out.NextWorkout = workoutNames[st.Slots[p.Slot-1].WorkoutID]
	}

	for _, tm := range st.TMs {
		text := exerciseNames[tm.ExerciseID] + ": " + num(tm.Weight) + " " + string(tm.Unit)
		if st.Repeat && tm.Step > 0 {
			text += ", +" + num(tm.Step) + " " + string(tm.Unit) + " each cycle"
		}
		out.TrainingMaxes = append(out.TrainingMaxes, text)
	}

	for _, r := range st.Rules {
		text := exerciseNames[r.ExerciseID] + ": "
		if r.Kind == database.PlanRuleDouble {
			text += fmt.Sprintf(
				"double progression, %d to %d reps, then +%s %s",
				r.MinReps,
				r.MaxReps,
				num(r.Step),
				r.Unit,
			)
		} else {
			text += "linear, +" + num(r.Step) + " " + string(r.Unit) + " after a run that hits every set"
		}
		out.AutoProgression = append(out.AutoProgression, text)
	}

	return out
}

func (s *Server) listPlans(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	exercises, _, err := s.exerciseNames(ctx)
	if err != nil {
		return result(nil, err)
	}

	var workouts []database.TblUserWorkout
	if err := s.callAPI(ctx, "GET", "/api/workouts", nil, &workouts); err != nil {
		return result(nil, err)
	}

	workoutNames := make(map[int]string, len(workouts))
	for _, w := range workouts {
		workoutNames[w.ID] = w.Name
	}

	var plans []database.TblUserPlan
	if err := s.callAPI(ctx, "GET", "/api/plans", nil, &plans); err != nil {
		return result(nil, err)
	}

	out := make([]planView, 0, len(plans))
	for _, p := range plans {
		out = append(out, compactPlan(p, workoutNames, exercises))
	}

	return result(out, nil)
}
