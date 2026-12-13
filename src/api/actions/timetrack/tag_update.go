// update_tag: rename a tag, or merge it into another.

package timetrack

import (
	"context"
	"errors"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

// UpdateTagIn renames a tag.
type UpdateTagIn struct {
	Namespace    string `json:"namespace"       jsonschema:"The tag's category now."`
	Name         string `json:"name"            jsonschema:"The tag's name now."`
	NewNamespace string `json:"new_namespace"   jsonschema:"Its new category."`
	NewName      string `json:"new_name"        jsonschema:"Its new name."`
	Merge        bool   `json:"merge,omitempty" jsonschema:"If the new tag exists, move everything onto it."`
}

// UpdateTag renames a tag everywhere it is used, merging it into the new tag when asked.
var UpdateTag = action.New(action.Spec{
	Name: string(database.PermUpdateTag),
	Description: "Rename a tag everywhere it is used. If a tag with the new name exists it is refused, unless " +
		"merge is set: then everything tagged with the old tag gets the new one and the old tag is deleted.",
}, updateTag)

func updateTag(ctx context.Context, c action.Call, in UpdateTagIn) (action.None, error) {

	ns, name := strings.TrimSpace(in.Namespace), strings.TrimSpace(in.Name)
	newNs, newName := strings.TrimSpace(in.NewNamespace), strings.TrimSpace(in.NewName)

	if ns == "" || name == "" {
		return action.None{}, action.Failed(
			http.StatusBadRequest,
			api.CodeTagNotFound,
			"This tag could not be found. Reload the page and try again.",
		)
	}

	if errs := checkTagParts(newNs, newName, "#/new_namespace", "#/new_name"); len(errs) > 0 {
		return action.None{}, action.Invalid(errs...)
	}

	if ns == newNs && name == newName {
		return action.None{}, action.Invalid(api.FieldProblem{
			Pointer: "#/new_name",
			Code:    api.CodeTagRenameUnchanged,
			Detail:  "Change the category or the name to rename the tag.",
		})
	}

	err := c.Db.UpdateUserTag(ctx, c.User.ID, ns, name, newNs, newName, in.Merge)

	if errors.Is(err, database.ErrTagAlreadyExists) {
		return action.None{}, action.Exists(api.FieldProblem{
			Pointer: "#/new_name",
			Code:    api.CodeTagRenameAlreadyExists,
			Params:  api.Params{"namespace": newNs, "name": newName},
			Detail: fmt.Sprintf(
				"You already have a tag called %s:%s. Tick merge to combine the two tags.",
				newNs,
				newName,
			),
		})
	}

	if err != nil {
		log.Warn().Err(err).Str("user", c.User.Name).Str("namespace", ns).Str("name", name).Msg("failed to update tag")
		return action.None{}, action.Internal(api.CodeTagSaveFailed, "The tag could not be saved. Try again.")
	}

	return action.None{}, nil
}
