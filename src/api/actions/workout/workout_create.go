// create_workout: save a new workout.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// CreateWorkoutIn is a new workout.
type CreateWorkoutIn struct {
	Name      string      `json:"name"           jsonschema:"The workout's name, e.g. Leg day."`
	Note      string      `json:"note,omitempty" jsonschema:"Optional note."`
	Structure StructureIn `json:"structure"      jsonschema:"The workout's sets and steps."`
}

// CreateWorkout saves a workout and answers with it, id included.
var CreateWorkout = action.New(action.Spec{
	Name: string(database.PermCreateWorkout),
	Description: "Save a new workout: sets of steps, each an exercise id from list_exercises and a target. " +
		"Sets of reps are rounds: 3x5 bench is one set with rounds 3. " +
		"Create missing exercises first with create_exercise. Answers with the saved workout.",
}, createWorkout)

func createWorkout(ctx context.Context, c action.Call, in CreateWorkoutIn) (Workout, error) {

	row, err := buildWorkout(c.User.ID, 0, in.Name, in.Note, in.Structure, database.DefaultCues())
	if err != nil {
		return Workout{}, err
	}

	id, err := c.Db.AddUserWorkout(ctx, &row)

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to create a new workout")

		return Workout{}, action.Internal(api.CodeWorkoutSaveFailed, "The workout could not be saved. Try again.")
	}

	row.ID = id

	return toWorkout(row), nil
}
