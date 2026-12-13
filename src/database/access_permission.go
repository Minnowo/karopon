// Permissions of personal access tokens: one for each thing the API can do, grouped by area. A
// permission is named after the action it allows, e.g. create_plan, and that name is what a
// token's scopes store, so a name must never change once it has shipped.

package database

// Permission is the name of one thing the API can do, e.g. list_workouts or delete_plan.
type Permission string

const (
	PermListFoods          Permission = "list_foods"
	PermListEvents         Permission = "list_events"
	PermGetEvent           Permission = "get_event"
	PermListEventLogs      Permission = "list_event_logs"
	PermListEventFoodLogs  Permission = "list_event_food_logs"
	PermListDataSources    Permission = "list_data_sources"
	PermSearchDataSource   Permission = "search_data_source"
	PermGetMacroStats      Permission = "get_macro_stats"
	PermGetEventLogStats   Permission = "get_event_log_stats"
	PermCreateFood         Permission = "create_food"
	PermUpdateFood         Permission = "update_food"
	PermDeleteFood         Permission = "delete_food"
	PermCreateEventLog     Permission = "create_event_log"
	PermDeleteEventLog     Permission = "delete_event_log"
	PermUpdateEventFoodLog Permission = "update_event_food_log"

	PermListBodyLogs     Permission = "list_body_logs"
	PermListBodyMetrics  Permission = "list_body_metrics"
	PermGetBodyLogStats  Permission = "get_body_log_stats"
	PermCreateBodyLog    Permission = "create_body_log"
	PermUpdateBodyLog    Permission = "update_body_log"
	PermDeleteBodyLog    Permission = "delete_body_log"
	PermCreateBodyMetric Permission = "create_body_metric"
	PermDeleteBodyMetric Permission = "delete_body_metric"

	PermListExercises      Permission = "list_exercises"
	PermGetExerciseHistory Permission = "get_exercise_history"
	PermListWorkouts       Permission = "list_workouts"
	PermListPlans          Permission = "list_plans"
	PermListWorkoutRuns    Permission = "list_workout_runs"
	PermGetExerciseStats   Permission = "get_exercise_stats"
	PermCreateExercise     Permission = "create_exercise"
	PermUpdateExercise     Permission = "update_exercise"
	PermDeleteExercise     Permission = "delete_exercise"
	PermCreateWorkout      Permission = "create_workout"
	PermUpdateWorkout      Permission = "update_workout"
	PermDeleteWorkout      Permission = "delete_workout"
	PermCreatePlan         Permission = "create_plan"
	PermUpdatePlan         Permission = "update_plan"
	PermDeletePlan         Permission = "delete_plan"
	PermSetPlanPosition    Permission = "set_plan_position"
	PermCreateWorkoutRun   Permission = "create_workout_run"
	PermUpdateWorkoutRun   Permission = "update_workout_run"
	PermDeleteWorkoutRun   Permission = "delete_workout_run"

	PermListTags              Permission = "list_tags"
	PermListTagNamespaces     Permission = "list_tag_namespaces"
	PermSearchTags            Permission = "search_tags"
	PermListTimespans         Permission = "list_timespans"
	PermListTaggedTimespans   Permission = "list_tagged_timespans"
	PermListTagColors         Permission = "list_tag_colors"
	PermListActivities        Permission = "list_activities"
	PermListReminders         Permission = "list_reminders"
	PermGetTimeStats          Permission = "get_time_stats"
	PermCreateTag             Permission = "create_tag"
	PermUpdateTag             Permission = "update_tag"
	PermDeleteTag             Permission = "delete_tag"
	PermCreateTimespan        Permission = "create_timespan"
	PermUpdateTimespan        Permission = "update_timespan"
	PermSetTimespanTags       Permission = "set_timespan_tags"
	PermDeleteTimespan        Permission = "delete_timespan"
	PermCreateActivity        Permission = "create_activity"
	PermUpdateActivity        Permission = "update_activity"
	PermDeleteActivity        Permission = "delete_activity"
	PermCreateReminder        Permission = "create_reminder"
	PermUpdateReminder        Permission = "update_reminder"
	PermSetReminderActivities Permission = "set_reminder_activities"
	PermDeleteReminder        Permission = "delete_reminder"
	PermSetTagColor           Permission = "set_tag_color"
	PermDeleteTagColor        Permission = "delete_tag_color"

	PermListGoals       Permission = "list_goals"
	PermListDashboards  Permission = "list_dashboards"
	PermCreateGoal      Permission = "create_goal"
	PermUpdateGoal      Permission = "update_goal"
	PermDeleteGoal      Permission = "delete_goal"
	PermCreateDashboard Permission = "create_dashboard"
	PermUpdateDashboard Permission = "update_dashboard"
	PermDeleteDashboard Permission = "delete_dashboard"
)

