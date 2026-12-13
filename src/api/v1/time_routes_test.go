// Tests for the time routes on a real database: timespans with tags, activities, reminders and the
// time chart.

package v1

import (
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/api/actions/timetrack"
	"karopon/src/database"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTimespanRoundTrip(t *testing.T) {

	a, _ := newSqliteAPI(t)
	start := strconv.FormatInt(time.Now().Add(-2*time.Hour).UnixMilli(), 10)
	stop := strconv.FormatInt(time.Now().Add(-time.Hour).UnixMilli(), 10)

	rr := sendAsUser(t, a.serve(timetrack.CreateTimespan).ServeHTTP, `{"timespan":{"start_time":`+start+
		`,"stop_time":`+stop+`,"note":" read "},"tags":[{"namespace":"hobby","name":"reading"}]}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	var made database.TaggedTimespan
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &made))
	assert.Positive(t, made.Timespan.ID)
	require.NotNil(t, made.Timespan.Note)
	assert.Equal(t, "read", *made.Timespan.Note)

	id := strconv.Itoa(made.Timespan.ID)
	rr = sendAsUser(t, a.serve(timetrack.UpdateTimespan).ServeHTTP,
		`{"id":`+id+`,"start_time":`+stop+`,"stop_time":`+start+`}`)
	require.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Equal(t, []string{"#/stop_time"}, problemPointers(t, rr))

	rr = sendAsUser(t, a.serve(timetrack.SetTimespanTags).ServeHTTP,
		`{"timespan":{"id":`+id+`},"tags":[{"namespace":"hobby","name":"books"}]}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	rr = getAsUser(t, a.serve(timetrack.ListTaggedTimespans).ServeHTTP)
	var list []database.TaggedTimespan
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &list))
	require.Len(t, list, 1)
	require.Len(t, list[0].Tags, 1)
	assert.Equal(t, "books", list[0].Tags[0].Name)

	rr = sendAsUser(t, a.serve(timetrack.GetTimeStats).ServeHTTP,
		`{"tags":["hobby:books"],"start":"now-1d","end":"now","groupby":"DAY","aggregate":"SUM","timezone":"UTC"}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Contains(t, rr.Body.String(), "hobby:books")

	rr = sendAsUser(t, a.serve(timetrack.DeleteTimespan).ServeHTTP, `{"id":`+id+`}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = getAsUser(t, a.serve(timetrack.ListTimespans).ServeHTTP)
	assert.JSONEq(t, `[]`, rr.Body.String())
}

func TestActivityAndReminderRoundTrip(t *testing.T) {

	a, _ := newSqliteAPI(t)

	rr := sendAsUser(t, a.serve(timetrack.CreateActivity).ServeHTTP,
		`{"name":" Reading ","tag_namespace":"hobby","tag_name":"reading","duration":30}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	var activity database.TblUserActivity
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &activity))
	assert.Equal(t, "Reading", activity.Name)
	aid := strconv.Itoa(activity.ID)

	rr = getAsUser(t, a.serve(timetrack.ListTags).ServeHTTP)
	assert.Contains(t, rr.Body.String(), `"name":"reading"`, "an activity's tag is added")

	rr = sendAsUser(t, a.serve(timetrack.CreateReminder).ServeHTTP,
		`{"reminder":{"name":"Read","interval_minutes":60},"activity_ids":[`+aid+`]}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	var reminder database.TblUserReminder
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &reminder))
	assert.Equal(t, "random", reminder.ActivityMode, "defaults are filled in")
	assert.Equal(t, "chime", reminder.Sound)

	rr = sendAsUser(t, a.serve(timetrack.CreateReminder).ServeHTTP,
		`{"reminder":{"name":"x","interval_minutes":5,"active_timers":"[1]"}}`)
	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeReminderUnreadable, decodeProblem(t, rr).Code)

	rid := strconv.Itoa(reminder.ID)
	rr = sendAsUser(t, a.serve(timetrack.SetReminderActivities).ServeHTTP, `{"reminder_id":`+rid+`,"activity_ids":[]}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	rr = getAsUser(t, a.serve(timetrack.ListReminders).ServeHTTP)
	var reminders []database.ReminderWithActivities
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &reminders))
	require.Len(t, reminders, 1)
	assert.Empty(t, reminders[0].Activities)

	rr = sendAsUser(t, a.serve(timetrack.DeleteReminder).ServeHTTP, `{"id":`+rid+`}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = sendAsUser(t, a.serve(timetrack.DeleteActivity).ServeHTTP, `{"id":`+aid+`}`)
	require.Equal(t, http.StatusOK, rr.Code)
	rr = getAsUser(t, a.serve(timetrack.ListActivities).ServeHTTP)
	assert.JSONEq(t, `[]`, rr.Body.String())
}

