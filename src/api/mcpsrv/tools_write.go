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

// errBadArgs is a tool call whose arguments do not have the shape the tool's schema gives.
var errBadArgs = errors.New("the arguments do not match the tool's schema")

// defaultRunMinutes is how long a logged run took when the call does not say.
const defaultRunMinutes = 30

// whenArg is the time a new entry happened at, shared by the logging tools.
var whenArg = mcp.WithString("when",
	mcp.Description("When it happened, YYYY-MM-DD HH:MM or YYYY-MM-DD (noon). Defaults to now."))

// idArg is the id of the entry a tool changes or deletes, as the list tools give it.
func idArg(what string) mcp.ToolOption {
	return mcp.WithNumber("id", mcp.Required(), mcp.Description("The id of the "+what+", from the list tool."))
}

// decodeArgs reads a tool call's arguments into out.
func decodeArgs(req mcp.CallToolRequest, out any) error {

	b, err := json.Marshal(req.GetArguments())
	if err != nil {
		return err
	}

	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("%w: %w", errBadArgs, err)
	}

	return nil
}

// parseWhen reads a "when" argument in tz: a date and time, or a date alone, taken as noon. An
// empty one is now.
func parseWhen(raw string, tz *time.Location) (time.Time, error) {

	if raw == "" {
		return time.Now(), nil
	}

	if t, err := time.ParseInLocation(dateLayout, raw, tz); err == nil {
		return t, nil
	}

	if d, err := time.ParseInLocation("2006-01-02", raw, tz); err == nil {
		return d.Add(12 * time.Hour), nil
	}

	return time.Time{}, fmt.Errorf("%w: give when as YYYY-MM-DD HH:MM", errBadDate)
}

// toolError is a tool result with an error the AI can read and act on.
func toolError(err error) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError(err.Error()), nil
}

// deleteTool is a tool that deletes one entry by id through an API route taking {"id": n}.
func (s *Server) deleteTool(path, what string) server.ToolHandlerFunc {

	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

		id := req.GetInt("id", 0)
		if id <= 0 {
			return mcp.NewToolResultError("Give the id of the " + what + " to delete."), nil
		}

		if err := s.callAPI(ctx, "POST", path, map[string]int{"id": id}, nil); err != nil {
			return result(nil, err)
		}

		return mcp.NewToolResultText("Deleted " + what + " " + strconv.Itoa(id) + "."), nil
	}
}

