// Tests for the time chart request: a bad group, or a time range that cannot
// be read, is answered with the chart code for that part.

package v1

import (
	"karopon/src/api"
	"karopon/src/api/actions/timetrack"
	"karopon/src/database/mock_db"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChartRequestReportsBadParts(t *testing.T) {

	handler := newTestAPI(&mock_db.BaseMockDB{}).serve(timetrack.GetTimeStats).ServeHTTP

	cases := []struct {
		name string
		body string
		code api.ErrorCode
	}{
		{"unknown group", `{"start":"now","end":"now","groupby":"FORTNIGHT","aggregate":"SUM"}`,
			api.CodeChartSettingsInvalid},
		{"unknown aggregation", `{"start":"now","end":"now","groupby":"DAY","aggregate":"MEDIAN"}`,
			api.CodeChartSettingsInvalid},
		{"start not understood", `{"start":"yesterday-ish","end":"now","groupby":"DAY","aggregate":"SUM"}`,
			api.CodeChartStartInvalid},
		{"end not understood", `{"start":"now","end":"later","groupby":"DAY","aggregate":"SUM"}`,
			api.CodeChartEndInvalid},
	}

	for _, c := range cases {
		rr := sendAsUser(t, handler, c.body)
		require.Equal(t, http.StatusBadRequest, rr.Code, c.name)
		assert.Equal(t, c.code, decodeProblem(t, rr).Code, c.name)
	}
}
