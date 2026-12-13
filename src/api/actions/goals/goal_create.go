// create_goal: add a goal.

package goals

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/database"
)

// CreateGoal adds a goal and answers with it.
var CreateGoal = action.New(action.Spec{
	Name:        string(database.PermCreateGoal),
	Description: "Add a goal: a target for a value over a time range. A name the user already has is refused.",
}, createGoal)

func createGoal(ctx context.Context, c action.Call, in GoalIn) (database.TblUserGoal, error) {

	goal, err := buildGoal(c.User.ID, 0, in)
	if err != nil {
		return goal, err
	}

	id, err := c.Db.AddUserGoal(ctx, &goal)
	if err != nil {
		return goal, goalSaveError(c, goal, err)
	}

	goal.ID = id

	return goal, nil
}