func (s *Server) addWriteTools(m *server.MCPServer) {

	s.add(m, needs(database.PermListFoods, database.PermCreateEventLog), mcp.NewTool("log_meal",
		mcp.WithDescription("Log a meal from the user's saved foods (see summarize_foods). Each food's macros are "+
			"worked out from the saved food and the amount."),
		mcp.WithString("event", mcp.Required(), mcp.Description("The meal's name, such as lunch.")),
		mcp.WithArray("foods", mcp.Required(), mcp.Description("What was eaten."), mcp.Items(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":   map[string]any{"type": "string", "description": "A saved food's name."},
				"amount": map[string]any{"type": "number", "description": "How much, in the saved food's unit."},
			},
			"required": []string{"name", "amount"},
		})),
		whenArg,
		mcp.WithNumber("blood_glucose", mcp.Description("Blood glucose before the meal, if measured.")),
		mcp.WithNumber("insulin_taken", mcp.Description("Insulin units taken for the meal, if any.")),
	), s.logMeal)

	s.add(m, needs(database.PermDeleteEventLog), mcp.NewTool("delete_meal",
		mcp.WithDescription("Delete a logged meal."),
		idArg("meal"), mcp.WithDestructiveHintAnnotation(true),
	), s.deleteTool("/api/eventlog/delete", "meal"))

	s.add(m, needs(database.PermListBodyMetrics, database.PermCreateBodyLog), mcp.NewTool("log_body_measurements",
		mcp.WithDescription("Log body measurements, such as weight, by the names summarize_body_logs shows."),
		mcp.WithObject("values", mcp.Required(),
			mcp.Description(`Each measurement's name and value in its unit, e.g. {"weight": 80.5}.`),
			mcp.AdditionalProperties(map[string]any{"type": "number"})),
		whenArg,
	), s.logBody)

	s.add(m, needs(database.PermDeleteBodyLog), mcp.NewTool("delete_body_log",
		mcp.WithDescription("Delete a body log."),
		idArg("body log"), mcp.WithDestructiveHintAnnotation(true),
	), s.deleteTool("/api/bodylog/delete", "body log"))

	s.add(m, needs(database.PermCreateTimespan), mcp.NewTool("log_time",
		mcp.WithDescription("Track time with tags. Without minutes it starts a timer that runs until stop_timer."),
		mcp.WithArray("tags", mcp.Required(), mcp.Description("Tags as namespace:name, e.g. jp:reading."),
			mcp.Items(map[string]any{"type": "string"})),
		mcp.WithString("start", mcp.Description("When it started, YYYY-MM-DD HH:MM. Defaults to now.")),
		mcp.WithNumber("minutes", mcp.Description("How long it took. Leave out to start a running timer.")),
		mcp.WithString("note", mcp.Description("A note.")),
	), s.logTime)

	s.add(m, needs(database.PermListTaggedTimespans, database.PermUpdateTimespan), mcp.NewTool("stop_timer",
		mcp.WithDescription("Stop a running timer now."),
		mcp.WithNumber("id", mcp.Description("The timer's id. Leave out to stop every running timer.")),
	), s.stopTimer)

	s.add(m, needs(database.PermDeleteTimespan), mcp.NewTool("delete_timespan",
		mcp.WithDescription("Delete tracked time."),
		idArg("timespan"), mcp.WithDestructiveHintAnnotation(true),
	), s.deleteTool("/api/timespan/delete", "timespan"))

	s.add(m, needs(database.PermListExercises, database.PermCreateWorkoutRun), mcp.NewTool(
		"log_workout_run",
		mcp.WithDescription("Log a workout the user did, set by set. Each set has reps and weight, reps alone, "+
			"seconds, or a distance. Weights and distances are in the user's units unless a unit is given."),
		mcp.WithString("name", mcp.Required(), mcp.Description("The run's name, usually a saved workout's name.")),
		mcp.WithArray(
			"exercises",
			mcp.Required(),
			mcp.Description("Exercises in order, by the names summarize_workouts uses."),
			mcp.Items(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{"type": "string"},
					"sets": map[string]any{"type": "array", "items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"reps":     map[string]any{"type": "number"},
							"weight":   map[string]any{"type": "number"},
							"seconds":  map[string]any{"type": "number"},
							"distance": map[string]any{"type": "number"},
							"unit":     map[string]any{"type": "string", "description": "kg, lb, m, km, mi or yd"},
						},
					}},
				},
				"required": []string{"name", "sets"},
			}),
		),
		whenArg,
		mcp.WithNumber("minutes", mcp.Description("How long it took. Defaults to 30.")),
		mcp.WithString("note", mcp.Description("A note.")),
	), s.logWorkoutRun)

	s.add(m, needs(database.PermUpdateWorkoutRun), mcp.NewTool("set_workout_run_note",
		mcp.WithDescription("Replace the note of a workout run."),
		idArg("run"),
		mcp.WithString("note", mcp.Required(), mcp.Description("The new note; empty clears it.")),
		mcp.WithIdempotentHintAnnotation(true),
	), s.setRunNote)

	s.add(m, needs(database.PermDeleteWorkoutRun), mcp.NewTool("delete_workout_run",
		mcp.WithDescription("Delete a workout run."),
		idArg("run"), mcp.WithDestructiveHintAnnotation(true),
	), s.deleteTool("/api/workoutlog/delete", "workout run"))
}

