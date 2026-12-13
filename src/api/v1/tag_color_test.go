// A tag color must be a hex color or a theme color; anything else is refused with its own code.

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

func TestTagColorInvalidIsCoded(t *testing.T) {

	a := newTestAPI(&mock_db.BaseMockDB{})

	rr := sendAsUser(t, a.serve(timetrack.SetTagColor).ServeHTTP, `{"colors":[{"namespace":"work","color":"red"}]}`)

	require.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Equal(t, api.CodeTagColorInvalid, decodeProblem(t, rr).Code)
}
