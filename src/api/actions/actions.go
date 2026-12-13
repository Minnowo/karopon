// Every action the API offers, for the transports that serve them all (the MCP server) and for the
// tests that check each one is served.

package actions

import (
	"karopon/src/api/action"
	"karopon/src/api/actions/body"
	"karopon/src/api/actions/food"
	"karopon/src/api/actions/workout"
)

// All lists every action.
func All() []*action.Action {
	return []*action.Action{
		workout.ListExercises,
		workout.CreateExercise,
		workout.UpdateExercise,
		workout.DeleteExercise,
		workout.ListWorkouts,
		workout.CreateWorkout,
		workout.UpdateWorkout,
		workout.DeleteWorkout,
		workout.ListPlans,
		workout.CreatePlan,
		workout.UpdatePlan,
		workout.DeletePlan,
		workout.SetPlanPosition,
		workout.ListWorkoutRuns,
		workout.CreateWorkoutRun,
		workout.UpdateWorkoutRun,
		workout.DeleteWorkoutRun,
		workout.GetExerciseHistory,
		workout.GetExerciseStats,
		food.ListFoods,
		food.ListEvents,
		food.GetEvent,
		food.ListEventLogs,
		food.ListEventFoodLogs,
		food.ListDataSources,
		food.SearchDataSource,
		food.CreateFood,
		food.UpdateFood,
		food.DeleteFood,
		food.CreateEventLog,
		food.DeleteEventLog,
		food.UpdateEventFoodLog,
		food.GetMacroStats,
		food.GetEventLogStats,
		body.ListBodyLogs,
		body.ListBodyMetrics,
		body.CreateBodyLog,
		body.UpdateBodyLog,
		body.DeleteBodyLog,
		body.CreateBodyMetric,
		body.DeleteBodyMetric,
		body.GetBodyLogStats,
	}
}
