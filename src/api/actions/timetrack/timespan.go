// What the timespan (timer) actions take, and the checks a timespan must pass. A timespan is a
// stretch of time with tags; one without a stop time is a running timer.

package timetrack

import (
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"
)

// TimespanIn is a stretch of time.
type TimespanIn struct {
	StartTime database.TimeMillis `json:"start_time"`
	StopTime  database.TimeMillis `json:"stop_time,omitzero" jsonschema:"When it ended; leave out for a running timer."`
	Note      *string             `json:"note,omitempty"     jsonschema:"A note; left out or null is none."`
}

// buildTimespan checks a timespan and makes the row to store: a stop time, if set, is not before
// the start. pointer is where the stop time is in the request, for the field problem.
func buildTimespan(userID int, id int, in TimespanIn, pointer string) (database.TblUserTimespan, error) {

	row := database.TblUserTimespan{ID: id, UserID: userID, StartTime: in.StartTime, StopTime: in.StopTime}

	if in.Note != nil {
		note := strings.TrimSpace(*in.Note)
		row.Note = &note
	}

	// A running timer has no stop time yet (zero); only a set stop time can be out of order.
	if !row.StopTime.Time().IsZero() && row.StartTime.Time().After(row.StopTime.Time()) {
		return row, action.Invalid(api.FieldProblem{
			Pointer: pointer,
			Code:    api.CodeTimerStopBeforeStart,
			Detail:  "The end time is before the start time. Change one of them.",
		})
	}

	return row, nil
}

// tagRows makes the tags to store with a timespan.
func tagRows(in []TagIn) []database.TblUserTag {

	out := make([]database.TblUserTag, 0, len(in))
	for _, t := range in {
		out = append(out, database.TblUserTag{Namespace: t.Namespace, Name: t.Name})
	}

	return out
}

// timerNotFound answers a timespan id that cannot be one of the user's.
func timerNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeTimerNotFound,
		"This timer could not be found. Reload the page and try again.",
	)
}

// timerSaveFailed answers a timespan the database could not save.
func timerSaveFailed() error {
	return action.Internal(api.CodeTimerSaveFailed, "The timer could not be saved. Try again.")
}

// timersLoadFailed answers timespans the database could not load.
func timersLoadFailed() error {
	return action.Internal(api.CodeTimersLoadFailed, "Your timers could not be loaded. Reload the page to try again.")
}

// timersRequestUnreadable answers paging values that cannot be read.
func timersRequestUnreadable() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeTimersRequestUnreadable,
		"The request could not be read. Reload the page and try again.",
	)
}
