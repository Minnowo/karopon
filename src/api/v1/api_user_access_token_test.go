package v1

import (
	"context"
	"encoding/json"
	"karopon/src/api"
	"karopon/src/database"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type tokenMockDB struct {
	scopeMockDB
	deleted []int
}

func (m *tokenMockDB) LoadUserAccessTokens(ctx context.Context, userID int, out *[]database.TblUserAccessToken) error {
	*out = []database.TblUserAccessToken{m.token}

	return nil
}

func (m *tokenMockDB) DeleteUserAccessToken(ctx context.Context, userID int, id int) error {
	m.deleted = append(m.deleted, id)

	return nil
}

func (m *tokenMockDB) UpdateUserAccessToken(ctx context.Context, t *database.TblUserAccessToken) error {
	if t.ID != m.token.ID || t.UserID != m.token.UserID {
		return database.ErrUserDoesNotHaveThisID
	}
	m.token.Name = t.Name
	m.token.Scopes = t.Scopes
	m.token.Expires = t.Expires

	return nil
}

func (m *tokenMockDB) LoadUserPlans(ctx context.Context, userID int, out *[]database.TblUserPlan) error {
	*out = []database.TblUserPlan{}

	return nil
}

func TestAddAccessTokenValidation(t *testing.T) {

	a := newTestAPI(&tokenMockDB{})
	future := time.Now().Add(time.Hour).UnixMilli()
	past := time.Now().Add(-time.Hour).UnixMilli()

	cases := []struct {
		name string
		body string
		code api.ErrorCode
	}{
		{"no name", `{"name":"  ","scopes":"food:read"}`, api.CodeAccessTokenNameRequired},
		{
			"long name",
			`{"name":"` + strings.Repeat("a", 101) + `","scopes":"food:read"}`,
			api.CodeAccessTokenNameTooLong,
		},
		{"bad scopes", `{"name":"x","scopes":"food:all"}`, api.CodeAccessTokenScopesInvalid},
		{"no scopes", `{"name":"x","scopes":""}`, api.CodeAccessTokenScopesEmpty},
		{"expired", `{"name":"x","scopes":"food:read","expires":` + itoa(past) + `}`, api.CodeAccessTokenExpiresPast},
	}

	for _, c := range cases {
		rr := sendAsUser(t, a.addUserAccessToken, c.body)
		assert.Equal(t, http.StatusUnprocessableEntity, rr.Code, c.name)
		assert.Equal(t, []api.ErrorCode{c.code}, problemCodes(t, rr), c.name)
	}

	rr := sendAsUser(t, a.addUserAccessToken, `{"name":" claude ","scopes":"workout:write","expires":`+itoa(future)+`}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())

	var res struct {
		Token  map[string]any `json:"token"`
		Secret string         `json:"secret"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &res))
	assert.True(t, strings.HasPrefix(res.Secret, "kp_"))
	assert.Equal(t, "claude", res.Token["name"])
	assert.Equal(t, "workout:write", res.Token["scopes"])
	assert.NotContains(t, res.Token, "token", "the hash is never sent")
}

func TestListAndDeleteAccessTokens(t *testing.T) {

	db := &tokenMockDB{}
	db.token = database.TblUserAccessToken{ID: 4, UserID: 1, Name: "x", Token: make([]byte, 32), Scopes: "food:read"}
	a := newTestAPI(db)

	rr := sendAsUser(t, a.getUserAccessTokens, ``)
	require.Equal(t, http.StatusOK, rr.Code)
	assert.NotContains(t, rr.Body.String(), `"token"`)
	assert.Contains(t, rr.Body.String(), `"scopes":"food:read"`)

	rr = sendAsUser(t, a.deleteUserAccessToken, `{"id":4}`)
	require.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, []int{4}, db.deleted)
}

// TestUpdateAccessTokenScopes changes a token's scopes and checks that the same token can then use a
// route it could not before, without being made again.
func TestUpdateAccessTokenScopes(t *testing.T) {

	db := &tokenMockDB{}
	a := newTestAPI(db)
	r := mux.NewRouter()
	a.Register(r)

	scopes, err := database.ParseAccessScopes("food:read")
	require.NoError(t, err)
	secret, row, err := a.UserReg.NewAccessToken(t.Context(), 1, "agent", scopes, time.Time{})
	require.NoError(t, err)
	db.token.UserID = 1

	listPlans := func() int {
		req := httptest.NewRequest(http.MethodGet, "/api/plans", nil)
		req.Header.Set("Authorization", "Bearer "+secret)
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)

		return rr.Code
	}

	require.Equal(t, http.StatusForbidden, listPlans())

	id := strconv.Itoa(row.ID)
	rr := sendAsUser(t, a.updateUserAccessToken, `{"id":`+id+`,"name":" agent 2 ","scopes":"list_plans,food:read"}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Equal(t, "agent 2", db.token.Name)
	assert.Equal(t, "food:read,list_plans", db.token.Scopes, "scopes are stored in their written order")

	assert.NotEqual(t, http.StatusForbidden, listPlans(), "the same token now has the new permission")

	rr = sendAsUser(t, a.updateUserAccessToken, `{"id":99,"name":"x","scopes":"food:read"}`)
	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Equal(t, api.CodeAccessTokenNotFound, decodeProblem(t, rr).Code)

	rr = sendAsUser(t, a.updateUserAccessToken, `{"id":`+id+`,"name":"x","scopes":"drop_tables"}`)
	assert.Equal(t, []api.ErrorCode{api.CodeAccessTokenScopesInvalid}, problemCodes(t, rr))
	assert.Equal(t, "agent 2", db.token.Name, "a refused change saves nothing")
}

// TestUpdateExpiredAccessToken checks that an expired token can be renamed with its expiry left as
// it is, but cannot be given another date that has passed.
func TestUpdateExpiredAccessToken(t *testing.T) {

	expired := time.Now().Add(-48 * time.Hour).Truncate(time.Millisecond)
	db := &tokenMockDB{}
	db.token = database.TblUserAccessToken{
		ID: 4, UserID: 1, Name: "old", Scopes: "food:read", Expires: database.TimeMillis(expired),
	}
	a := newTestAPI(db)

	kept := itoa(expired.UnixMilli())
	rr := sendAsUser(t, a.updateUserAccessToken, `{"id":4,"name":"new","scopes":"food:read","expires":`+kept+`}`)
	require.Equal(t, http.StatusOK, rr.Code, rr.Body.String())
	assert.Equal(t, "new", db.token.Name)

	moved := itoa(expired.Add(time.Hour).UnixMilli())
	rr = sendAsUser(t, a.updateUserAccessToken, `{"id":4,"name":"newer","scopes":"food:read","expires":`+moved+`}`)
	assert.Equal(t, []api.ErrorCode{api.CodeAccessTokenExpiresPast}, problemCodes(t, rr))
	assert.Equal(t, "new", db.token.Name)
}

func itoa(v int64) string {
	return strconv.FormatInt(v, 10)
}
