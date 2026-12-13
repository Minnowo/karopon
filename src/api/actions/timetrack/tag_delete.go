// delete_tag: remove a tag; time logged with it loses it.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

// DeleteTag removes a tag from everything tagged with it.
var DeleteTag = action.New(action.Spec{
	Name:        string(database.PermDeleteTag),
	Description: "Delete a tag. Time logged with it stays, without the tag.",
}, deleteTag)

func deleteTag(ctx context.Context, c action.Call, in TagIn) (action.None, error) {

	ns, name := strings.TrimSpace(in.Namespace), strings.TrimSpace(in.Name)

	if ns == "" || name == "" {
		return action.None{}, action.Failed(
			http.StatusBadRequest,
			api.CodeTagRequestUnreadable,
			"The request could not be read. Reload the page and try again.",
		)
	}

	if err := c.Db.DeleteUserTag(ctx, c.User.ID, ns, name); err != nil {
		log.Warn().Err(err).Str("user", c.User.Name).Str("namespace", ns).Str("name", name).Msg("failed to delete tag")
		return action.None{}, action.Internal(api.CodeTagDeleteFailed, "The tag could not be deleted. Try again.")
	}

	return action.None{}, nil
}