func (s *Server) logMeal(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	var args struct {
		Event string `json:"event"`
		Foods []struct {
			Name   string  `json:"name"`
			Amount float64 `json:"amount"`
		} `json:"foods"`
		When         string  `json:"when"`
		BloodGlucose float64 `json:"blood_glucose"`
		Insulin      float64 `json:"insulin_taken"`
	}
	if err := decodeArgs(req, &args); err != nil {
		return toolError(err)
	}

	when, err := parseWhen(args.When, timeZone(ctx))
	if err != nil {
		return toolError(err)
	}

	var saved []database.TblUserFood
	if err := s.callAPI(ctx, "GET", "/api/foods", nil, &saved); err != nil {
		return result(nil, err)
	}

	rows := make([]database.TblUserFoodLog, 0, len(args.Foods))
	for _, f := range args.Foods {
		food, ok := findFood(saved, f.Name)
		if !ok {
			return mcp.NewToolResultError("No saved food is called " + strconv.Quote(f.Name) +
				". Use summarize_foods for the names, or ask the user to save it on the foods page first."), nil
		}
		rows = append(rows, foodRow(food, f.Amount))
	}

	body := database.CreateUserEventLog{
		Event:              database.TblUserEvent{Name: args.Event},
		Foods:              rows,
		BloodGlucose:       args.BloodGlucose,
		ActualInsulinTaken: args.Insulin,
		CreatedTime:        database.TimeMillis(when),
	}

	var out database.UserEventFoodLog
	if err := s.callAPI(ctx, "POST", "/api/eventlog/new", body, &out); err != nil {
		return result(nil, err)
	}

	return result(compactFoodLog(out, timeZone(ctx)), nil)
}

// findFood finds a saved food by name, ignoring case.
func findFood(foods []database.TblUserFood, name string) (database.TblUserFood, bool) {

	for _, f := range foods {
		if strings.EqualFold(f.Name, strings.TrimSpace(name)) {
			return f, true
		}
	}

	return database.TblUserFood{}, false
}

// foodRow is a meal's row for amount of a saved food, its macros scaled from the saved portion.
func foodRow(f database.TblUserFood, amount float64) database.TblUserFoodLog {

	scale := amount
	if f.Portion > 0 {
		scale = amount / f.Portion
	}

	id := f.ID

	return database.TblUserFoodLog{
		FoodID:  &id,
		Name:    f.Name,
		Unit:    f.Unit,
		Portion: amount,
		Protein: f.Protein * scale,
		Carb:    f.Carb * scale,
		Fibre:   f.Fibre * scale,
		Fat:     f.Fat * scale,
	}
}

func (s *Server) logBody(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	var args struct {
		Values map[string]float64 `json:"values"`
		When   string             `json:"when"`
	}
	if err := decodeArgs(req, &args); err != nil {
		return toolError(err)
	}

	tz := timeZone(ctx)

	when, err := parseWhen(args.When, tz)
	if err != nil {
		return toolError(err)
	}

	var metrics []database.TblUserBodyMetric
	if err := s.callAPI(ctx, "GET", "/api/bodymetrics", nil, &metrics); err != nil {
		return result(nil, err)
	}

	byID := make(map[int]database.TblUserBodyMetric, len(metrics))
	entry := database.UserBodyLog{BodyLog: database.TblUserBodyLog{UserTime: database.TimeMillis(when)}}

	for name, value := range args.Values {
		found := false
		for _, m := range metrics {
			if strings.EqualFold(m.Name, strings.TrimSpace(name)) {
				entry.Metrics = append(entry.Metrics, database.TblUserBodyLogMetric{BodyMetricID: m.ID, Value: value})
				byID[m.ID] = m
				found = true

				break
			}
		}
		if !found {
			names := make([]string, 0, len(metrics))
			for _, m := range metrics {
				names = append(names, m.Name)
			}

			return mcp.NewToolResultError("No measurement is called " + strconv.Quote(name) +
				". The user's measurements are: " + strings.Join(names, ", ")), nil
		}
	}

	var out database.UserBodyLog
	if err := s.callAPI(ctx, "POST", "/api/bodylog/new", entry, &out); err != nil {
		return result(nil, err)
	}

	return result(compactBodyLog(out, byID, tz), nil)
}

