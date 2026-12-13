// list_tag_colors: the colors the time charts show each tag category in.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListTagColors lists the colors of the user's tag categories.
var ListTagColors = action.New(action.Spec{
	Name:        string(database.PermListTagColors),
	Description: "List the colors the charts show each tag category in.",
}, listTagColors)

func listTagColors(ctx context.Context, c action.Call, _ struct{}) ([]database.TblUserTagColor, error) {

	out := []database.TblUserTagColor{}

	if err := c.Db.LoadUserTagColors(ctx, c.User.ID, &out); err != nil {

		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to read tag colors")

		return nil, action.Internal(
			api.CodeTagColorsLoadFailed,
			"Your tag colors could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.TblUserTagColor{}
	}

	return out, nil
}
