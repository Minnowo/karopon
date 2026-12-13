package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAccessScopes(t *testing.T) {

	s, err := ParseAccessScopes("workout:write,food:read,create_goal")
	require.NoError(t, err)
	assert.Equal(t, map[AccessArea]AccessLevel{AreaWorkout: AccessWrite, AreaFood: AccessRead}, s.Areas)
	assert.Equal(t, map[Permission]bool{PermCreateGoal: true}, s.Perms)

	s, err = ParseAccessScopes("")
	require.NoError(t, err)
	assert.True(t, s.IsEmpty())

	for _, bad := range []string{
		"food", "food:delete", "money:read", "food:read,food:write", "food:read,", " food:read",
		"create_goals", "create_goal,create_goal", "create_goal:read",
	} {
		_, err := ParseAccessScopes(bad)
		assert.ErrorIs(t, err, ErrInvalidAccessScopes, bad)
	}
}

func TestAccessScopesString(t *testing.T) {

	s := AccessScopes{
		Areas: map[AccessArea]AccessLevel{AreaGoals: AccessRead, AreaFood: AccessWrite, AreaBody: AccessNone},
		Perms: map[Permission]bool{PermDeletePlan: true, PermListFoods: true},
	}
	assert.Equal(t, "food:write,goals:read,list_foods,delete_plan", s.String())

	back, err := ParseAccessScopes(s.String())
	require.NoError(t, err)
	assert.Equal(t, s.String(), back.String())

	assert.True(t, AccessScopes{}.IsEmpty(), "the zero value gives nothing")
	assert.True(t, AccessScopes{Areas: map[AccessArea]AccessLevel{AreaBody: AccessNone}}.IsEmpty())
}

func TestAccessScopesAllows(t *testing.T) {

	s, err := ParseAccessScopes("food:read,workout:write,delete_goal")
	require.NoError(t, err)

	assert.True(t, s.Allows(PermListFoods), "area read covers reads")
	assert.False(t, s.Allows(PermCreateFood), "area read does not cover writes")
	assert.True(t, s.Allows(PermListPlans), "area write covers reads")
	assert.True(t, s.Allows(PermDeletePlan), "area write covers writes")
	assert.True(t, s.Allows(PermDeleteGoal), "a single permission")
	assert.False(t, s.Allows(PermListGoals), "a single permission covers nothing else")
	assert.False(t, s.Allows(PermListBodyLogs))
	assert.False(t, s.Allows("delete_everything"), "an unknown permission is never allowed")
	assert.False(t, AccessScopes{}.Allows(PermListFoods))
}

func TestPermissionsAreUniqueAndInAreaOrder(t *testing.T) {

	seen := map[Permission]bool{}
	area := 0

	for _, info := range Permissions {

		assert.False(t, seen[info.Name], "%s listed twice", info.Name)
		seen[info.Name] = true

		for area < len(AccessAreas) && AccessAreas[area] != info.Area {
			area++
		}
		assert.Less(t, area, len(AccessAreas), "%s is out of area order", info.Name)
	}
}
