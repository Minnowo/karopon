package database

import (
	"context"
	"encoding/json"
	"math"
	"math/rand/v2"
	"time"

	"github.com/pkg/errors"
)

// sampleFiveThreeOne matches FIVE_THREE_ONE in ui/src/pages/workoutpage/plan_templates.ts: the
// reps and percent of the training max of each of the 3 sets, for each of the 4 weeks.
var sampleFiveThreeOne = [4][3]struct {
	Reps int
	Pct  float64
}{
	{{5, 65}, {5, 75}, {5, 85}},
	{{3, 70}, {3, 80}, {3, 90}},
	{{5, 75}, {3, 85}, {1, 95}},
	{{5, 40}, {5, 50}, {5, 60}},
}

// samplePtr returns a pointer to a copy of v.
func samplePtr[T any](v T) *T {
	return &v
}

// samplePlanRun is one logged run of a plan workout.
type samplePlanRun struct {
	Name    string
	DaysAgo int
	Week    int
	Slot    int
	// The workout's targets that week, as the UI would have worked them out.
	Structure sampleWorkoutStructure
	// Exercises that miss a rep on every set, so the run is not a hit for their rule.
	Miss map[int]bool
	// Exercises whose last set is done for as many reps as possible, for 5/3/1.
	AMRAP map[int]bool
}

// createSamplePlans adds two plans with runs logged as them: a linear plan with progression
// rules, one skipped workout and changes over the weeks, and a repeating 5/3/1 plan given as
// percents of a training max, now in its second cycle.
func createSamplePlans(
	ctx context.Context,
	db DB,
	userID int,
	ids map[string]int,
	workouts map[string]sampleWorkout,
	rng *rand.Rand,
	days int,
	today time.Time,
	now time.Time,
) error {

	if err := createSampleStrengthPlan(ctx, db, userID, ids, workouts, rng, days, today, now); err != nil {
		return errors.Wrap(err, "strength base")
	}

	if err := createSample531Plan(ctx, db, userID, ids, rng, days, today, now); err != nil {
		return errors.Wrap(err, "bench 5/3/1")
	}

	return nil
}

func createSampleStrengthPlan(
	ctx context.Context,
	db DB,
	userID int,
	ids map[string]int,
	workouts map[string]sampleWorkout,
	rng *rand.Rand,
	days int,
	today time.Time,
	now time.Time,
) error {

	lift, ok1 := workouts["deadlift day"]
	run, ok2 := workouts["easy run"]
	if !ok1 || !ok2 {
		return errors.New("missing sample workouts")
	}

	deadlift, goblet, runID := ids["deadlift"], ids["goblet squat"], ids["run"]

	structure := PlanStructure{
		Weeks: 6,
		Slots: []PlanSlot{
			{
				WorkoutID: run.ID,
				Changes: []PlanChange{
					{Week: 3, ExerciseID: runID, Nth: 1, Distance: samplePtr(6.0)},
					{Week: 5, ExerciseID: runID, Nth: 1, Distance: samplePtr(7.0)},
				},
			},
			{
				WorkoutID: lift.ID,
				// A lighter week 5, with fewer deadlift sets.
				Changes: []PlanChange{{Week: 5, ExerciseID: deadlift, Nth: 1, Rounds: samplePtr(3)}},
			},
		},
		Rules: []PlanRule{
			{ExerciseID: deadlift, Kind: PlanRuleLinear, Step: 2.5, Unit: WorkoutUnitKg},
			{ExerciseID: goblet, Kind: PlanRuleDouble, Step: 2.5, Unit: WorkoutUnitKg, MinReps: 12, MaxReps: 16},
		},
	}

	// The deadlift sessions: hit, hit, then a miss, so the next run keeps the weight. Linear adds
	// 2.5 kg after each hit, and double progression on the goblet squat, hit every time, climbs
	// from 12 reps.
	liftAt := func(deadliftKg float64, gobletReps int) sampleWorkoutStructure {
		return sampleWithTargets(lift.Structure, func(s *sampleWorkoutStep) {
			switch s.ExerciseID {
			case deadlift:
				s.Weight = deadliftKg
			case goblet:
				s.Reps = gobletReps
			}
		})
	}
	runAt := func(km float64) sampleWorkoutStructure {
		return sampleWithTargets(run.Structure, func(s *sampleWorkoutStep) { s.Distance = km })
	}

	const liftName, runName = "deadlift day", "easy run"

	// This week's run was skipped, so the week list shows it, and the deadlift day is next.
	runs := []samplePlanRun{
		{Name: runName, DaysAgo: 23, Week: 1, Slot: 1, Structure: runAt(5)},
		{Name: liftName, DaysAgo: 22, Week: 1, Slot: 2, Structure: liftAt(100, 12)},
		{Name: runName, DaysAgo: 20, Week: 2, Slot: 1, Structure: runAt(5)},
		{Name: liftName, DaysAgo: 18, Week: 2, Slot: 2, Structure: liftAt(102.5, 13)},
		{Name: runName, DaysAgo: 16, Week: 3, Slot: 1, Structure: runAt(6)},
		{Name: liftName, DaysAgo: 13, Week: 3, Slot: 2, Structure: liftAt(105, 14), Miss: map[int]bool{deadlift: true}},
	}

	return addSamplePlan(ctx, db, userID, "strength base", "deadlift up 2.5 kg a session", structure, runs, 4, 2,
		rng, days, today, now)
}

