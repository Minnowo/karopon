// list_activities: the user's activities with their tags.

package timetrack

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// ListActivities lists the user's activities with their tags.
var ListActivities = action.New(action.Spec{
	Name: string(database.PermListActivities),
	Description: "List the user's activities, named things to time, each with its tag and planned " +
		"duration in minutes.",
}, listActivities)

func listActivities(ctx context.Context, c action.Call, _ struct{}) ([]database.ActivityWithTag, error) {

	out := []database.ActivityWithTag{}

	if err := c.Db.LoadUserActivities(ctx, c.User.ID, &out); err != nil {

		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to read activities")

		return nil, action.Internal(
			api.CodeActivitiesLoadFailed,
			"Your activities could not be loaded. Reload the page to try again.",
		)
	}

	if out == nil {
		out = []database.ActivityWithTag{}
	}

	return out, nil
}
