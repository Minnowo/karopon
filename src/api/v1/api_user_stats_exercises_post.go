// POST /api/stats/exercises: bucketed values from saved workout runs, one series per exercise.

package v1

import (
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/auth"
	"karopon/src/database"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

type ExerciseStatsRequest struct {
	// Exercise IDs, one series each.
	Exercises     []int                    `json:"exercises"`
	Measure       database.ExerciseMeasure `json:"measure"`
	Start         string                   `json:"start"`
	End           string                   `json:"end"`
	GroupBy       string                   `json:"groupby"`
	AggregateFunc string                   `json:"aggregate"`
	Timezone      database.Timezone        `json:"timezone"`
}

func (a *APIV1) postExerciseStats(w http.ResponseWriter, r *http.Request) {

	user := auth.GetUser(r)

	if user == nil {
		api.WriteNoUserProblem(w)
		return
	}

	var req ExerciseStatsRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Debug().Err(err).Msg("Invalid json.")
		api.WriteUnreadableProblem(w)
		return
	}

	groupBy := database.GroupBy(req.GroupBy)
	aggregation := database.AggregationFunc(req.AggregateFunc)

	if !groupBy.IsValid() || !aggregation.IsValid() || !req.Measure.IsValid() {
		api.WriteStatusProblem(
			w,
			http.StatusBadRequest,
			api.CodeChartSettingsInvalid,
			"This chart's settings are not valid. Edit the chart and save it again.",
		)

		return
	}

	// Same day offset handling as postStatsTime: DayTimeOffsetSeconds marks when the user's day
	// starts, it is not a UTC offset.
	shift := time.Duration(user.DayTimeOffsetSeconds) * time.Second
	adjustedNow := req.Timezone.TimeNowDayOffsetShifted(shift)

	startTime, err := database.ParseRelativeTimeExpr(req.Start, adjustedNow, shift)
	if err != nil {
		api.WriteStatusProblem(
			w,
			http.StatusBadRequest,
			api.CodeChartStartInvalid,
			"The chart's start time could not be understood. Edit the chart's time range.",
		)

		return
	}

	endTime, err := database.ParseRelativeTimeExpr(req.End, adjustedNow, shift)
	if err != nil {
		api.WriteStatusProblem(
			w,
			http.StatusBadRequest,
			api.CodeChartEndInvalid,
			"The chart's end time could not be understood. Edit the chart's time range.",
		)

		return
	}

	var data []database.ExercisePoint
	err = a.Db.LoadUserExerciseTimeData(
		r.Context(),
		user.ID,
		startTime,
		endTime,
		req.Exercises,
		req.Measure,
		user.WeightUnit,
		aggregation,
		groupBy,
		req.Timezone,
		shift,
		&data,
	)

	if err != nil {
		log.Error().Err(err).Str("user", user.Name).Msg("failed to load exercise stats")
		api.WriteStatusProblem(
			w,
			http.StatusInternalServerError,
			api.CodeChartLoadFailed,
			"The chart could not be loaded. Reload the page to try again.",
		)

		return
	}

	api.WriteJSONArr(w, data)
}
