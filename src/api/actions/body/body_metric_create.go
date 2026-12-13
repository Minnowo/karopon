// create_body_metric: add a thing to measure, such as weight.

package body

import (
	"context"
	"errors"
	"fmt"
	"karopon/src/api"
	"karopon/src/api/action"
	"karopon/src/database"
	"strings"

	"github.com/rs/zerolog/log"
)

// CreateBodyMetricIn is a new body metric.
type CreateBodyMetricIn struct {
	Name string `json:"name"           jsonschema:"What is measured, e.g. weight."`
	Unit string `json:"unit,omitempty" jsonschema:"Its unit, e.g. kg or cm."`
}

// CreateBodyMetric adds a body metric and answers with it, id included.
var CreateBodyMetric = action.New(action.Spec{
	Name:        string(database.PermCreateBodyMetric),
	Description: "Add a thing to measure, such as weight, with its unit. A name the user already has is refused.",
}, createBodyMetric)

func createBodyMetric(ctx context.Context, c action.Call, in CreateBodyMetricIn) (database.TblUserBodyMetric, error) {

	metric := database.TblUserBodyMetric{
		UserID: c.User.ID,
		Name:   strings.TrimSpace(in.Name),
		Unit:   strings.TrimSpace(in.Unit),
	}

	if metric.Name == "" {
		return metric, action.Invalid(api.FieldProblem{
			Pointer: "#/name", Code: api.CodeBodyMetricNameRequired, Detail: "Enter a name for the body metric.",
		})
	}

	id, err := c.Db.AddUserBodyMetric(ctx, &metric)

	if errors.Is(err, database.ErrAlreadyExists) {
		return metric, action.Exists(api.FieldProblem{
			Pointer: "#/name",
			Code:    api.CodeBodyMetricAlreadyExists,
			Params:  api.Params{"name": metric.Name},
			Detail:  fmt.Sprintf("You already have a body metric called %s. Use a different name.", metric.Name),
		})
	}

	if err != nil {

		log.Error().Err(err).Str("user", c.User.Name).Msg("failed to add a body metric")

		return metric, action.Internal(api.CodeBodyMetricSaveFailed, "The body metric could not be saved. Try again.")
	}

	metric.ID = id

	return metric, nil
}