// PermissionInfo is where a permission belongs: its area, and whether it changes data. An area's
// read shorthand ("food:read") grants every permission of the area that does not change data.
type PermissionInfo struct {
	Name  Permission
	Area  AccessArea
	Write bool
}

// Permissions lists every permission, grouped by area in AccessAreas order, reads first. Scopes are
// written in this order.
var Permissions = []PermissionInfo{
	{PermListFoods, AreaFood, false},
	{PermListEvents, AreaFood, false},
	{PermGetEvent, AreaFood, false},
	{PermListEventLogs, AreaFood, false},
	{PermListEventFoodLogs, AreaFood, false},
	{PermListDataSources, AreaFood, false},
	{PermSearchDataSource, AreaFood, false},
	{PermGetMacroStats, AreaFood, false},
	{PermGetEventLogStats, AreaFood, false},
	{PermCreateFood, AreaFood, true},
	{PermUpdateFood, AreaFood, true},
	{PermDeleteFood, AreaFood, true},
	{PermCreateEventLog, AreaFood, true},
	{PermDeleteEventLog, AreaFood, true},
	{PermUpdateEventFoodLog, AreaFood, true},

	{PermListBodyLogs, AreaBody, false},
	{PermListBodyMetrics, AreaBody, false},
	{PermGetBodyLogStats, AreaBody, false},
	{PermCreateBodyLog, AreaBody, true},
	{PermUpdateBodyLog, AreaBody, true},
	{PermDeleteBodyLog, AreaBody, true},
	{PermCreateBodyMetric, AreaBody, true},
	{PermDeleteBodyMetric, AreaBody, true},

	{PermListExercises, AreaWorkout, false},
	{PermGetExerciseHistory, AreaWorkout, false},
	{PermListWorkouts, AreaWorkout, false},
	{PermListPlans, AreaWorkout, false},
	{PermListWorkoutRuns, AreaWorkout, false},
	{PermGetExerciseStats, AreaWorkout, false},
	{PermCreateExercise, AreaWorkout, true},
	{PermUpdateExercise, AreaWorkout, true},
	{PermDeleteExercise, AreaWorkout, true},
	{PermCreateWorkout, AreaWorkout, true},
	{PermUpdateWorkout, AreaWorkout, true},
	{PermDeleteWorkout, AreaWorkout, true},
	{PermCreatePlan, AreaWorkout, true},
	{PermUpdatePlan, AreaWorkout, true},
	{PermDeletePlan, AreaWorkout, true},
	{PermSetPlanPosition, AreaWorkout, true},
	{PermCreateWorkoutRun, AreaWorkout, true},
	{PermUpdateWorkoutRun, AreaWorkout, true},
	{PermDeleteWorkoutRun, AreaWorkout, true},

	{PermListTags, AreaTime, false},
	{PermListTagNamespaces, AreaTime, false},
	{PermSearchTags, AreaTime, false},
	{PermListTimespans, AreaTime, false},
	{PermListTaggedTimespans, AreaTime, false},
	{PermListTagColors, AreaTime, false},
	{PermListActivities, AreaTime, false},
	{PermListReminders, AreaTime, false},
	{PermGetTimeStats, AreaTime, false},
	{PermCreateTag, AreaTime, true},
	{PermUpdateTag, AreaTime, true},
	{PermDeleteTag, AreaTime, true},
	{PermCreateTimespan, AreaTime, true},
	{PermUpdateTimespan, AreaTime, true},
	{PermSetTimespanTags, AreaTime, true},
	{PermDeleteTimespan, AreaTime, true},
	{PermCreateActivity, AreaTime, true},
	{PermUpdateActivity, AreaTime, true},
	{PermDeleteActivity, AreaTime, true},
	{PermCreateReminder, AreaTime, true},
	{PermUpdateReminder, AreaTime, true},
	{PermSetReminderActivities, AreaTime, true},
	{PermDeleteReminder, AreaTime, true},
	{PermSetTagColor, AreaTime, true},
	{PermDeleteTagColor, AreaTime, true},

	{PermListGoals, AreaGoals, false},
	{PermListDashboards, AreaGoals, false},
	{PermCreateGoal, AreaGoals, true},
	{PermUpdateGoal, AreaGoals, true},
	{PermDeleteGoal, AreaGoals, true},
	{PermCreateDashboard, AreaGoals, true},
	{PermUpdateDashboard, AreaGoals, true},
	{PermDeleteDashboard, AreaGoals, true},
}

// LookupPermission returns the permission's area and kind, and false for a name that is not a
// permission.
func LookupPermission(p Permission) (PermissionInfo, bool) {

	for _, info := range Permissions {
		if info.Name == p {
			return info, true
		}
	}

	return PermissionInfo{}, false
}
