// update_goal: change a goal.

package goals

import (
	"context"
	"errors"
	"karopon/src/api/action"
	"karopon/src/database"
)

// UpdateGoalIn is a goal's new values.
type UpdateGoalIn struct {
	GoalIn

	ID int `json:"id" jsonschema:"The goal's id, from list_goals."`
}

// UpdateGoal replaces a goal and answers with it.
var UpdateGoal = action.New(action.Spec{
	Name:        string(database.PermUpdateGoal),
	Description: "Replace a goal's name, target, what it tracks and its range.",
}, updateGoal)

func updateGoal(ctx context.Context, c action.Call, in UpdateGoalIn) (database.TblUserGoal, error) {

	if in.ID <= 0 {
		return database.TblUserGoal{}, goalNotFound()
	}

	goal, err := buildGoal(c.User.ID, in.ID, in.GoalIn)
	if err != nil {
		return goal, err
	}

	err = c.Db.UpdateUserGoal(ctx, &goal)

	if errors.Is(err, database.ErrUserDoesNotHaveThisID) {
		return goal, goalNotFound()
	}

	if err != nil {
		return goal, goalSaveError(c, goal, err)
	}

	return goal, nil
}