func createSample531Plan(
	ctx context.Context,
	db DB,
	userID int,
	ids map[string]int,
	rng *rand.Rand,
	days int,
	today time.Time,
	now time.Time,
) error {

	bench, pushup := ids["bench press"], ids["push-up"]

	benchStep := sampleWorkoutStep{
		ExerciseID: bench, Kind: StepKindWeighted, Reps: 5, Weight: 50, Unit: "kg", name: "bench press",
	}
	workout := sampleWorkoutStructure{
		V:    1,
		Cues: map[string]any{"beeps": true, "betweenSetsSeconds": 120},
		Sets: []sampleWorkoutSet{
			{Name: "bench", Rounds: 1, Steps: []sampleWorkoutStep{benchStep, benchStep, benchStep}},
			{
				Name: "push-ups", Rounds: 3, BetweenRoundsSeconds: 60,
				Steps: []sampleWorkoutStep{
					{ExerciseID: pushup, Kind: StepKindReps, Reps: 15, name: "push-up"},
				},
			},
		},
	}

	raw, err := json.Marshal(workout)
	if err != nil {
		return err
	}

	w := TblUserWorkout{UserID: userID, Name: "bench 5/3/1", Note: "", Structure: string(raw)}
	workoutID, err := db.AddUserWorkout(ctx, &w)
	if err != nil {
		return err
	}

	const tm, tmStep = 80.0, 2.5

	var changes []PlanChange
	for week, sets := range sampleFiveThreeOne {
		for i, x := range sets {
			changes = append(changes, PlanChange{
				Week:       week + 1,
				ExerciseID: bench,
				Nth:        i + 1,
				Reps:       samplePtr(float64(x.Reps)),
				WeightPct:  samplePtr(x.Pct),
			})
		}
	}

	structure := PlanStructure{
		Weeks:  4,
		Slots:  []PlanSlot{{WorkoutID: workoutID, Changes: changes}},
		TMs:    []PlanTM{{ExerciseID: bench, Weight: tm, Unit: WorkoutUnitKg, Step: tmStep}},
		Repeat: true,
	}

	// One run a week for six weeks: a whole cycle and two weeks of the next, with the training max
	// 2.5 kg higher. The last set of the first three weeks is done for extra reps.
	var runs []samplePlanRun
	for week := 1; week <= 6; week++ {
		cycle, cw := (week-1)/4, (week-1)%4
		trainingMax := tm + float64(cycle)*tmStep
		nth := 0
		targets := sampleWithTargets(workout, func(s *sampleWorkoutStep) {
			if s.ExerciseID != bench {
				return
			}
			x := sampleFiveThreeOne[cw][nth]
			s.Reps = x.Reps
			s.Weight = math.Round(trainingMax*x.Pct/100/2.5) * 2.5
			nth++
		})
		runs = append(runs, samplePlanRun{
			Name:      w.Name,
			DaysAgo:   47 - 7*week,
			Week:      week,
			Slot:      1,
			Structure: targets,
			AMRAP:     map[int]bool{bench: cw < 3},
		})
	}

	return addSamplePlan(ctx, db, userID, "bench 5/3/1", "", structure, runs, 7, 1, rng, days, today, now)
}

