// list_tags: the user's tags.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListTags lists the user's tags.
var ListTags = action.New(action.Spec{
	Name:        string(database.PermListTags),
	Description: "List the user's tags, each a category and a name, such as work:desk.",
}, listTags)

func listTags(ctx context.Context, c action.Call, _ struct{}) ([]database.TblUserTag, error) {

	out := []database.TblUserTag{}

	if err := c.Db.LoadUserTags(ctx, c.User.ID, &out); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to read user tags")
		return nil, tagsLoadFailed()
	}

	if out == nil {
		out = []database.TblUserTag{}
	}

	return out, nil
}

// tagsLoadFailed answers tags the database could not load.
func tagsLoadFailed() error {
	return action.Internal(api.CodeTagsLoadFailed, "Your tags could not be loaded. Reload the page to try again.")
}
