// get_exercise_stats: values from saved runs, bucketed over time, one series per exercise, for
// the stats charts.

package workout

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/api/actions/chart"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ExerciseStatsIn is one exercise chart.
type ExerciseStatsIn struct {
	chart.RangeIn

	Exercises []int                    `json:"exercises" jsonschema:"Exercise ids, one series each."`
	Measure   database.ExerciseMeasure `json:"measure"   jsonschema:"TIME, REPS, WEIGHT or VOLUME."`
}

// GetExerciseStats answers the points of an exercise chart. Weights are in the user's unit.
var GetExerciseStats = action.New(action.Spec{
	Name: string(database.PermGetExerciseStats),
	Description: "Chart data from saved runs: one series per exercise of a measure over time, grouped and " +
		"added up as asked. Weights are in the user's unit.",
}, getExerciseStats)

func getExerciseStats(ctx context.Context, c action.Call, in ExerciseStatsIn) ([]database.ExercisePoint, error) {

	if !in.Measure.IsValid() {
		return nil, chart.SettingsInvalid()
	}

	r, err := in.Read(c.User)
	if err != nil {
		return nil, err
	}

	out := []database.ExercisePoint{}

	err = c.Db.LoadUserExerciseTimeData(
		ctx, c.User.ID, r.Start, r.End, in.Exercises, in.Measure, c.User.WeightUnit, r.Aggregation, r.GroupBy,
		r.Timezone, r.Shift, &out,
	)

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to load exercise chart")

		return nil, chart.LoadFailed()
	}

	if out == nil {
		out = []database.ExercisePoint{}
	}

	return out, nil
}
