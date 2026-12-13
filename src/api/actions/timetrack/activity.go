// What the activity actions take, and the checks an activity must pass. An activity is a named
// thing to time, with a tag and a planned duration.

package timetrack

import (
	"context"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/rs/zerolog/log"
)

// maxActivityNameLength caps an activity's name, in characters: its database column.
const maxActivityNameLength = 255

// ActivityIn is an activity to save.
type ActivityIn struct {
	Name         string `json:"name"           jsonschema:"The activity's name, e.g. Reading."`
	TagNamespace string `json:"tag_namespace"  jsonschema:"The category of the tag its time gets, e.g. hobby."`
	TagName      string `json:"tag_name"       jsonschema:"The name of that tag, e.g. reading. It is added if new."`
	Duration     int    `json:"duration"       jsonschema:"Planned duration in minutes."`
	Note         string `json:"note,omitempty"`
}

// buildActivity checks an activity, adds its tag if the user does not have it, and makes the row
// to store. Every field problem is reported at once.
func buildActivity(ctx context.Context, c action.Call, id int, in ActivityIn) (database.TblUserActivity, error) {

	name := strings.TrimSpace(in.Name)
	ns, tagName := strings.TrimSpace(in.TagNamespace), strings.TrimSpace(in.TagName)

	var errs []api.FieldProblem

	switch {
	case name == "":
		errs = append(errs, api.FieldProblem{
			Pointer: "#/name", Code: api.CodeActivityNameRequired, Detail: "Enter a name for the activity.",
		})
	case utf8.RuneCountInString(name) > maxActivityNameLength:
		errs = append(errs, api.FieldProblem{
			Pointer: "#/name",
			Code:    api.CodeActivityNameTooLong,
			Params:  api.Params{"max": maxActivityNameLength},
			Detail:  fmt.Sprintf("Use a name of at most %d characters.", maxActivityNameLength),
		})
	}

	switch {
	case ns == "" || tagName == "":
		errs = append(errs, api.FieldProblem{
			Pointer: "#/tag_name", Code: api.CodeActivityTagRequired, Detail: "Choose a tag for the activity.",
		})
	case utf8.RuneCountInString(ns) > maxTagPartLength || utf8.RuneCountInString(tagName) > maxTagPartLength:
		errs = append(errs, api.FieldProblem{
			Pointer: "#/tag_name",
			Code:    api.CodeActivityTagTooLong,
			Params:  api.Params{"max": maxTagPartLength},
			Detail:  fmt.Sprintf("Use a tag of at most %d characters on each side of the colon.", maxTagPartLength),
		})
	}

	if in.Duration <= 0 {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/duration", Code: api.CodeActivityDurationNotPositive, Detail: "Duration must be more than 0.",
		})
	}

	if len(errs) > 0 {
		return database.TblUserActivity{}, action.Invalid(errs...)
	}

	tagID, err := c.Db.GetOrCreateUserTag(ctx, c.User.ID, ns, tagName)
	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to find or add an activity's tag")
		return database.TblUserActivity{}, activitySaveFailed()
	}

	return database.TblUserActivity{
		ID: id, UserID: c.User.ID, Name: name, TagID: tagID, Duration: in.Duration, Note: in.Note,
	}, nil
}

// activitySaveFailed answers an activity the database could not save.
func activitySaveFailed() error {
	return action.Internal(api.CodeActivitySaveFailed, "The activity could not be saved. Try again.")
}

// activityNotFound answers an activity id that cannot be one of the user's.
func activityNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeActivityNotFound,
		"This activity could not be found. Reload the page and try again.",
	)
}
