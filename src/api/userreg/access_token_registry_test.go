package userreg

import (
	"context"
	"database/sql"
	"karopon/src/database"
	"karopon/src/database/mock_db"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type accessTokenMockDB struct {
	mock_db.BaseMockDB
	mu       sync.Mutex
	tokens   map[string]database.TblUserAccessToken
	lastUsed map[int]database.TimeMillis
	user     *database.TblUser
}

func newAccessTokenMock(user *database.TblUser) *accessTokenMockDB {
	return &accessTokenMockDB{
		tokens:   map[string]database.TblUserAccessToken{},
		lastUsed: map[int]database.TimeMillis{},
		user:     user,
	}
}

func (m *accessTokenMockDB) AddUserAccessToken(ctx context.Context, t *database.TblUserAccessToken) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	row := *t
	row.ID = len(m.tokens) + 1
	m.tokens[string(t.Token)] = row

	return row.ID, nil
}

func (m *accessTokenMockDB) LoadUserAccessTokenByHash(
	ctx context.Context,
	hash []byte,
	out *database.TblUserAccessToken,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.tokens[string(hash)]
	if !ok {
		return sql.ErrNoRows
	}
	*out = row

	return nil
}

func (m *accessTokenMockDB) SetUserAccessTokenLastUsed(ctx context.Context, id int, at database.TimeMillis) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastUsed[id] = at

	return nil
}

func (m *accessTokenMockDB) LoadUserByID(ctx context.Context, id int, out *database.TblUser) error {
	if m.user == nil || m.user.ID != id {
		return sql.ErrNoRows
	}
	*out = *m.user

	return nil
}

func TestAccessTokenRoundTrip(t *testing.T) {

	mock := newAccessTokenMock(&database.TblUser{ID: 3, Name: "bob"})
	reg := NewRegistry(mock, testHMACKey)

	scopes, err := database.ParseAccessScopes("workout:write,create_goal")
	require.NoError(t, err)
	secret, row, err := reg.NewAccessToken(t.Context(), 3, "claude", scopes, time.Time{})
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(secret, AccessTokenPrefix))
	assert.Equal(t, "claude", row.Name)
	assert.Equal(t, "workout:write,create_goal", row.Scopes)
	assert.Positive(t, row.ID)

	user, got, ok := reg.CheckAccessToken(t.Context(), secret)
	require.True(t, ok)
	assert.Equal(t, 3, user.ID)
	assert.Equal(t, scopes, got)
	assert.Contains(t, mock.lastUsed, row.ID, "use is recorded")
}

func TestAccessTokenRejects(t *testing.T) {

	mock := newAccessTokenMock(&database.TblUser{ID: 3})
	reg := NewRegistry(mock, testHMACKey)

	secret, _, err := reg.NewAccessToken(t.Context(), 3, "x", database.AccessScopes{}, time.Time{})
	require.NoError(t, err)

	other := NewRegistry(mock, []byte("another key"))

	for name, tok := range map[string]string{
		"no prefix":      strings.TrimPrefix(secret, AccessTokenPrefix),
		"not hex":        AccessTokenPrefix + "zz",
		"wrong key":      secret,
		"empty":          "",
		"session-shaped": AccessTokenPrefix + strings.Repeat("0", 2*TokenByteSize),
	} {
		r := reg
		if name == "wrong key" {
			r = other
		}
		_, _, ok := r.CheckAccessToken(t.Context(), tok)
		assert.False(t, ok, name)
	}
}

func TestAccessTokenExpired(t *testing.T) {

	mock := newAccessTokenMock(&database.TblUser{ID: 3})
	reg := NewRegistry(mock, testHMACKey)

	secret, _, err := reg.NewAccessToken(t.Context(), 3, "x", database.AccessScopes{}, time.Now().Add(-time.Minute))
	require.NoError(t, err)

	_, _, ok := reg.CheckAccessToken(t.Context(), secret)
	assert.False(t, ok)
}

func TestAccessTokenRevoked(t *testing.T) {

	mock := newAccessTokenMock(&database.TblUser{ID: 3})
	reg := NewRegistry(mock, testHMACKey)

	secret, _, err := reg.NewAccessToken(t.Context(), 3, "x", database.AccessScopes{}, time.Time{})
	require.NoError(t, err)

	clear(mock.tokens)

	_, _, ok := reg.CheckAccessToken(t.Context(), secret)
	assert.False(t, ok)
}