// sampleWithTargets returns a copy of the structure with f applied to every step, in order.
func sampleWithTargets(s sampleWorkoutStructure, f func(*sampleWorkoutStep)) sampleWorkoutStructure {
	out := s
	out.Sets = make([]sampleWorkoutSet, len(s.Sets))
	for i, set := range s.Sets {
		set.Steps = append([]sampleWorkoutStep(nil), set.Steps...)
		for j := range set.Steps {
			f(&set.Steps[j])
		}
		out.Sets[i] = set
	}

	return out
}

// addSamplePlan saves the plan, logs its runs that fit in the sample days, and moves it to week
// and slot.
func addSamplePlan(
	ctx context.Context,
	db DB,
	userID int,
	name string,
	note string,
	structure PlanStructure,
	runs []samplePlanRun,
	week int,
	slot int,
	rng *rand.Rand,
	days int,
	today time.Time,
	now time.Time,
) error {

	raw, err := json.Marshal(structure)
	if err != nil {
		return err
	}

	plan := TblUserPlan{UserID: userID, Name: name, Note: note, Structure: string(raw)}
	planID, err := db.AddUserPlan(ctx, &plan)
	if err != nil {
		return err
	}

	for _, r := range runs {

		if r.DaysAgo >= days {
			continue
		}

		start := today.AddDate(0, 0, -r.DaysAgo).Add(7*time.Hour + time.Duration(rng.IntN(60))*time.Minute)
		steps, stop := samplePlanRunSteps(userID, r, start, rng)
		if stop.After(now) {
			continue
		}

		workoutID := structure.Slots[r.Slot-1].WorkoutID
		id := planID
		wl := NewWorkoutLog{
			WorkoutLog: TblUserWorkoutLog{
				UserID:    userID,
				WorkoutID: &workoutID,
				Name:      r.Name,
				StartTime: TimeMillis(start),
				StopTime:  TimeMillis(stop),
				Completed: true,
				PlanID:    &id,
				PlanWeek:  r.Week,
				PlanSlot:  r.Slot,
			},
			Steps: steps,
		}

		if _, err := db.AddUserWorkoutLog(ctx, &wl); err != nil {
			return err
		}
	}

	return db.SetUserPlanPosition(ctx, userID, planID, week, slot)
}

// samplePlanRunSteps plays a plan run from start and returns its logged steps and the time it
// ended. Every set hits its targets exactly unless the run misses or goes past them.
func samplePlanRunSteps(userID int, r samplePlanRun, start time.Time, rng *rand.Rand) ([]NewWorkoutLogStep, time.Time) {

	cursor := start
	var steps []NewWorkoutLogStep

	for setIdx, set := range r.Structure.Sets {
		for round := 1; round <= set.Rounds; round++ {
			for stepIdx, s := range set.Steps {

				reps := s.Reps
				switch {
				case r.Miss[s.ExerciseID]:
					reps--
				case r.AMRAP[s.ExerciseID] && stepIdx == len(set.Steps)-1 && round == set.Rounds:
					reps += 1 + rng.IntN(4)
				}

				seconds := s.Seconds
				switch s.Kind {
				case StepKindTimed:
				case StepKindReps, StepKindWeighted:
					seconds = reps * (2 + rng.IntN(3))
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
						ActualReps:     reps,
						ActualWeight:   s.Weight,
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