func TestTagSearchAndRename(t *testing.T) {

	a, _ := newSqliteAPI(t)

	for _, name := range []string{"desk", "meeting"} {
		rr := sendAsUser(t, a.serve(timetrack.CreateTag).ServeHTTP, `{"namespace":"work","name":"`+name+`"}`)
		require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	}

	rr := getAsUser(t, withQuery(a.serve(timetrack.SearchTags).ServeHTTP, "?namespace=work&s=de"))
	require.Equal(t, http.StatusOK, rr.Code)
	assert.Contains(t, rr.Body.String(), "desk")
	assert.NotContains(t, rr.Body.String(), "meeting")

	rr = sendAsUser(t, a.serve(timetrack.UpdateTag).ServeHTTP,
		`{"namespace":"work","name":"desk","new_namespace":"work","new_name":"meeting"}`)
	require.Equal(t, http.StatusConflict, rr.Code)
	assert.Equal(t, api.CodeTagRenameAlreadyExists, decodeProblem(t, rr).Code)

	rr = sendAsUser(t, a.serve(timetrack.UpdateTag).ServeHTTP,
		`{"namespace":"work","name":"desk","new_namespace":"work","new_name":"meeting","merge":true}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	rr = getAsUser(t, a.serve(timetrack.ListTags).ServeHTTP)
	assert.NotContains(t, rr.Body.String(), "desk", "merged into meeting")
}

func TestTimeRefusals(t *testing.T) {

	a, _ := newSqliteAPI(t)

	cases := []struct {
		name string
		act  *action.Action
		body string
		code api.ErrorCode
	}{
		{
			"colors as a bare array, as before",
			timetrack.SetTagColor,
			`[{"namespace":"work","color":"#fff"}]`,
			api.CodeUnreadable,
		},
		{"colors under another key", timetrack.SetTagColor, `{"colours":[]}`, api.CodeTagColorRequestUnreadable},
		{"update of timespan 0", timetrack.UpdateTimespan, `{"id":0,"start_time":1}`, api.CodeTimerNotFound},
		{"tags of timespan 0", timetrack.SetTimespanTags, `{"timespan":{"id":0},"tags":[]}`, api.CodeTimerNotFound},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rr := sendAsUser(t, a.serve(c.act).ServeHTTP, c.body)
			require.Equal(t, http.StatusBadRequest, rr.Code, rr.Body.String())
			assert.Equal(t, c.code, decodeProblem(t, rr).Code)
		})
	}
}

func TestTimespanPaging(t *testing.T) {

	a, _ := newSqliteAPI(t)

	for _, act := range []*action.Action{timetrack.ListTimespans, timetrack.ListTaggedTimespans} {
		for _, q := range []string{"", "?n=0", "?n=-1", "?n=3"} {
			rr := getAsUser(t, withQuery(a.serve(act).ServeHTTP, q))
			require.Equal(t, http.StatusOK, rr.Code, act.Name+q)
			assert.JSONEq(t, `[]`, rr.Body.String(), act.Name+q)
		}

		rr := getAsUser(t, withQuery(a.serve(act).ServeHTTP, "?n=x"))
		require.Equal(t, http.StatusBadRequest, rr.Code, act.Name)
		assert.Equal(t, api.CodeTimersRequestUnreadable, decodeProblem(t, rr).Code)
	}

	rr := getAsUser(t, withQuery(a.serve(timetrack.ListTaggedTimespans).ServeHTTP, "?offset=-1"))
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}
