package database

import (
	"context"
	"encoding/json"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

// DefaultSampleSeed is the seed used when none is given.
const DefaultSampleSeed uint64 = 42

// DefaultSampleDays is how many days of logs are made when no count is given.
const DefaultSampleDays = 7

// MaxSampleDays caps the days of logs, about 20 years.
const MaxSampleDays = 7305

// sampleTagSeparator joins tags and schedule windows in the opaque strings the UI
// decodes (goal target metrics and reminder schedules), see goal_progress.ts.
const sampleTagSeparator = "\x1f"

// sampleMeal is a meal that can be logged: the event name, the hour it is eaten at,
// and the foods to pick from as (food name, portion) pairs.
type sampleMeal struct {
	Event string
	Hour  int
	Foods []sampleFoodPortion
}

type sampleFoodPortion struct {
	Name    string
	Portion float64
}

// sampleActivity is one kind of timespan the sample day is built from.
type sampleActivity struct {
	Tags       []TblUserTag
	MinMinutes int
	MaxMinutes int
	Note       string
}

func sampleTag(namespace, name string) TblUserTag {
	return TblUserTag{Namespace: namespace, Name: name}
}

// sampleDebugNamespaceLong is a namespace too long to fit on one line.
const sampleDebugNamespaceLong = "debug namespace that is far too long to fit on one line of a phone screen"

// sampleDebugTags are tags made to break text wrapping in the UI: very long words with
// no place to break, long Japanese text, mixed scripts, emoji, and a long namespace.
// Non-ASCII text is written as escapes to keep the source ASCII.
var sampleDebugTags = []TblUserTag{
	sampleTag(
		"debug",
		"aaaaaaaaaaaaabbbbbbbbbbbbbbbbbbbccccccccccccccccccddddddddddddddddddddeeeeeeeeeeeeeeeeeeeeefffffffffffffffffffff",
	),
	// A light novel title with no spaces, twice.
	sampleTag("debug", strings.Repeat(
		"\u9031\u306b\u4e00\u5ea6\u30af\u30e9\u30b9\u30e1\u30a4\u30c8\u3092\u8cb7\u3046\u8a71"+
			"\uff5e\u3075\u305f\u308a\u306e\u6642\u9593\u3001\u8a00\u3044\u8a33\u306e\u4e94\u5343\u5186"+
			"\uff5e\u7b2c\u4e94\u5dfb", 2)),
	// Japanese, English and symbols mixed with no spaces.
	sampleTag("debug",
		"\u65e5\u672c\u8a9e\u3068English\u304cmixed\u3055\u308c\u305f"+
			"tag_with_underscores-and-dashes-\u9577\u3044\u9577\u3044\u540d\u524d"),
	sampleTag("debug", "a tag name with lots of words in it that should wrap across several lines on a phone"),
	sampleTag("debug", "emoji \U0001f359\U0001f363\U0001f35c and accents caf\u00e9 na\u00efve"),
	sampleTag(sampleDebugNamespaceLong, "x"),
}

// sampleDebugActivities returns a timespan kind for each debug tag, plus one with
// every debug tag at once.
func sampleDebugActivities() []sampleActivity {
	out := make([]sampleActivity, 0, len(sampleDebugTags)+1)
	for _, t := range sampleDebugTags {
		out = append(out, sampleActivity{Tags: []TblUserTag{t}, MinMinutes: 10, MaxMinutes: 40})
	}

	return append(out, sampleActivity{Tags: sampleDebugTags, MinMinutes: 10, MaxMinutes: 30})
}

// sampleDebugTagStrings returns sampleDebugTags as "namespace:name" strings.
func sampleDebugTagStrings() []string {
	out := make([]string, 0, len(sampleDebugTags))
	for _, t := range sampleDebugTags {
		out = append(out, t.Namespace+":"+t.Name)
	}

	return out
}

// createSampleLogs fills the given number of days of logs for the user, ending today:
// meals, timespans, body logs, workouts, plus the goals, activities, reminders,
// dashboards and tag colors that use them.
// foods holds the user's saved foods by name, already scaled to one unit.
// The random numbers come from seed, so the same seed and days make the same data.
func createSampleLogs(
	ctx context.Context,
	db DB,
	user *TblUser,
	foods map[string]TblUserFood,
	seed uint64,
	days int,
) error {

	// Sample data only needs to look varied and repeat between runs, not be secure.
	rng := rand.New(rand.NewPCG(seed, 7)) //nolint:gosec // see above
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if err := createSampleMeals(ctx, db, user, foods, rng, days, today, now); err != nil {
		return errors.Wrap(err, "failed to add sample meals")
	}

	if err := createSampleTimespans(ctx, db, user.ID, rng, days, today, now); err != nil {
		return errors.Wrap(err, "failed to add sample timespans")
	}

	if err := createSampleBodyLogs(ctx, db, user.ID, rng, days, today, now); err != nil {
		return errors.Wrap(err, "failed to add sample body logs")
	}

	exerciseIDs, workouts, err := createSampleWorkouts(ctx, db, user.ID, rng, days, today, now)
	if err != nil {
		return errors.Wrap(err, "failed to add sample workouts")
	}

	if err := createSamplePlans(ctx, db, user.ID, exerciseIDs, workouts, rng, days, today, now); err != nil {
		return errors.Wrap(err, "failed to add sample plans")
	}

	if err := createSampleActivities(ctx, db, user.ID, now); err != nil {
		return errors.Wrap(err, "failed to add sample activities and reminders")
	}

	if err := createSampleGoals(ctx, db, user.ID); err != nil {
		return errors.Wrap(err, "failed to add sample goals")
	}

	if err := createSampleDashboards(ctx, db, user.ID, exerciseIDs); err != nil {
		return errors.Wrap(err, "failed to add sample dashboards")
	}

	// Theme colors from ui/src/ponkotsu.css, so they follow the color theme.
	// The long debug namespace is left without one.
	colors := []TblUserTagColor{
		{UserID: user.ID, Namespace: "jp", Color: "--color-c-red"},
		{UserID: user.ID, Namespace: "work", Color: "--color-c-blue"},
		{UserID: user.ID, Namespace: "exercise", Color: "--color-c-green"},
		{UserID: user.ID, Namespace: "life", Color: "--color-c-pink"},
		{UserID: user.ID, Namespace: "debug", Color: "--color-c-yellow"},
	}

	if err := db.SetUserTagColors(ctx, colors); err != nil {
		return errors.Wrap(err, "failed to add sample tag colors")
	}

	return nil
}

// sampleBetween returns a random float in [lo, hi).
func sampleBetween(rng *rand.Rand, lo, hi float64) float64 {
	return lo + rng.Float64()*(hi-lo)
}

// sampleRound1 rounds v to one decimal place.
func sampleRound1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

func createSampleMeals(
	ctx context.Context,
	db DB,
	user *TblUser,
	foods map[string]TblUserFood,
	rng *rand.Rand,
	days int,
	today time.Time,
	now time.Time,
) error {

	meals := []sampleMeal{
		{Event: "breakfast", Hour: 8, Foods: []sampleFoodPortion{
			{Name: "oatmeal - quaker - large flake", Portion: 45},
			{Name: "blueberries - frozen", Portion: 80},
			{Name: "egg - medium", Portion: 2},
			{Name: "english muffin - wonder", Portion: 57},
			{Name: "milk", Portion: 250},
			{Name: "banana - raw", Portion: 120},
		}},
		{Event: "lunch", Hour: 12, Foods: []sampleFoodPortion{
			{Name: "rice - jasmin", Portion: 75},
			{Name: "chicken", Portion: 150},
			{Name: "carrot - raw", Portion: 80},
			{Name: "tomato soup", Portion: 250},
			{Name: "rye bread", Portion: 60},
			{Name: "apple - raw - with skin", Portion: 180},
		}},
		{Event: "snack", Hour: 15, Foods: []sampleFoodPortion{
			{Name: "almonds", Portion: 30},
			{Name: "lara bar", Portion: 1},
			{Name: "grapes", Portion: 100},
			{Name: "nw - naked whey", Portion: 37},
		}},
		{Event: "dinner", Hour: 18, Foods: []sampleFoodPortion{
			{Name: "spaghettini - great value", Portion: 100},
			{Name: "hamburger - lean ground", Portion: 120},
			{Name: "salmon", Portion: 150},
			{Name: "sweet potato - baked with skin", Portion: 200},
			{Name: "corn", Portion: 100},
			{Name: "pizza", Portion: 198},
		}},
	}

	const insulinToCarbRatio = 10.0

	for day := days - 1; day >= 0; day-- {

		date := today.AddDate(0, 0, -day)

		for _, meal := range meals {

			// The snack is skipped on some days.
			if meal.Event == "snack" && rng.IntN(3) == 0 {
				continue
			}

			at := date.Add(time.Duration(meal.Hour)*time.Hour + time.Duration(rng.IntN(60))*time.Minute)

			if at.After(now) {
				continue
			}

			event := TblUserEvent{UserID: user.ID, Name: meal.Event}

			if err := db.LoadUserEventByName(ctx, user.ID, meal.Event, &event); err != nil {
				id, err := db.AddUserEvent(ctx, &event)
				if err != nil {
					return err
				}
				event.ID = id
			}

			foodlogs, carbs, err := sampleMealFoods(user.ID, meal, foods, rng)
			if err != nil {
				return err
			}

			bloodGlucose := sampleRound1(sampleBetween(rng, 4.5, 10.5))
			recommended := carbs / insulinToCarbRatio

			if user.InsulinSensitivityFactor > 0 {
				recommended += (bloodGlucose - user.TargetBloodSugar) / user.InsulinSensitivityFactor
			}

			if recommended < 0 {
				recommended = 0
			}

			eventlog := TblUserEventLog{
				UserID:                   user.ID,
				EventID:                  event.ID,
				UserTime:                 TimeMillis(at),
				Event:                    event.Name,
				BloodGlucose:             bloodGlucose,
				BloodGlucoseTarget:       user.TargetBloodSugar,
				InsulinSensitivityFactor: user.InsulinSensitivityFactor,
				InsulinToCarbRatio:       insulinToCarbRatio,
				RecommendedInsulinAmount: sampleRound1(recommended),
				ActualInsulinTaken:       float64(int(recommended + 0.5)),
			}

			if _, err := db.AddUserEventLogWith(ctx, &eventlog, foodlogs); err != nil {
				return err
			}
		}
	}

	return nil
}

// sampleMealFoods picks two or three different foods from the meal's list with a
// varied portion, and returns their food logs and total net carbs.
func sampleMealFoods(
	userID int,
	meal sampleMeal,
	foods map[string]TblUserFood,
	rng *rand.Rand,
) ([]TblUserFoodLog, float64, error) {

	count := 2 + rng.IntN(2)
	picks := rng.Perm(len(meal.Foods))
	var foodlogs []TblUserFoodLog
	carbs := 0.0

	for i := 0; i < count && i < len(picks); i++ {

		item := meal.Foods[picks[i]]
		food, ok := foods[item.Name]

		if !ok {
			return nil, 0, errors.Errorf("sample meal uses unknown food %q", item.Name)
		}

		// Foods are saved per one unit, so the portion scales the macros directly.
		portion := sampleRound1(item.Portion * sampleBetween(rng, 0.8, 1.25))

		foodlogs = append(foodlogs, TblUserFoodLog{
			UserID:  userID,
			Name:    food.Name,
			Unit:    food.Unit,
			Portion: portion,
			Protein: food.Protein * portion,
			Carb:    food.Carb * portion,
			Fibre:   food.Fibre * portion,
			Fat:     food.Fat * portion,
		})
		carbs += (food.Carb - food.Fibre) * portion
	}

	return foodlogs, carbs, nil
}

func createSampleTimespans(
	ctx context.Context,
	db DB,
	userID int,
	rng *rand.Rand,
	days int,
	today time.Time,
	now time.Time,
) error {

	// The usual kinds, then the debug tags.
	activities := append([]sampleActivity{
		{Tags: []TblUserTag{sampleTag("jp", "anime")}, MinMinutes: 20, MaxMinutes: 110},
		{Tags: []TblUserTag{sampleTag("jp", "reading")}, MinMinutes: 20, MaxMinutes: 150, Note: "light novel"},
		{Tags: []TblUserTag{sampleTag("jp", "video")}, MinMinutes: 10, MaxMinutes: 90},
		{Tags: []TblUserTag{sampleTag("jp", "anki")}, MinMinutes: 10, MaxMinutes: 40},
		{Tags: []TblUserTag{sampleTag("jp", "game")}, MinMinutes: 30, MaxMinutes: 120},
		{Tags: []TblUserTag{sampleTag("jp", "conversation")}, MinMinutes: 30, MaxMinutes: 75, Note: "italki lesson"},
		{Tags: []TblUserTag{sampleTag("jp", "shadowing")}, MinMinutes: 10, MaxMinutes: 25},
		{Tags: []TblUserTag{sampleTag("jp", "music")}, MinMinutes: 15, MaxMinutes: 60},
		{
			Tags:       []TblUserTag{sampleTag("jp", "passive listening"), sampleTag("life", "cleaning")},
			MinMinutes: 15,
			MaxMinutes: 60,
		},
		{
			Tags:       []TblUserTag{sampleTag("jp", "passive listening"), sampleTag("life", "commute")},
			MinMinutes: 20,
			MaxMinutes: 50,
		},
		{Tags: []TblUserTag{sampleTag("work", "coding")}, MinMinutes: 45, MaxMinutes: 180},
		{Tags: []TblUserTag{sampleTag("work", "meetings")}, MinMinutes: 15, MaxMinutes: 60},
		{Tags: []TblUserTag{sampleTag("work", "email")}, MinMinutes: 10, MaxMinutes: 30},
		{Tags: []TblUserTag{sampleTag("life", "cooking")}, MinMinutes: 20, MaxMinutes: 60},
		{Tags: []TblUserTag{sampleTag("exercise", "walk")}, MinMinutes: 20, MaxMinutes: 60},
	}, sampleDebugActivities()...)

	for day := days - 1; day >= 0; day-- {

		date := today.AddDate(0, 0, -day)

		// The night before: sleep from about 23:00 to about 7:00.
		sleepStart := date.Add(-time.Hour + time.Duration(rng.IntN(60))*time.Minute)
		sleepStop := date.Add(6*time.Hour + time.Duration(30+rng.IntN(90))*time.Minute)

		if sleepStop.After(now) {
			continue
		}

		ts := TblUserTimespan{UserID: userID, StartTime: TimeMillis(sleepStart), StopTime: TimeMillis(sleepStop)}

		if _, err := db.AddUserTimespan(ctx, &ts, []TblUserTag{sampleTag("life", "sleep")}); err != nil {
			return err
		}

		// Then back to back activities with short gaps until about 23:00.
		cursor := sleepStop.Add(time.Duration(15+rng.IntN(30)) * time.Minute)
		dayEnd := date.Add(23 * time.Hour)

		for cursor.Before(dayEnd) {

			a := activities[rng.IntN(len(activities))]
			minutes := a.MinMinutes + rng.IntN(a.MaxMinutes-a.MinMinutes+1)
			stop := cursor.Add(time.Duration(minutes) * time.Minute)

			if stop.After(now) {
				break
			}

			ts := TblUserTimespan{UserID: userID, StartTime: TimeMillis(cursor), StopTime: TimeMillis(stop)}

			if a.Note != "" && rng.IntN(2) == 0 {
				note := a.Note
				ts.Note = &note
			}

			if _, err := db.AddUserTimespan(ctx, &ts, a.Tags); err != nil {
				return err
			}

			cursor = stop.Add(time.Duration(5+rng.IntN(40)) * time.Minute)
		}
	}

	return nil
}

func createSampleBodyLogs(
	ctx context.Context,
	db DB,
	userID int,
	rng *rand.Rand,
	days int,
	today time.Time,
	now time.Time,
) error {

	// Each metric swings around Today in a wave of Period days, so it stays in a
	// sensible range however many days are made, plus some day to day noise.
	type metricTrend struct {
		Name   string
		Unit   string
		Today  float64
		Swing  float64
		Period float64
		Noise  float64
	}

	trends := []metricTrend{
		{Name: "weight", Unit: "kg", Today: 75.8, Swing: 4, Period: 365, Noise: 0.4},
		{Name: "body fat", Unit: "%", Today: 21.2, Swing: 2, Period: 365, Noise: 0.3},
		{Name: "waist", Unit: "cm", Today: 83.6, Swing: 3, Period: 365, Noise: 0.5},
		{Name: "resting heart rate", Unit: "bpm", Today: 62, Swing: 3, Period: 180, Noise: 3},
	}

	metricIDs := make([]int, len(trends))

	for i, t := range trends {
		id, err := db.AddUserBodyMetric(ctx, &TblUserBodyMetric{UserID: userID, Name: t.Name, Unit: t.Unit})
		if err != nil {
			return err
		}
		metricIDs[i] = id
	}

	for day := days - 1; day >= 0; day-- {

		at := today.AddDate(0, 0, -day).Add(7*time.Hour + time.Duration(rng.IntN(45))*time.Minute)

		if at.After(now) {
			continue
		}

		bodylog := UserBodyLog{BodyLog: TblUserBodyLog{UserID: userID, UserTime: TimeMillis(at)}}
		for i, t := range trends {
			wave := math.Sin(2 * math.Pi * float64(day) / t.Period)
			value := t.Today + t.Swing*wave + sampleBetween(rng, -t.Noise, t.Noise)
			bodylog.Metrics = append(
				bodylog.Metrics,
				TblUserBodyLogMetric{BodyMetricID: metricIDs[i], Value: sampleRound1(value)},
			)
		}

		if _, err := db.AddUserBodyLogs(ctx, &bodylog); err != nil {
			return err
		}
	}

	return nil
}

// sampleWorkoutStep matches WorkoutStep in ui/src/pages/workoutpage/structure.ts.
type sampleWorkoutStep struct {
	ExerciseID int      `json:"exercise_id"`
	Kind       StepKind `json:"kind"`
	Seconds    int      `json:"seconds"`
	Reps       int      `json:"reps"`
	Weight     float64  `json:"weight"`
	Distance   float64  `json:"distance"`
	Unit       string   `json:"unit"`

	// Not part of the structure, only used to build the logs.
	name string
}

// sampleWorkoutSet matches WorkoutSet in ui/src/pages/workoutpage/structure.ts.
type sampleWorkoutSet struct {
	Name                 string              `json:"name"`
	Rounds               int                 `json:"rounds"`
	BetweenRoundsSeconds int                 `json:"betweenRoundsSeconds"`
	Steps                []sampleWorkoutStep `json:"steps"`
}

// sampleWorkoutStructure matches WorkoutStructure in ui/src/pages/workoutpage/structure.ts.
type sampleWorkoutStructure struct {
	V    int                `json:"v"`
	Sets []sampleWorkoutSet `json:"sets"`
	Cues map[string]any     `json:"cues"`
}

// sampleWorkout is a saved sample workout: its ID and structure.
type sampleWorkout struct {
	ID        int
	Structure sampleWorkoutStructure
}

// createSampleWorkouts adds the sample exercises and workouts, and runs of them, and returns
// the exercise IDs and the workouts by name.
func createSampleWorkouts(
	ctx context.Context,
	db DB,
	userID int,
	rng *rand.Rand,
	days int,
	today time.Time,
	now time.Time,
) (map[string]int, map[string]sampleWorkout, error) {

	type sampleExercise struct {
		Name string
		Note string
	}

	exercises := []sampleExercise{
		{Name: "push-up", Note: "keep the elbows tucked"},
		{Name: "squat", Note: ""},
		{Name: "plank", Note: ""},
		{Name: "jumping jack", Note: ""},
		{Name: "deadlift", Note: "barbell"},
		// Only ever done for more than 12 reps, so its page shows a rough one rep max estimate.
		{Name: "goblet squat", Note: "light, high reps"},
		{Name: "run", Note: ""},
		{Name: "bench press", Note: "barbell"},
	}

	ids := map[string]int{}
	saved := map[string]sampleWorkout{}

	for _, e := range exercises {
		ex := TblUserExercise{UserID: userID, Name: e.Name, Note: e.Note}
		id, err := db.AddUserExercise(ctx, &ex)
		if err != nil {
			return nil, nil, err
		}
		ids[e.Name] = id
	}

	step := func(name string, kind StepKind, seconds, reps int, weight, distance float64, unit string) sampleWorkoutStep {
		return sampleWorkoutStep{
			ExerciseID: ids[name], Kind: kind, Seconds: seconds, Reps: reps,
			Weight: weight, Distance: distance, Unit: unit, name: name,
		}
	}

	cues := map[string]any{
		"beeps": true, "sayStep": true, "sayNext": true, "nextSeconds": 5, "sayCountdown": true,
		"saySetStart": false, "saySetEnd": false, "sayDone": false, "betweenSetsSeconds": 60,
	}

	workouts := []struct {
		Name      string
		Note      string
		Structure sampleWorkoutStructure
		// Days of a repeating 7 day cycle it is done on, counted in days ago:
		// 0 is today, 1 yesterday, and so on, then again from 7.
		DoneOn []int
	}{
		{
			Name: "morning bodyweight",
			Note: "quick one before work",
			Structure: sampleWorkoutStructure{V: 1, Cues: cues, Sets: []sampleWorkoutSet{
				{
					Name: "warm up", Rounds: 1,
					Steps: []sampleWorkoutStep{step("jumping jack", StepKindTimed, 60, 0, 0, 0, "")},
				},
				{
					Name:                 "circuit",
					Rounds:               3,
					BetweenRoundsSeconds: 45,
					Steps: []sampleWorkoutStep{
						step("push-up", StepKindReps, 0, 15, 0, 0, ""),
						step("squat", StepKindReps, 0, 20, 0, 0, ""),
						step("plank", StepKindTimed, 45, 0, 0, 0, ""),
					},
				},
			}},
			DoneOn: []int{6, 4, 2, 0},
		},
		{
			Name: "deadlift day",
			Note: "",
			Structure: sampleWorkoutStructure{V: 1, Cues: cues, Sets: []sampleWorkoutSet{
				{
					Name:                 "deadlift",
					Rounds:               5,
					BetweenRoundsSeconds: 120,
					Steps:                []sampleWorkoutStep{step("deadlift", StepKindWeighted, 0, 5, 100, 0, "kg")},
				},
				{
					Name:                 "goblet squat",
					Rounds:               3,
					BetweenRoundsSeconds: 60,
					Steps: []sampleWorkoutStep{
						step("goblet squat", StepKindWeighted, 0, 15, 16, 0, "kg"),
					},
				},
			}},
			DoneOn: []int{5, 1},
		},
		{
			Name: "easy run",
			Note: "",
			Structure: sampleWorkoutStructure{V: 1, Cues: cues, Sets: []sampleWorkoutSet{
				{
					Name: "run", Rounds: 1,
					Steps: []sampleWorkoutStep{step("run", StepKindDistance, 0, 0, 0, 5, "km")},
				},
			}},
			DoneOn: []int{3},
		},
	}

	for _, w := range workouts {

		structure, err := json.Marshal(w.Structure)
		if err != nil {
			return nil, nil, err
		}

		workout := TblUserWorkout{UserID: userID, Name: w.Name, Note: w.Note, Structure: string(structure)}
		workoutID, err := db.AddUserWorkout(ctx, &workout)
		if err != nil {
			return nil, nil, err
		}
		saved[w.Name] = sampleWorkout{ID: workoutID, Structure: w.Structure}

		for day := days - 1; day >= 0; day-- {

			if !slices.Contains(w.DoneOn, day%7) {
				continue
			}

			start := today.AddDate(0, 0, -day).Add(17*time.Hour + time.Duration(rng.IntN(60))*time.Minute)
			steps, stop := sampleWorkoutRun(userID, w.Structure, start, rng)

			if stop.After(now) {
				continue
			}

			wid := workoutID
			workoutlog := NewWorkoutLog{
				WorkoutLog: TblUserWorkoutLog{
					UserID:    userID,
					WorkoutID: &wid,
					Name:      w.Name,
					StartTime: TimeMillis(start),
					StopTime:  TimeMillis(stop),
					Completed: true,
				},
				Steps: steps,
			}

			if _, err := db.AddUserWorkoutLog(ctx, &workoutlog); err != nil {
				return nil, nil, err
			}
		}
	}

	return ids, saved, nil
}

// actualWeight is the step's target weight give or take up to 5, for weighted steps, else 0.
func actualWeight(s sampleWorkoutStep, rng *rand.Rand) float64 {
	if s.Kind != StepKindWeighted {
		return s.Weight
	}

	return s.Weight - 5 + 2.5*float64(rng.IntN(5))
}

// sampleWorkoutRun plays the workout from start, every step back to back, and
// returns the logged steps and the time it ended.
func sampleWorkoutRun(
	userID int,
	structure sampleWorkoutStructure,
	start time.Time,
	rng *rand.Rand,
) ([]NewWorkoutLogStep, time.Time) {

	cursor := start
	var steps []NewWorkoutLogStep

	for setIdx, set := range structure.Sets {
		for round := 1; round <= set.Rounds; round++ {
			for stepIdx, s := range set.Steps {

				seconds := s.Seconds
				switch s.Kind {
				case StepKindTimed:
				case StepKindReps, StepKindWeighted:
					seconds = s.Reps * (2 + rng.IntN(3))
				case StepKindDistance:
					seconds = int(s.Distance * float64(300+rng.IntN(90)))
				}

				exerciseID := s.ExerciseID
				stop := cursor.Add(time.Duration(seconds) * time.Second)

				steps = append(steps, NewWorkoutLogStep{
					Step: TblUserWorkoutStepLog{
						UserID:         userID,
						ExerciseID:     &exerciseID,
						Name:           s.name,
						Kind:           s.Kind,
						SetNumber:      setIdx + 1,
						Round:          round,
						Step:           stepIdx + 1,
						TargetSeconds:  s.Seconds,
						TargetReps:     s.Reps,
						TargetWeight:   s.Weight,
						TargetDistance: s.Distance,
						ActualReps:     s.Reps - rng.IntN(2),
						// Varies by a few kg from set to set, so weight charts have something to show.
						ActualWeight:   actualWeight(s, rng),
						ActualDistance: s.Distance,
						Unit:           s.Unit,
						ActualSeconds:  seconds,
					},
					Segments: []TimeSegment{{StartTime: TimeMillis(cursor), StopTime: TimeMillis(stop)}},
				})

				cursor = stop.Add(time.Duration(set.BetweenRoundsSeconds+10) * time.Second)
			}
		}
	}

	return steps, cursor
}

func createSampleActivities(ctx context.Context, db DB, userID int, now time.Time) error {

	type activityDef struct {
		Name     string
		Tag      TblUserTag
		Duration int
		Note     string
	}

	defs := []activityDef{
		{Name: "anki reviews", Tag: sampleTag("jp", "anki"), Duration: 20, Note: "clear the due cards"},
		{Name: "read a chapter", Tag: sampleTag("jp", "reading"), Duration: 30},
		{Name: "shadowing", Tag: sampleTag("jp", "shadowing"), Duration: 15},
		{Name: "stretch", Tag: sampleTag("exercise", "stretching"), Duration: 10, Note: "hips and back"},
		{Name: "walk", Tag: sampleTag("exercise", "walk"), Duration: 30},
		{Name: "tidy up", Tag: sampleTag("life", "cleaning"), Duration: 15},
		{
			Name:     "an activity with a very long name that has to wrap " + sampleDebugTags[0].Name,
			Tag:      sampleDebugTags[1],
			Duration: 5,
			Note:     "a long note: " + sampleDebugTags[2].Name + " " + sampleDebugTags[3].Name,
		},
	}

	ids := map[string]int{}

	for _, d := range defs {

		tagID, err := db.GetOrCreateUserTag(ctx, userID, d.Tag.Namespace, d.Tag.Name)
		if err != nil {
			return err
		}

		activity := TblUserActivity{UserID: userID, Name: d.Name, TagID: tagID, Duration: d.Duration, Note: d.Note}
		id, err := db.AddUserActivity(ctx, &activity)
		if err != nil {
			return err
		}
		ids[d.Name] = id
	}

	// schedule builds a reminder schedule of the same window on each of the given days.
	schedule := func(days []int, window string) string {
		parts := make([]string, 0, len(days))
		for _, d := range days {
			parts = append(parts, strconv.Itoa(d)+":"+window)
		}

		return strings.Join(parts, sampleTagSeparator)
	}

	weekdays := []int{1, 2, 3, 4, 5}
	everyDay := []int{0, 1, 2, 3, 4, 5, 6}

	reminders := []struct {
		Reminder   TblUserReminder
		Activities []string
	}{
		{
			Reminder: TblUserReminder{
				Name: "study break", Enabled: true, IntervalMinutes: 60, Cron: schedule(weekdays, "0900-1700"),
				ActivityMode: "random", AlarmMode: "reminder", Sound: "chime",
			},
			Activities: []string{"anki reviews", "shadowing", "read a chapter"},
		},
		{
			Reminder: TblUserReminder{
				Name: "get moving", Enabled: true, IntervalMinutes: 90, Cron: schedule(everyDay, "0800-2200"),
				ActivityMode: "all", AlarmMode: "reminder", Sound: "chime",
			},
			Activities: []string{"stretch", "walk"},
		},
		{
			Reminder: TblUserReminder{
				Name: "weekend chores", Enabled: false, IntervalMinutes: 120, Cron: schedule([]int{0, 6}, "1000-1800"),
				ActivityMode: "random", AlarmMode: "alarm", Sound: "chime",
			},
			Activities: []string{
				"tidy up",
				"an activity with a very long name that has to wrap " + sampleDebugTags[0].Name,
			},
		},
	}

	for _, r := range reminders {

		reminder := r.Reminder
		reminder.UserID = userID
		reminder.LastActivityAt = TimeMillis(now)
		reminder.ActiveTimers = "{}"

		activityIDs := make([]int, 0, len(r.Activities))
		for _, name := range r.Activities {
			activityIDs = append(activityIDs, ids[name])
		}

		if _, err := db.AddUserReminder(ctx, &reminder, activityIDs); err != nil {
			return err
		}
	}

	return nil
}

func createSampleGoals(ctx context.Context, db DB, userID int) error {

	jpTags := strings.Join([]string{
		"jp:anime", "jp:reading", "jp:video", "jp:anki", "jp:game", "jp:conversation", "jp:shadowing",
	}, sampleTagSeparator)

	exerciseTags := strings.Join([]string{"exercise:walk", "exercise:stretching"}, sampleTagSeparator)

	goals := []TblUserGoal{
		{
			Name: "calories under 2200", TargetValue: 2200, TargetCol: string(TargetColumnCalories),
			AggregationType: string(AggregationSum), ValueComparison: string(ComparisonLessEq), TimeExpr: "DAILY",
		},
		{
			Name: "protein at least 120g", TargetValue: 120, TargetCol: string(TargetColumnProtein),
			AggregationType: string(AggregationSum), ValueComparison: string(ComparisonMoreEq), TimeExpr: "DAILY",
		},
		{
			Name: "net carbs under 200g", TargetValue: 200, TargetCol: string(TargetColumnNetCarbs),
			AggregationType: string(AggregationSum), ValueComparison: string(ComparisonLessThan), TimeExpr: "DAILY",
		},
		{
			Name: "fibre at least 30g", TargetValue: 30, TargetCol: string(TargetColumnFibre),
			AggregationType: string(AggregationSum), ValueComparison: string(ComparisonMoreEq), TimeExpr: "DAILY",
		},
		{
			Name: "average blood sugar under 7", TargetValue: 7, TargetCol: string(TargetColumnEventBloodSugar),
			AggregationType: string(AggregationAvg), ValueComparison: string(ComparisonLessThan), TimeExpr: "WEEKLY",
		},
		{
			Name:            "weight under 75kg",
			TargetValue:     75,
			TargetCol:       string(TargetColumnBodyMetric),
			TargetMetric:    "weight",
			AggregationType: string(AggregationMin),
			ValueComparison: string(ComparisonLessEq),
			TimeExpr:        "MONTHLY",
		},
		{
			Name:            "japanese 20 hours a week",
			TargetValue:     20,
			TargetCol:       string(TargetColumnTime),
			TargetMetric:    jpTags,
			AggregationType: string(AggregationSum),
			ValueComparison: string(ComparisonMoreEq),
			TimeExpr:        "WEEKLY",
		},
		{
			Name:            "walk and stretch 3 hours a week",
			TargetValue:     3,
			TargetCol:       string(TargetColumnTime),
			TargetMetric:    exerciseTags,
			AggregationType: string(AggregationSum),
			ValueComparison: string(ComparisonMoreEq),
			TimeExpr:        "WEEKLY",
		},
	}

	for i := range goals {
		goals[i].UserID = userID
		if _, err := db.AddUserGoal(ctx, &goals[i]); err != nil {
			return err
		}
	}

	log.Info().Int("goals", len(goals)).Msg("sample goals added")

	return nil
}

// sampleTimeRange matches TimeRange in ui/src/pages/statspage/common.ts.
type sampleTimeRange struct {
	Name            string `json:"name"`
	RangeStart      string `json:"rangeStart"`
	RangeEnd        string `json:"rangeEnd"`
	GroupBy         string `json:"groupBy"`
	AggregationFunc string `json:"aggregationFunc"`
}

// sampleDashboardCard matches DashboardCard in ui/src/pages/statspage/common.ts.
type sampleDashboardCard struct {
	ID               int      `json:"id"`
	Type             string   `json:"type"`
	Title            string   `json:"title"`
	VisibleMacros    []string `json:"visibleMacros"`
	VisibleEventLogs []string `json:"visibleEventLogs"`
	SelectedTags     []string `json:"selectedTags"`
	SelectedMetrics  []string `json:"selectedMetrics"`
	// Exercise cards only.
	SelectedExercises []int             `json:"selectedExercises,omitempty"`
	ExerciseMeasure   string            `json:"exerciseMeasure,omitempty"`
	GraphStyle        string            `json:"graphStyle,omitempty"`
	HiddenLabels      []string          `json:"hiddenLabels"`
	TimeRanges        []sampleTimeRange `json:"timeRanges"`
	CurTimeRange      int               `json:"curTimeRange"`
	UseNetwork        bool              `json:"useNetwork"`
}

// createSampleDashboards adds three stats dashboards over the sample week:
// food and body, time by tag, and the debug tags.
func createSampleDashboards(ctx context.Context, db DB, userID int, exerciseIDs map[string]int) error {

	jpTags := []string{
		"jp:anime", "jp:reading", "jp:video", "jp:anki", "jp:game", "jp:conversation",
		"jp:shadowing", "jp:music", "jp:passive listening",
	}

	// Every timespan tag, for a chart with many series.
	allTags := append([]string{}, jpTags...)
	allTags = append(allTags,
		"work:coding", "work:meetings", "work:email", "life:cooking", "life:cleaning", "life:commute",
		"life:sleep", "exercise:walk",
	)

	debugTags := sampleDebugTagStrings()

	dashboards := []struct {
		Name  string
		Cards []sampleDashboardCard
	}{
		{
			Name: "health",
			Cards: []sampleDashboardCard{
				{
					Type: "macros", Title: "Macronutrients Consumed (g)",
					VisibleMacros: []string{"fat", "net_carbs", "fibre", "protein"},
				},
				{
					Type: "macros", Title: "Calories", GraphStyle: "bar",
					VisibleMacros: []string{"calorie"},
				},
				{
					Type: "eventlogs", Title: "Blood Glucose & Insulin",
					VisibleEventLogs: []string{"blood_glucose", "actual_insulin_taken"},
				},
				{
					Type: "bodylog", Title: "Weight",
					SelectedMetrics: []string{"weight"},
				},
				{
					Type: "bodylog", Title: "Body Metrics", GraphStyle: "table",
					SelectedMetrics: []string{"weight", "body fat", "waist", "resting heart rate"},
				},
				{
					Type: "exercise", Title: "Deadlift Weight", GraphStyle: "line",
					SelectedExercises: []int{exerciseIDs["deadlift"]},
					ExerciseMeasure:   string(ExerciseMeasureWeight),
				},
				{
					Type: "exercise", Title: "Time per Exercise", GraphStyle: "bar",
					SelectedExercises: []int{
						exerciseIDs["jumping jack"], exerciseIDs["push-up"], exerciseIDs["squat"],
						exerciseIDs["plank"], exerciseIDs["deadlift"], exerciseIDs["run"],
					},
					ExerciseMeasure: string(ExerciseMeasureTime),
				},
			},
		},
		{
			Name: "time",
			Cards: []sampleDashboardCard{
				{Type: "time", Title: "Japanese", GraphStyle: "bar", SelectedTags: jpTags},
				{Type: "time", Title: "Japanese Share", GraphStyle: "pie", SelectedTags: jpTags},
				{
					Type: "time", Title: "Work", GraphStyle: "line",
					SelectedTags: []string{"work:coding", "work:meetings", "work:email"},
				},
				{Type: "time", Title: "Everything", GraphStyle: "bar", SelectedTags: allTags},
				{Type: "time", Title: "Everything Table", GraphStyle: "table", SelectedTags: allTags},
			},
		},
		{
			// A long name with no spaces, for the dashboard picker.
			Name: "debug " + sampleDebugTags[1].Name,
			Cards: []sampleDashboardCard{
				{
					Type:         "time",
					Title:        "Debug tags " + sampleDebugTags[0].Name,
					GraphStyle:   "bar",
					SelectedTags: debugTags,
				},
				{Type: "time", Title: sampleDebugTags[2].Name, GraphStyle: "table", SelectedTags: debugTags},
				{Type: "time", Title: sampleDebugTags[4].Name, GraphStyle: "pie", SelectedTags: debugTags},
				{Type: "time", Title: sampleDebugTags[3].Name, GraphStyle: "line", SelectedTags: debugTags},
			},
		},
	}

	for _, d := range dashboards {

		data, err := json.Marshal(sampleFillCards(d.Cards))
		if err != nil {
			return err
		}

		dashboard := TblUserDashboard{UserID: userID, Name: d.Name, Data: string(data)}

		if _, err := db.AddUserDashboard(ctx, &dashboard); err != nil {
			return err
		}
	}

	return nil
}

// withAggregation returns a copy of ranges with every aggregation set to agg.
func withAggregation(ranges []sampleTimeRange, agg string) []sampleTimeRange {
	out := make([]sampleTimeRange, len(ranges))
	for i, r := range ranges {
		r.AggregationFunc = agg
		out[i] = r
	}

	return out
}

// sampleFillCards numbers the cards and fills the fields every card has the same way.
// Empty lists are set to [] rather than left null, as the UI expects.
func sampleFillCards(cards []sampleDashboardCard) []sampleDashboardCard {

	ranges := []sampleTimeRange{
		{Name: "24 hours", RangeStart: "now-24h", RangeEnd: "now+24h", GroupBy: "MINUTE", AggregationFunc: "SUM"},
		{Name: "7 days", RangeStart: "now-7d", RangeEnd: "now+1d", GroupBy: "DAY", AggregationFunc: "SUM"},
		{Name: "28 days", RangeStart: "now-28d", RangeEnd: "now+1d", GroupBy: "DAY", AggregationFunc: "SUM"},
		// For data made with more days.
		{Name: "1 year", RangeStart: "now-1y", RangeEnd: "now+1d", GroupBy: "WEEK", AggregationFunc: "SUM"},
		{Name: "5 years", RangeStart: "now-5y", RangeEnd: "now+1d", GroupBy: "MONTH", AggregationFunc: "SUM"},
	}

	// The 7 day range, since that is what the sample data covers.
	const week = 1

	for i := range cards {
		cards[i].ID = i
		cards[i].TimeRanges = ranges
		// The heaviest set is what a weight chart is for; a sum of weights means nothing.
		if cards[i].ExerciseMeasure == string(ExerciseMeasureWeight) {
			cards[i].TimeRanges = withAggregation(ranges, "MAX")
		}
		cards[i].CurTimeRange = week
		cards[i].HiddenLabels = []string{}
		// Ask the server for the data: without this the charts only use the most recent
		// timespans and event logs the page loaded (50 by default), not the whole week.
		cards[i].UseNetwork = true
		if cards[i].VisibleMacros == nil {
			cards[i].VisibleMacros = []string{}
		}
		if cards[i].VisibleEventLogs == nil {
			cards[i].VisibleEventLogs = []string{}
		}
		if cards[i].SelectedTags == nil {
			cards[i].SelectedTags = []string{}
		}
		if cards[i].SelectedMetrics == nil {
			cards[i].SelectedMetrics = []string{}
		}
	}

	return cards
}
