// delete_tag_color: remove the chart colors of tag categories.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"slices"

	"github.com/rs/zerolog/log"
)

// DeleteTagColorsIn names the categories whose colors to remove.
type DeleteTagColorsIn struct {
	Namespace []string `json:"namespace" jsonschema:"The tag categories."`
}

// DeleteTagColor removes the colors of tag categories, so the charts pick their own.
var DeleteTagColor = action.New(action.Spec{
	Name:        string(database.PermDeleteTagColor),
	Description: "Remove the chart color of one or more tag categories, so the charts pick one.",
}, deleteTagColor)

func deleteTagColor(ctx context.Context, c action.Call, in DeleteTagColorsIn) (action.None, error) {

	if len(in.Namespace) == 0 {
		return action.None{}, tagColorUnreadable()
	}

	if slices.Contains(in.Namespace, "") {
		return action.None{}, tagColorUnreadable()
	}

	if err := c.Db.DeleteUserTagColors(ctx, c.User.ID, in.Namespace); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to remove tag colors")
		return action.None{}, action.Internal(
			api.CodeTagColorDeleteFailed,
			"The tag color could not be removed. Try again.",
		)
	}

	return action.None{}, nil
}
