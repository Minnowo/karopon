// create_tag: add a tag.

package timetrack

import (
	"context"
	"errors"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"strings"

	"github.com/rs/zerolog/log"
)

// CreateTag adds a tag and answers with it.
var CreateTag = action.New(action.Spec{
	Name:        string(database.PermCreateTag),
	Description: "Add a tag: a category and a name, such as work:desk. A tag the user already has is refused.",
}, createTag)

func createTag(ctx context.Context, c action.Call, in TagIn) (database.TblUserTag, error) {

	tag := database.TblUserTag{
		UserID: c.User.ID, Namespace: strings.TrimSpace(in.Namespace), Name: strings.TrimSpace(in.Name),
	}

	if errs := checkTagParts(tag.Namespace, tag.Name, "#/namespace", "#/name"); len(errs) > 0 {
		return tag, action.Invalid(errs...)
	}

	id, err := c.Db.AddUserTag(ctx, &tag)

	if errors.Is(err, database.ErrAlreadyExists) {
		return tag, action.Exists(api.FieldProblem{
			Pointer: "#/name",
			Code:    api.CodeTagAlreadyExists,
			Params:  api.Params{"namespace": tag.Namespace, "name": tag.Name},
			Detail:  fmt.Sprintf("You already have a tag called %s:%s.", tag.Namespace, tag.Name),
		})
	}

	if err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to add a tag")
		return tag, action.Internal(api.CodeTagSaveFailed, "The tag could not be saved. Try again.")
	}

	tag.ID = id

	return tag, nil
}