func (s *Server) logTime(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	var args struct {
		Tags    []string `json:"tags"`
		Start   string   `json:"start"`
		Minutes float64  `json:"minutes"`
		Note    string   `json:"note"`
	}
	if err := decodeArgs(req, &args); err != nil {
		return toolError(err)
	}

	tz := timeZone(ctx)

	start, err := parseWhen(args.Start, tz)
	if err != nil {
		return toolError(err)
	}

	body := database.TaggedTimespan{Timespan: database.TblUserTimespan{StartTime: database.TimeMillis(start)}}

	if args.Minutes > 0 {
		body.Timespan.StopTime = database.TimeMillis(start.Add(time.Duration(args.Minutes * float64(time.Minute))))
	}

	if note := strings.TrimSpace(args.Note); note != "" {
		body.Timespan.Note = &note
	}

	for _, tag := range args.Tags {
		namespace, name, ok := strings.Cut(tag, ":")
		if !ok || strings.TrimSpace(namespace) == "" || strings.TrimSpace(name) == "" {
			return mcp.NewToolResultError("Tags are written namespace:name, e.g. jp:reading; " +
				strconv.Quote(tag) + " is not."), nil
		}
		body.Tags = append(
			body.Tags,
			database.TblUserTag{Namespace: strings.TrimSpace(namespace), Name: strings.TrimSpace(name)},
		)
	}

	var out database.TaggedTimespan
	if err := s.callAPI(ctx, "POST", "/api/timespan/new", body, &out); err != nil {
		return result(nil, err)
	}

	return result(compactTimespan(out, tz), nil)
}

func (s *Server) stopTimer(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	tz := timeZone(ctx)
	id := req.GetInt("id", 0)
	now := time.Now()

	// Running timers started recently: a week back covers any a person would still have running.
	// A timer named by id is looked for over the longest range a tool allows.
	back := -7
	if id > 0 {
		back = -maxRangeDays
	}
	spans, err := pageBack(ctx, s, "/api/timespans/tagged", now.AddDate(0, 0, back), now,
		func(l database.TaggedTimespan) time.Time { return l.Timespan.StartTime.Time() })
	if err != nil {
		return result(nil, err)
	}

	stopped := []timespanView{}

	for _, l := range spans {
		if !compactTimespan(l, tz).Running || (id > 0 && l.Timespan.ID != id) {
			continue
		}

		ts := l.Timespan
		ts.StopTime = database.TimeMillis(now)
		if err := s.callAPI(ctx, "POST", "/api/timespan/update", ts, nil); err != nil {
			return result(nil, err)
		}

		l.Timespan = ts
		stopped = append(stopped, compactTimespan(l, tz))
	}

	if len(stopped) == 0 {
		return mcp.NewToolResultError("No timer is running."), nil
	}

	return result(stopped, nil)
}

type setArgs struct {
	Reps     float64 `json:"reps"`
	Weight   float64 `json:"weight"`
	Seconds  float64 `json:"seconds"`
	Distance float64 `json:"distance"`
	Unit     string  `json:"unit"`
}

// seconds is a whole number of seconds as a duration.
func seconds(v float64) time.Duration {
	return time.Duration(v) * time.Second
}

// setKind tells what kind of step a set is from what it has: a weight, a distance, only seconds,
// or reps.
func setKind(set setArgs) database.StepKind {

	switch {
	case set.Weight > 0:
		return database.StepKindWeighted
	case set.Distance > 0:
		return database.StepKindDistance
	case set.Seconds > 0 && set.Reps == 0:
		return database.StepKindTimed
	default:
		return database.StepKindReps
	}
}

