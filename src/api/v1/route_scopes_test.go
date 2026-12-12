package v1

import (
	"context"
	"database/sql"
	"karopon/src/api"
	"karopon/src/database"
	"karopon/src/database/mock_db"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEveryRouteDeclaresItsScope fails when a route is registered without read, write,
// anyToken or account, so every route decides whether access tokens may use it.
func TestEveryRouteDeclaresItsScope(t *testing.T) {

	r := mux.NewRouter()
	newTestAPI(&mock_db.BaseMockDB{}).Register(r)

	checked := 0

	err := r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {

		path, err := route.GetPathTemplate()
		if route.GetHandler() == nil || err != nil || noUserExempt[path] {
			return nil //nolint:nilerr // subrouters have no handler or template
		}

		_, ok := route.GetHandler().(*scopedHandler)
		assert.True(t, ok, "route %s does not declare its scope", path)
		checked++

		return nil
	})
	require.NoError(t, err)
	assert.Greater(t, checked, 50, "the walk must reach the registered handlers")
}

type scopeMockDB struct {
	mock_db.BaseMockDB
	token database.TblUserAccessToken
}

func (m *scopeMockDB) AddUserAccessToken(ctx context.Context, t *database.TblUserAccessToken) (int, error) {
	m.token = *t
	m.token.ID = 1

	return 1, nil
}

func (m *scopeMockDB) LoadUserAccessTokenByHash(ctx context.Context, h []byte, out *database.TblUserAccessToken) error {
	if string(h) != string(m.token.Token) {
		return sql.ErrNoRows
	}
	*out = m.token

	return nil
}

func (m *scopeMockDB) SetUserAccessTokenLastUsed(ctx context.Context, id int, at database.TimeMillis) error {
	return nil
}

func (m *scopeMockDB) LoadUserByID(ctx context.Context, id int, out *database.TblUser) error {
	*out = database.TblUser{ID: id, Name: "alice"}

	return nil
}

func TestAccessTokenScopesOnRoutes(t *testing.T) {

	db := &scopeMockDB{}
	a := newTestAPI(db)
	r := mux.NewRouter()
	a.Register(r)

	secret, _, err := a.UserReg.NewAccessToken(
		t.Context(), 1, "test", database.AccessScopes{database.AreaFood: database.AccessRead}, time.Time{},
	)
	require.NoError(t, err)

	send := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer "+secret)
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		return rr
	}

	assert.Equal(t, http.StatusOK, send(http.MethodGet, "/api/time").Code, "any token may read the time")
	assert.Equal(t, http.StatusOK, send(http.MethodGet, "/api/user").Code, "any token may read the user")

	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/api/workouts"},
		{http.MethodPost, "/api/food/new"},
		{http.MethodPost, "/api/user/update"},
		{http.MethodGet, "/api/sessions"},
		{http.MethodGet, "/api/accesstokens"},
	} {
		rr := send(c.method, c.path)
		assert.Equal(t, http.StatusForbidden, rr.Code, c.path)
		assert.Equal(t, api.CodeTokenScope, decodeProblem(t, rr).Code, c.path)
	}
}

func TestScopedHandlerAllows(t *testing.T) {

	readFood := database.AccessScopes{database.AreaFood: database.AccessRead}
	writeFood := database.AccessScopes{database.AreaFood: database.AccessWrite}
	h := func(http.ResponseWriter, *http.Request) {}

	assert.True(t, read(database.AreaFood, h).allows(readFood))
	assert.False(t, write(database.AreaFood, h).allows(readFood))
	assert.True(t, write(database.AreaFood, h).allows(writeFood))
	assert.False(t, read(database.AreaBody, h).allows(writeFood))
	assert.True(t, anyToken(h).allows(database.AccessScopes{}))
	assert.False(t, account(h).allows(writeFood), "account routes never take a token")
}
