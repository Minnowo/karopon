// set_tag_color: set the chart colors of tag categories.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

// TagColorIn is the color of one tag category.
type TagColorIn struct {
	Namespace string `json:"namespace" jsonschema:"The tag category, e.g. work."`
	Color     string `json:"color"     jsonschema:"A hex color like #ff8800, or a theme color like --primary."`
}

// SetTagColorsIn is the colors to set.
type SetTagColorsIn struct {
	Colors []TagColorIn `json:"colors" jsonschema:"The categories and their colors."`
}

// SetTagColor sets the colors of tag categories.
var SetTagColor = action.New(action.Spec{
	Name:        string(database.PermSetTagColor),
	Description: "Set the chart color of one or more tag categories.",
}, setTagColor)

func setTagColor(ctx context.Context, c action.Call, in SetTagColorsIn) (action.None, error) {

	// A body without colors, such as one with a misspelled key, would otherwise do nothing.
	if in.Colors == nil {
		return action.None{}, tagColorUnreadable()
	}

	colors := make([]database.TblUserTagColor, 0, len(in.Colors))

	for _, tc := range in.Colors {

		if tc.Namespace == "" {
			return action.None{}, tagColorUnreadable()
		}

		if !reColorHex.MatchString(tc.Color) && !reColorCSSVar.MatchString(tc.Color) {
			return action.None{}, action.Failed(
				http.StatusBadRequest,
				api.CodeTagColorInvalid,
				"Use a color like #ff8800 or a theme color like --primary.",
			)
		}

		colors = append(colors, database.TblUserTagColor{UserID: c.User.ID, Namespace: tc.Namespace, Color: tc.Color})
	}

	if err := c.Db.SetUserTagColors(ctx, colors); err != nil {
		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to set tag colors")
		return action.None{}, action.Internal(
			api.CodeTagColorSaveFailed,
			"The tag color could not be saved. Try again.",
		)
	}

	return action.None{}, nil
}