func (s *Server) logWorkoutRun(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	var args struct {
		Name      string `json:"name"`
		Exercises []struct {
			Name string    `json:"name"`
			Sets []setArgs `json:"sets"`
		} `json:"exercises"`
		When    string  `json:"when"`
		Minutes float64 `json:"minutes"`
		Note    string  `json:"note"`
	}
	if err := decodeArgs(req, &args); err != nil {
		return toolError(err)
	}

	tz := timeZone(ctx)

	start, err := parseWhen(args.When, tz)
	if err != nil {
		return toolError(err)
	}

	var user database.TblUser
	if err := s.callAPI(ctx, "GET", "/api/user", nil, &user); err != nil {
		return result(nil, err)
	}

	_, exercises, err := s.exerciseNames(ctx)
	if err != nil {
		return result(nil, err)
	}

	sets, untimed := 0, 0
	var timed time.Duration
	for _, e := range args.Exercises {
		for _, set := range e.Sets {
			sets++
			if setKind(set) == database.StepKindTimed {
				timed += seconds(set.Seconds)
			} else {
				untimed++
			}
		}
	}
	if sets == 0 {
		return mcp.NewToolResultError("Give at least one set."), nil
	}

	minutes := args.Minutes
	if minutes <= 0 {
		minutes = defaultRunMinutes
	}
	// The run lasts at least as long as its sets: timed ones their seconds, others a second each.
	stop := start.Add(max(time.Duration(minutes*float64(time.Minute)), timed+time.Duration(untimed)*time.Second))

	// A set's time is the length of its segment. Timed sets get their seconds; the others share
	// what is left of the run evenly, at least a second each so none reads as skipped.
	share := time.Second
	if untimed > 0 {
		share = max(time.Second, (stop.Sub(start)-timed)/time.Duration(untimed))
	}

	run := database.NewWorkoutLog{WorkoutLog: database.TblUserWorkoutLog{
		Name:      args.Name,
		StartTime: database.TimeMillis(start),
		StopTime:  database.TimeMillis(stop),
		Completed: true,
		Note:      strings.TrimSpace(args.Note),
	}}

	cursor := start

	for i, e := range args.Exercises {

		ex, ok := findExercise(exercises, e.Name)
		if !ok {
			names := make([]string, 0, len(exercises))
			for _, x := range exercises {
				names = append(names, x.Name)
			}

			return mcp.NewToolResultError("No exercise is called " + strconv.Quote(e.Name) +
				". The user's exercises are: " + strings.Join(names, ", ")), nil
		}

		for round, set := range e.Sets {

			kind := setKind(set)
			unit := set.Unit
			switch {
			case unit != "":
			case kind == database.StepKindWeighted:
				unit = string(user.WeightUnit)
			case kind == database.StepKindDistance:
				unit = string(user.DistanceUnit)
			}

			id := ex.ID
			step := database.TblUserWorkoutStepLog{
				ExerciseID: &id, Name: ex.Name, Kind: kind,
				SetNumber: i + 1, Round: round + 1, Step: 1,
				TargetSeconds: int(set.Seconds), TargetReps: int(set.Reps),
				TargetWeight: set.Weight, TargetDistance: set.Distance,
				ActualReps: int(set.Reps), ActualWeight: set.Weight, ActualDistance: set.Distance,
				Unit: unit,
			}

			length := share
			if kind == database.StepKindTimed {
				length = seconds(set.Seconds)
			}
			next := cursor.Add(length)
			run.Steps = append(run.Steps, database.NewWorkoutLogStep{
				Step: step,
				Segments: []database.TimeSegment{
					{StartTime: database.TimeMillis(cursor), StopTime: database.TimeMillis(next)},
				},
			})
			cursor = next
		}
	}

	var out database.WorkoutLogWithSteps
	if err := s.callAPI(ctx, "POST", "/api/workoutlog/new", run, &out); err != nil {
		return result(nil, err)
	}

	return result(compactRun(out, tz, nil), nil)
}

func (s *Server) setRunNote(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {

	id := req.GetInt("id", 0)
	if id <= 0 {
		return mcp.NewToolResultError("Give the id of the run."), nil
	}

	// A run with no sets changes only its note.
	body := database.WorkoutLogWithSteps{
		WorkoutLog: database.TblUserWorkoutLog{ID: id, Note: strings.TrimSpace(req.GetString("note", ""))},
	}

	var out database.WorkoutLogWithSteps
	if err := s.callAPI(ctx, "POST", "/api/workoutlog/update", body, &out); err != nil {
		return result(nil, err)
	}

	return result(compactRun(out, timeZone(ctx), nil), nil)
}
