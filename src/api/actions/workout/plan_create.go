// create_plan: save a new training plan.

package workout

import (
	"context"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// CreatePlanIn is a new plan.
type CreatePlanIn struct {
	Name      string          `json:"name"           jsonschema:"The plan's name, e.g. 5/3/1."`
	Note      string          `json:"note,omitempty" jsonschema:"Optional note."`
	Structure PlanStructureIn `json:"structure"      jsonschema:"The plan's weeks, workouts and progression."`
}

// CreatePlan saves a plan and answers with it, starting at week 1, workout 1.
var CreatePlan = action.New(action.Spec{
	Name: string(database.PermCreatePlan),
	Description: "Save a new training plan: saved workouts (by id from list_workouts) done in turn for a " +
		"number of weeks, with changes to their targets from a week on, training maxes and progression rules. " +
		"To add weight over time use a rule; changes set fixed targets. " +
		"Create the workouts first. Answers with the saved plan.",
}, createPlan)

func createPlan(ctx context.Context, c action.Call, in CreatePlanIn) (Plan, error) {

	row, err := buildPlan(c.User.ID, 0, in.Name, in.Note, in.Structure)
	if err != nil {
		return Plan{}, err
	}

	id, err := c.Db.AddUserPlan(ctx, &row)

	if err != nil {

		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to create a new plan")

		return Plan{}, action.Internal(api.CodePlanSaveFailed, "The plan could not be saved. Try again.")
	}

	row.ID = id
	row.Week = 1
	row.Slot = 1

	return toPlan(row), nil
}
