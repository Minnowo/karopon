package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAccessScopes(t *testing.T) {

	s, err := ParseAccessScopes("workout:write,food:read")
	require.NoError(t, err)
	assert.Equal(t, AccessScopes{AreaWorkout: AccessWrite, AreaFood: AccessRead}, s)

	s, err = ParseAccessScopes("")
	require.NoError(t, err)
	assert.Empty(t, s)

	for _, bad := range []string{"food", "food:delete", "money:read", "food:read,food:write", "food:read,", " food:read"} {
		_, err := ParseAccessScopes(bad)
		assert.ErrorIs(t, err, ErrInvalidAccessScopes, bad)
	}
}

func TestAccessScopesString(t *testing.T) {

	s := AccessScopes{AreaGoals: AccessRead, AreaFood: AccessWrite, AreaBody: AccessNone}
	assert.Equal(t, "food:write,goals:read", s.String())

	back, err := ParseAccessScopes(s.String())
	require.NoError(t, err)
	assert.Equal(t, AccessScopes{AreaGoals: AccessRead, AreaFood: AccessWrite}, back)
}

func TestAccessScopesAllows(t *testing.T) {

	s := AccessScopes{AreaFood: AccessRead, AreaWorkout: AccessWrite}

	assert.True(t, s.Allows(AreaFood, false))
	assert.False(t, s.Allows(AreaFood, true))
	assert.True(t, s.Allows(AreaWorkout, false), "write implies read")
	assert.True(t, s.Allows(AreaWorkout, true))
	assert.False(t, s.Allows(AreaBody, false))
	assert.False(t, s.Allows("", false), "no area is never allowed")
}
