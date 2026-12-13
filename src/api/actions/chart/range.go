// The time range and grouping every stats chart takes, and reading them into times the database
// queries use.

package chart

import (
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"time"
)

// RangeIn is when a chart covers and how it groups its values.
type RangeIn struct {
	Start         string            `json:"start"     jsonschema:"now, or now-N with h, d, w, m or y: now-90d."`
	End           string            `json:"end"       jsonschema:"Like start, e.g. now."`
	GroupBy       string            `json:"groupby"   jsonschema:"DAY, WEEK, MONTH, YEAR or ONE."`
	AggregateFunc string            `json:"aggregate" jsonschema:"SUM, AVG, MIN or MAX within each group."`
	Timezone      database.Timezone `json:"timezone"`
}

// Range is a RangeIn read for a user: the times, grouping and the user's day shift.
type Range struct {
	Start       time.Time
	End         time.Time
	GroupBy     database.GroupBy
	Aggregation database.AggregationFunc
	Timezone    database.Timezone
	// Shift is the user's DayTimeOffsetSeconds: when their day starts, not a UTC offset.
	Shift time.Duration
}

// Read checks the grouping and reads the start and end for user. Relative times are taken in the
// user's day, so "now-1d" means their yesterday.
func (in RangeIn) Read(user *database.TblUser) (Range, error) {

	out := Range{
		GroupBy:     database.GroupBy(in.GroupBy),
		Aggregation: database.AggregationFunc(in.AggregateFunc),
		Timezone:    in.Timezone,
		Shift:       time.Duration(user.DayTimeOffsetSeconds) * time.Second,
	}

	if !out.GroupBy.IsValid() || !out.Aggregation.IsValid() {
		return out, SettingsInvalid()
	}

	now := in.Timezone.TimeNowDayOffsetShifted(out.Shift)

	start, err := database.ParseRelativeTimeExpr(in.Start, now, out.Shift)
	if err != nil {
		return out, action.Failed(
			http.StatusBadRequest,
			api.CodeChartStartInvalid,
			"The chart's start time could not be understood. Edit the chart's time range.",
		)
	}

	end, err := database.ParseRelativeTimeExpr(in.End, now, out.Shift)
	if err != nil {
		return out, action.Failed(
			http.StatusBadRequest,
			api.CodeChartEndInvalid,
			"The chart's end time could not be understood. Edit the chart's time range.",
		)
	}

	out.Start = start
	out.End = end

	return out, nil
}

// SettingsInvalid answers chart settings that are not ones the charts offer.
func SettingsInvalid() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeChartSettingsInvalid,
		"This chart's settings are not valid. Edit the chart and save it again.",
	)
}

// LoadFailed answers a chart the database could not load.
func LoadFailed() error {
	return action.Internal(api.CodeChartLoadFailed, "The chart could not be loaded. Reload the page to try again.")
}
