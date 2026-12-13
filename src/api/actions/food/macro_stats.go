// get_macro_stats: calories and macros from logged events over time, for the stats charts.

package food

import (
	"context"
	"karopon/src/api/action"
	"karopon/src/api/actions/chart"
	"karopon/src/database"

	"github.com/rs/zerolog/log"
)

// MacroStatsIn is one macro chart.
type MacroStatsIn struct {
	chart.RangeIn
}

// GetMacroStats answers the points of a macro chart.
var GetMacroStats = action.New(action.Spec{
	Name: string(database.PermGetMacroStats),
	Description: "Chart data from logged events: calories, protein, carb, fibre and fat over time, grouped " +
		"and added up as asked. Calories use the user's calorie method.",
}, getMacroStats)

func getMacroStats(ctx context.Context, c action.Call, in MacroStatsIn) ([]database.MacronutrientPoint, error) {

	r, err := in.Read(c.User)
	if err != nil {
		return nil, err
	}

	out := []database.MacronutrientPoint{}

	err = c.Db.LoadUserMacrosTimeData(
		ctx, c.User.ID, r.Start, r.End, c.User.CaloricCalcMethod, r.Aggregation, r.GroupBy, r.Timezone, r.Shift, &out,
	)

	if err != nil {
		log.Warn().Err(err).Str("user", c.User.Name).Msg("failed to load macro chart")
		return nil, chart.LoadFailed()
	}

	if out == nil {
		out = []database.MacronutrientPoint{}
	}

	return out, nil
}
