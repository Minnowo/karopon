// list_tag_namespaces: the categories of the user's tags.

package timetrack

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListTagNamespaces lists the categories of the user's tags.
var ListTagNamespaces = action.New(action.Spec{
	Name:        string(database.PermListTagNamespaces),
	Description: "List the categories the user's tags are in, such as work.",
}, listTagNamespaces)

func listTagNamespaces(ctx context.Context, c action.Call, _ struct{}) ([]string, error) {

	out := []string{}

	if err := c.Db.LoadUserTagNamespaces(ctx, c.User.ID, &out); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to read user tag categories")
		return nil, tagsLoadFailed()
	}

	if out == nil {
		out = []string{}
	}

	return out, nil
}
