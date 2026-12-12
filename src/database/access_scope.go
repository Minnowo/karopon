// Scopes of personal access tokens: which parts of a user's data a token can read or write.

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

// AccessScopes holds the level of each area a token was given; a missing area has none.
type AccessScopes map[AccessArea]AccessLevel

// ParseAccessScopes reads scopes written as "area:level" joined by commas, e.g.
// "food:read,workout:write". An unknown area or level, or an area given twice, is an error.
func ParseAccessScopes(s string) (AccessScopes, error) {

	out := AccessScopes{}

	if s == "" {
		return out, nil
	}

	for part := range strings.SplitSeq(s, ",") {

		area, level, ok := strings.Cut(part, ":")
		lvl, known := accessLevelNames[level]

		if !ok || !known || !slices.Contains(AccessAreas, AccessArea(area)) {
			return nil, errors.Wrapf(ErrInvalidAccessScopes, "bad scope %q", part)
		}

		if _, dup := out[AccessArea(area)]; dup {
			return nil, errors.Wrapf(ErrInvalidAccessScopes, "area %q given twice", area)
		}

		out[AccessArea(area)] = lvl
	}

	return out, nil
}

// String writes the scopes as ParseAccessScopes reads them, areas in AccessAreas order. Areas with
// no access are left out.
func (s AccessScopes) String() string {

	var parts []string

	for _, area := range AccessAreas {
		switch s[area] {
		case AccessRead:
			parts = append(parts, string(area)+":read")
		case AccessWrite:
			parts = append(parts, string(area)+":write")
		case AccessNone:
		}
	}

	return strings.Join(parts, ",")
}

// Allows reports whether the scopes let a token read the area, or write it when write is set.
func (s AccessScopes) Allows(area AccessArea, write bool) bool {

	if write {
		return s[area] >= AccessWrite
	}

	return s[area] >= AccessRead
}
