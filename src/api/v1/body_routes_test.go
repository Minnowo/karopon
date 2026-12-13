// Tests for the body routes on a real database: metrics, logs of their values, the body chart, and
// what deleting a metric does to logs.

package v1

import (
	"encoding/json"
	"karopon/src/api"
	"karopon/src/api/actions/body"
	"karopon/src/database"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBodyRoundTrip(t *testing.T) {

	a, _ := newSqliteAPI(t)

	rr := sendAsUser(t, a.serve(body.CreateBodyMetric).ServeHTTP, `{"name":" weight ","unit":"kg"}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	var weight database.TblUserBodyMetric
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &weight))
	assert.Equal(t, "weight", weight.Name)

	rr = sendAsUser(t, a.serve(body.CreateBodyMetric).ServeHTTP, `{"name":"weight"}`)
	require.Equal(t, http.StatusConflict, rr.Code)
	assert.Equal(t, api.CodeBodyMetricAlreadyExists, decodeProblem(t, rr).Code)

	wid := strconv.Itoa(weight.ID)
	rr = sendAsUser(t, a.serve(body.CreateBodyLog).ServeHTTP, `{"metrics":[{"body_metric_id":`+wid+`,"value":80.5}]}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	var logged database.UserBodyLog
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &logged))
	assert.Positive(t, logged.BodyLog.ID)
	assert.False(t, logged.BodyLog.UserTime.Time().IsZero(), "a log without a time is now")

	rr = sendAsUser(t, a.serve(body.CreateBodyLog).ServeHTTP, `{"metrics":[]}`)
	require.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Equal(t, []api.ErrorCode{api.CodeBodyLogMetricsRequired}, problemCodes(t, rr))

	rr = sendAsUser(t, a.serve(body.CreateBodyLog).ServeHTTP, `{"metrics":[{"body_metric_id":999,"value":1}]}`)
	require.Equal(t, http.StatusConflict, rr.Code)
	assert.Equal(t, api.CodeBodyLogMetricMissing, decodeProblem(t, rr).Code)

	when := strconv.FormatInt(logged.BodyLog.UserTime.Time().UnixMilli(), 10)
	rr = sendAsUser(t, a.serve(body.UpdateBodyLog).ServeHTTP, `{"bodylog":{"id":`+strconv.Itoa(logged.BodyLog.ID)+
		`,"user_time":`+when+`},"metrics":[{"body_metric_id":`+wid+`,"value":79}]}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Empty(t, rr.Body.String(), "an update answers with nothing")

	rr = getAsUser(t, a.serve(body.ListBodyLogs).ServeHTTP)
	var after []database.UserBodyLog
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &after))
	require.Len(t, after, 1)
	assert.InDelta(t, 79, after[0].Metrics[0].Value, 0)
	assert.Equal(t, logged.BodyLog.UserTime.Time().UnixMilli(), after[0].BodyLog.UserTime.Time().UnixMilli())

	rr = sendAsUser(t, a.serve(body.UpdateBodyLog).ServeHTTP,
		`{"bodylog":{"id":999,"user_time":`+when+`},"metrics":[{"body_metric_id":`+wid+`,"value":1}]}`)
	require.Equal(t, http.StatusBadRequest, rr.Code, "a log that is not the user's is not found")
	assert.Equal(t, api.CodeBodyLogNotFound, decodeProblem(t, rr).Code)

	rr = sendAsUser(t, a.serve(body.GetBodyLogStats).ServeHTTP,
		`{"metrics":["weight"],"start":"now-7d","end":"now","groupby":"DAY","aggregate":"AVG","timezone":"UTC"}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Contains(t, rr.Body.String(), "79")

	rr = sendAsUser(t, a.serve(body.DeleteBodyMetric).ServeHTTP, `{"id":`+wid+`}`)
	require.Equal(t, http.StatusOK, rr.Code)

	rr = getAsUser(t, a.serve(body.ListBodyLogs).ServeHTTP)
	var logs []database.UserBodyLog
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &logs))
	for _, l := range logs {
		assert.Empty(t, l.Metrics, "deleting a metric removes its values")
	}

	rr = sendAsUser(t, a.serve(body.DeleteBodyLog).ServeHTTP, `{"id":0}`)
	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeBodyLogNotFound, decodeProblem(t, rr).Code)
}
