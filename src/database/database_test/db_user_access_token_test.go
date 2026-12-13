package database_test

import (
	"database/sql"
	"karopon/src/database"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testUserAccessTokenLifecycle(t *testing.T, newTestDB NewTestDB, lock *sync.Mutex) {

	lock.Lock()
	t.Cleanup(lock.Unlock)

	ctx := t.Context()
	db := newTestDB(t)

	userID := getTestUser(t, db)
	otherID := getTestUser2(t, db)

	hash := make([]byte, 32)
	hash[0] = 7
	tok := database.TblUserAccessToken{
		UserID: userID,
		Name:   "claude",
		Token:  hash,
		Scopes: "workout:write,food:read",
	}

	id, err := db.AddUserAccessToken(ctx, &tok)
	require.NoError(t, err)
	assert.Positive(t, id)

	var loaded database.TblUserAccessToken
	require.NoError(t, db.LoadUserAccessTokenByHash(ctx, hash, &loaded))
	assert.Equal(t, id, loaded.ID)
	assert.Equal(t, userID, loaded.UserID)
	assert.Equal(t, "claude", loaded.Name)
	assert.Equal(t, "workout:write,food:read", loaded.Scopes)
	assert.True(t, loaded.Expires.Time().IsZero(), "no expiry")
	assert.True(t, loaded.LastUsed.Time().IsZero(), "never used")
	assert.False(t, loaded.Created.Time().IsZero())

	used := time.Now().Truncate(time.Second)
	require.NoError(t, db.SetUserAccessTokenLastUsed(ctx, id, database.TimeMillis(used)))

	var list []database.TblUserAccessToken
	require.NoError(t, db.LoadUserAccessTokens(ctx, userID, &list))
	require.Len(t, list, 1)
	assert.Equal(t, used.UnixMilli(), list[0].LastUsed.Time().UnixMilli())

	require.NoError(t, db.LoadUserAccessTokens(ctx, otherID, &list))
	assert.Empty(t, list)

	// The owner can change its name, scopes and expiry; the hash and last use stay.
	expires := time.Now().Add(time.Hour).Truncate(time.Second)
	edit := database.TblUserAccessToken{
		ID: id, UserID: userID, Name: "agent", Scopes: "create_plan", Expires: database.TimeMillis(expires),
	}
	require.NoError(t, db.UpdateUserAccessToken(ctx, &edit))
	require.NoError(t, db.LoadUserAccessTokenByHash(ctx, hash, &loaded))
	assert.Equal(t, "agent", loaded.Name)
	assert.Equal(t, "create_plan", loaded.Scopes)
	assert.Equal(t, expires.UnixMilli(), loaded.Expires.Time().UnixMilli())
	assert.Equal(t, used.UnixMilli(), loaded.LastUsed.Time().UnixMilli())

	// Another user cannot change it.
	steal := database.TblUserAccessToken{ID: id, UserID: otherID, Name: "mine", Scopes: "food:write"}
	require.ErrorIs(t, db.UpdateUserAccessToken(ctx, &steal), database.ErrUserDoesNotHaveThisID)
	require.NoError(t, db.LoadUserAccessTokenByHash(ctx, hash, &loaded))
	assert.Equal(t, "agent", loaded.Name)

	// Another user cannot delete it.
	require.NoError(t, db.DeleteUserAccessToken(ctx, otherID, id))
	require.NoError(t, db.LoadUserAccessTokenByHash(ctx, hash, &loaded))

	require.NoError(t, db.DeleteUserAccessToken(ctx, userID, id))
	err = db.LoadUserAccessTokenByHash(ctx, hash, &loaded)
	assert.ErrorIs(t, err, sql.ErrNoRows)
}
