// get_exercise_stats: values from saved runs, bucketed over time, one series per exercise, for
// the stats charts.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

// ExerciseStatsIn is one exercise chart.
type ExerciseStatsIn struct {
	Exercises     []int                    `json:"exercises" jsonschema:"Exercise ids, one series each."`
	Measure       database.ExerciseMeasure `json:"measure"   jsonschema:"TIME, REPS, WEIGHT or VOLUME."`
	Start         string                   `json:"start"     jsonschema:"now, or now-N with h, d, w, m or y: now-90d."`
	End           string                   `json:"end"       jsonschema:"Like start, e.g. now."`
	GroupBy       string                   `json:"groupby"   jsonschema:"DAY, WEEK, MONTH, YEAR or ONE."`
	AggregateFunc string                   `json:"aggregate" jsonschema:"SUM, AVG, MIN or MAX within each group."`
	Timezone      database.Timezone        `json:"timezone"`
}

// GetExerciseStats answers the points of an exercise chart. Weights are in the user's unit.
var GetExerciseStats = action.New(action.Spec{
	Name: string(database.PermGetExerciseStats),
	Description: "Chart data from saved runs: one series per exercise of a measure over time, grouped and " +
		"added up as asked. Weights are in the user's unit.",
}, getExerciseStats)

func getExerciseStats(ctx context.Context, c action.Call, in ExerciseStatsIn) ([]database.ExercisePoint, error) {

	groupBy := database.GroupBy(in.GroupBy)
	aggregation := database.AggregationFunc(in.AggregateFunc)

	if !groupBy.IsValid() || !aggregation.IsValid() || !in.Measure.IsValid() {
		return nil, action.Failed(
			http.StatusBadRequest,
			api.CodeChartSettingsInvalid,
			"This chart's settings are not valid. Edit the chart and save it again.",
		)
	}

	// DayTimeOffsetSeconds marks when the user's day starts; it is not a UTC offset.
	shift := time.Duration(c.User.DayTimeOffsetSeconds) * time.Second
	adjustedNow := in.Timezone.TimeNowDayOffsetShifted(shift)

	start, err := database.ParseRelativeTimeExpr(in.Start, adjustedNow, shift)
	if err != nil {
		return nil, action.Failed(
			http.StatusBadRequest,
			api.CodeChartStartInvalid,
			"The chart's start time could not be understood. Edit the chart's time range.",
		)
	}

	end, err := database.ParseRelativeTimeExpr(in.End, adjustedNow, shift)
	if err != nil {
		return nil, action.Failed(
			http.StatusBadRequest,
			api.CodeChartEndInvalid,
			"The chart's end time could not be understood. Edit the chart's time range.",
		)
	}

	out := []database.ExercisePoint{}

	err = c.Db.LoadUserExerciseTimeData(
		ctx, c.User.ID, start, end, in.Exercises, in.Measure, c.User.WeightUnit, aggregation, groupBy, in.Timezone,
		shift, &out,
	)

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to load exercise chart")

		return nil, action.Internal(
			api.CodeChartLoadFailed,
			"The chart could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.ExercisePoint{}
	}

	return out, nil
}
