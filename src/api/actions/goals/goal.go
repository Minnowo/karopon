// What the goal actions take, and the checks a goal must pass. A goal is a target for a value,
// such as calories or time on a tag, over a time range, such as a day.

package goals

import (
	"errors"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"net/http"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

// GoalIn is a goal.
type GoalIn struct {
	Name            string  `json:"name"                    jsonschema:"The goal's name."`
	TargetValue     float64 `json:"target_value"            jsonschema:"The target, 0 or more."`
	TargetCol       string  `json:"target_col"              jsonschema:"CALORIES, NET_CARBS, FAT, CARBS, FIBRE, PROTEIN, BLOOD_SUGAR, BODY_METRIC or TIME."` //nolint:lll // a struct tag cannot wrap
	AggregationType string  `json:"aggregation_type"        jsonschema:"SUM, AVG, MIN or MAX over the range."`
	ValueComparison string  `json:"value_comparison"        jsonschema:"EQUAL_TO, LESS_THAN, GREATER_THAN, LESS_THAN_OR_EQUAL_TO or GREATER_THAN_OR_EQUAL_TO."` //nolint:lll // a struct tag cannot wrap
	TimeExpr        string  `json:"time_expr"               jsonschema:"The range: HOURLY, DAILY, WEEKLY, MONTHLY or YEARLY."`                                  //nolint:lll // a struct tag cannot wrap
	TargetMetric    string  `json:"target_metric,omitempty" jsonschema:"BODY_METRIC: the metric's name. TIME: a JSON array of tags as category:name."`          //nolint:lll // a struct tag cannot wrap
}

// buildGoal checks a goal and makes the row to store. Every field problem is reported at once.
func buildGoal(userID int, id int, in GoalIn) (database.TblUserGoal, error) {

	goal := database.TblUserGoal{
		ID:              id,
		UserID:          userID,
		Name:            strings.TrimSpace(in.Name),
		TargetValue:     in.TargetValue,
		TargetCol:       in.TargetCol,
		AggregationType: in.AggregationType,
		ValueComparison: in.ValueComparison,
		TimeExpr:        in.TimeExpr,
		TargetMetric:    in.TargetMetric,
	}

	var errs []api.FieldProblem

	if goal.Name == "" {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/name", Code: api.CodeGoalNameRequired, Detail: "Enter a name for the goal.",
		})
	}

	if goal.TargetValue < 0 {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/target_value", Code: api.CodeGoalTargetNegative, Detail: "The target must be 0 or more.",
		})
	}

	if !goal.Aggregation().IsValid() {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/aggregation_type",
			Code:    api.CodeGoalAggregationInvalid,
			Detail:  "Choose how values are combined.",
		})
	}

	col := goal.TargetColumn()

	switch {
	case !col.IsValid():
		errs = append(errs, api.FieldProblem{
			Pointer: "#/target_col", Code: api.CodeGoalTargetColInvalid, Detail: "Choose what the goal tracks.",
		})
	case col == database.TargetColumnBodyMetric && goal.TargetMetric == "":
		errs = append(errs, api.FieldProblem{
			Pointer: "#/target_metric", Code: api.CodeGoalMetricRequired, Detail: "Choose a body metric.",
		})
	case col == database.TargetColumnTime && goal.TargetMetric == "":
		errs = append(errs, api.FieldProblem{
			Pointer: "#/target_metric", Code: api.CodeGoalTagRequired, Detail: "Choose at least one tag.",
		})
	}

	if !goal.Comparison().IsValid() {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/value_comparison",
			Code:    api.CodeGoalComparisonInvalid,
			Detail:  "Choose how the target is compared.",
		})
	}

	if _, _, err := goal.TimeRange(time.Now(), 0); err != nil {
		errs = append(errs, api.FieldProblem{
			Pointer: "#/time_expr", Code: api.CodeGoalTimeRangeInvalid, Detail: "Choose a time range.",
		})
	}

	if len(errs) > 0 {
		return goal, action.Invalid(errs...)
	}

	return goal, nil
}

// goalNotFound answers a goal id that cannot be one of the user's.
func goalNotFound() error {
	return action.Failed(
		http.StatusBadRequest,
		api.CodeGoalNotFound,
		"This goal could not be found. Reload the page and try again.",
	)
}

// goalSaveError answers a failed save: a name the user already has, or a failure.
func goalSaveError(c action.Call, goal database.TblUserGoal, err error) error {

	if errors.Is(err, database.ErrAlreadyExists) {
		return action.Exists(api.FieldProblem{
			Pointer: "#/name",
			Code:    api.CodeGoalAlreadyExists,
			Params:  api.Params{"name": goal.Name},
			Detail:  fmt.Sprintf("You already have a goal called %s. Use a different name.", goal.Name),
		})
	}

	log.Error().Err(err).Str("user", c.User.Name).Msg("failed to save a goal")

	return action.Internal(api.CodeGoalSaveFailed, "The goal could not be saved. Try again.")
}
