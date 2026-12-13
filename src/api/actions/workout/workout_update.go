// update_workout: change a saved workout's name, note and sets.

package workout

import (
	"context"
	"errors"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"

	"github.com/rs/zerolog/log"
)

// UpdateWorkoutIn is a workout's new name, note and sets.
type UpdateWorkoutIn struct {
	ID        int         `json:"id"             jsonschema:"The workout's id, from list_workouts."`
	Name      string      `json:"name"           jsonschema:"The workout's name."`
	Note      string      `json:"note,omitempty" jsonschema:"The workout's note; empty clears it."`
	Structure StructureIn `json:"structure"      jsonschema:"Every set and step; they replace the old ones."`
}

// UpdateWorkout replaces a workout's name, note and sets. Cue settings left out are kept.
var UpdateWorkout = action.New(action.Spec{
	Name: string(database.PermUpdateWorkout),
	Description: "Replace a saved workout's name, note and sets. Send every set, as list_workouts gives them " +
		"with your changes: sets left out are removed. Plans using the workout use the new sets.",
}, updateWorkout)

func updateWorkout(ctx context.Context, c action.Call, in UpdateWorkoutIn) (action.None, error) {

	if in.ID <= 0 {
		return action.None{}, workoutNotFound()
	}

	cues := database.DefaultCues()

	if in.Structure.Cues == nil {

		current, err := loadWorkout(ctx, c, in.ID)
		if err != nil {
			return action.None{}, err
		}

		cues = database.ParseWorkoutStructure(current.Structure).Cues
	}

	row, err := buildWorkout(c.User.ID, in.ID, in.Name, in.Note, in.Structure, cues)
	if err != nil {
		return action.None{}, err
	}

	err = c.Db.UpdateUserWorkout(ctx, &row)

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		return action.None{}, workoutGone()
	}

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to update workout")

		return action.None{}, action.Internal(api.CodeWorkoutSaveFailed, "The workout could not be saved. Try again.")
	}

	return action.None{}, nil
}

// loadWorkout finds one of the user's workouts by id.
func loadWorkout(ctx context.Context, c action.Call, id int) (database.TblUserWorkout, error) {

	var rows []database.TblUserWorkout

	if err := c.Db.LoadUserWorkouts(ctx, c.User.ID, &rows); err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to read user workouts")

		return database.TblUserWorkout{}, action.Internal(
			api.CodeWorkoutSaveFailed,
			"The workout could not be saved. Try again.",
		)
	}

	for _, row := range rows {
		if row.ID == id {
			return row, nil
		}
	}

	return database.TblUserWorkout{}, workoutGone()
}

// workoutGone answers an update of a workout that is not, or no longer, the user's.
func workoutGone() error {
	return action.Failed(
		http.StatusConflict,
		api.CodeWorkoutNoLongerExists,
		"This workout no longer exists. Reload the page and try again.",
	)
}
