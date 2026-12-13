// Scopes of personal access tokens: what a token may do, given as whole areas (read or write) and
// as single permissions (see access_permission.go).

package database

import (
	"slices"
	"strings"

	"github.com/pkg/errors"
)

var ErrInvalidAccessScopes = errors.New("access token scopes are not valid")

// AccessArea is a part of a user's data an access token can be given.
type AccessArea string

const (
	// AreaFood is foods, events, event logs and data sources.
	AreaFood AccessArea = "food"
	// AreaBody is body logs and body metrics.
	AreaBody AccessArea = "body"
	// AreaWorkout is exercises, workouts, plans and workout logs.
	AreaWorkout AccessArea = "workout"
	// AreaTime is timespans, tags, tag colors, activities and reminders.
	AreaTime AccessArea = "time"
	// AreaGoals is goals, dashboards and stats.
	AreaGoals AccessArea = "goals"
)

// AccessAreas lists every area in the order scopes are written.
var AccessAreas = []AccessArea{AreaFood, AreaBody, AreaWorkout, AreaTime, AreaGoals}

// AccessLevel is what a token may do in an area. Write includes read.
type AccessLevel int

const (
	AccessNone AccessLevel = iota
	AccessRead
	AccessWrite
)

var accessLevelNames = map[string]AccessLevel{"read": AccessRead, "write": AccessWrite}

// AccessScopes is what a token was given: a level for whole areas, and single permissions on top.
// The zero value gives nothing.
type AccessScopes struct {
	// Areas holds the level of each area given whole; a missing area has none.
	Areas map[AccessArea]AccessLevel
	// Perms holds the single permissions given.
	Perms map[Permission]bool
}

// ParseAccessScopes reads scopes joined by commas. Each is "area:read", "area:write" or a
// permission name, e.g. "food:read,workout:write,create_goal". An unknown area, level or
// permission, or one given twice, is an error.
func ParseAccessScopes(s string) (AccessScopes, error) {

	out := AccessScopes{Areas: map[AccessArea]AccessLevel{}, Perms: map[Permission]bool{}}

	if s == "" {
		return out, nil
	}

	for part := range strings.SplitSeq(s, ",") {

		area, level, isArea := strings.Cut(part, ":")

		if !isArea {

			if _, known := LookupPermission(Permission(part)); !known {
				return AccessScopes{}, errors.Wrapf(ErrInvalidAccessScopes, "bad scope %q", part)
			}

			if out.Perms[Permission(part)] {
				return AccessScopes{}, errors.Wrapf(ErrInvalidAccessScopes, "permission %q given twice", part)
			}

			out.Perms[Permission(part)] = true

			continue
		}

		lvl, known := accessLevelNames[level]

		if !known || !slices.Contains(AccessAreas, AccessArea(area)) {
			return AccessScopes{}, errors.Wrapf(ErrInvalidAccessScopes, "bad scope %q", part)
		}

		if _, dup := out.Areas[AccessArea(area)]; dup {
			return AccessScopes{}, errors.Wrapf(ErrInvalidAccessScopes, "area %q given twice", area)
		}

		out.Areas[AccessArea(area)] = lvl
	}

	return out, nil
}

// String writes the scopes as ParseAccessScopes reads them: areas in AccessAreas order, then
// permissions in Permissions order. Areas with no access are left out.
func (s AccessScopes) String() string {

	var parts []string

	for _, area := range AccessAreas {
		switch s.Areas[area] {
		case AccessRead:
			parts = append(parts, string(area)+":read")
		case AccessWrite:
			parts = append(parts, string(area)+":write")
		case AccessNone:
		}
	}

	for _, info := range Permissions {
		if s.Perms[info.Name] {
			parts = append(parts, string(info.Name))
		}
	}

	return strings.Join(parts, ",")
}

// IsEmpty reports whether the scopes allow nothing at all.
func (s AccessScopes) IsEmpty() bool {
	return s.String() == ""
}

// Allows reports whether the scopes let a token use the permission: given on its own, or through
// its area (read covers the area's permissions that do not change data, write covers all of them).
// An unknown permission is never allowed.
func (s AccessScopes) Allows(p Permission) bool {

	info, known := LookupPermission(p)

	if !known {
		return false
	}

	if s.Perms[p] {
		return true
	}

	if info.Write {
		return s.Areas[info.Area] >= AccessWrite
	}

	return s.Areas[info.Area] >= AccessRead
}
