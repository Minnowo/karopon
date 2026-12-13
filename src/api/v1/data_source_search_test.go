// Tests for the food search in a data source: the id and the query come from
// the URL, and each bad part has its own code.

package v1

import (
	"karopon/src/api"
	"karopon/src/api/actions/food"
	"karopon/src/api/auth"
	"karopon/src/database"
	"karopon/src/database/mock_db"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDataSourceFoodSearchReportsBadParts(t *testing.T) {

	cases := []struct {
		name string
		vars map[string]string
		code api.ErrorCode
	}{
		{"no query", map[string]string{"id": "3"}, api.CodeDataSourceQueryRequired},
		{"blank query", map[string]string{"id": "3", "query": "   "}, api.CodeDataSourceQueryLength},
		{"id not a number", map[string]string{"id": "x", "query": "rice"}, api.CodeDataSourceRequestUnreadable},
	}

	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req = auth.PutUser(req, &database.TblUser{ID: 1, Name: "alice"})
		req = mux.SetURLVars(req, c.vars)
		rr := httptest.NewRecorder()

		newTestAPI(&mock_db.BaseMockDB{}).serve(food.SearchDataSource).ServeHTTP(rr, req)

		require.Equal(t, http.StatusBadRequest, rr.Code, c.name)
		assert.Equal(t, c.code, decodeProblem(t, rr).Code, c.name)
	}
}
