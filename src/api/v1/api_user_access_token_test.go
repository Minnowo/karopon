package v1

import (
	"context"
	"encoding/json"
	"karopon/src/api"
	"karopon/src/database"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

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

func itoa(v int64) string {
	return strconv.FormatInt(v, 10)
}
