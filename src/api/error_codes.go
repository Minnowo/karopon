// Stable error codes sent as "code" in problem details (see problem.go and docs/api-errors.md).
// The web UI shows its own text for each code, in the user's language, and falls back to the
// English "detail". Every code here has a message of the same name in src/ui/src/i18n/en.ts;
// docs/api-error-codes.md lists them and is generated from that file (a check keeps the three
// in step). A code names one situation: reuse it only for the same meaning, and never change
// or reuse a shipped code's value for something else.

package api

// ErrorCode is the "code" member of a problem or field problem. Values start with "api_err_".
type ErrorCode string

// Params are the values a code's message refers to by name, such as {"max": 20}, sent as
// "params". Values are strings or numbers.
type Params map[string]any

// Codes used by the problem helpers in problem.go and the middleware.
const (
	// CodeValidation is a validation problem as a whole; its field problems carry their own codes.
	CodeValidation ErrorCode = "api_err_validation"
	// CodeNotLoggedIn is a request without a valid session.
	CodeNotLoggedIn ErrorCode = "api_err_not_logged_in"
	// CodeUnreadable is a request body that could not be decoded.
	CodeUnreadable ErrorCode = "api_err_unreadable"
	// CodeRateLimited is a client sending too many requests.
	CodeRateLimited ErrorCode = "api_err_rate_limited"
	// CodeInternal is an unexpected server failure, such as a recovered panic.
	CodeInternal ErrorCode = "api_err_internal"
	// CodeTokenScope is a request made with an access token whose scopes do not cover the route.
	CodeTokenScope ErrorCode = "api_err_token_scope" //nolint:gosec // G101: an error code, not a credential
)

// Logging in.
const (
	// CodeLoginUnreadable is a login form that could not be read.
	CodeLoginUnreadable ErrorCode = "api_err_login_unreadable"
	// CodeLoginMissing is a login without a user name or password.
	CodeLoginMissing ErrorCode = "api_err_login_missing"
	// CodeLoginUsernameTooLong is a user name over the limit. Params: max.
	CodeLoginUsernameTooLong ErrorCode = "api_err_login_username_too_long"
	// CodeLoginIncorrect is a wrong user name or password.
	CodeLoginIncorrect ErrorCode = "api_err_login_incorrect"
	// CodeLoginFailed is a login the server could not complete.
	CodeLoginFailed ErrorCode = "api_err_login_failed"
)

// Password length codes; gosec mistakes their names for credentials.
//
//nolint:gosec // error codes, not credentials
const (
	// CodeLoginPasswordTooShort is a password under the limit. Params: min.
	CodeLoginPasswordTooShort ErrorCode = "api_err_login_password_too_short"
	// CodeLoginPasswordTooLong is a password over the limit. Params: max.
	CodeLoginPasswordTooLong ErrorCode = "api_err_login_password_too_long"
)

// Foods.
const (
	// CodeFoodsLoadFailed is a failure to load the user's foods.
	CodeFoodsLoadFailed ErrorCode = "api_err_foods_load_failed"
	// CodeFoodNotFound is a food id that is not the user's.
	CodeFoodNotFound ErrorCode = "api_err_food_not_found"
	// CodeFoodNameRequired is a food without a name.
	CodeFoodNameRequired ErrorCode = "api_err_food_name_required"
	// CodeFoodUnitRequired is a food without a unit.
	CodeFoodUnitRequired ErrorCode = "api_err_food_unit_required"
	// CodeFoodPortionNotPositive is a food portion of 0 or less.
	CodeFoodPortionNotPositive ErrorCode = "api_err_food_portion_not_positive"
	// CodeFoodAlreadyExists is a food name and unit the user already has. Params: name, unit.
	CodeFoodAlreadyExists ErrorCode = "api_err_food_already_exists"
	// CodeFoodSaveFailed is a failure to save a food.
	CodeFoodSaveFailed ErrorCode = "api_err_food_save_failed"
	// CodeFoodDeleteFailed is a failure to delete a food.
	CodeFoodDeleteFailed ErrorCode = "api_err_food_delete_failed"
)

// User settings.
const (
	// CodeSettingsUnreadable is a settings blob the app did not write or that is too large. A stale page.
	CodeSettingsUnreadable ErrorCode = "api_err_settings_unreadable"
	// CodeSettingsSaveFailed is a failure to save the user's settings.
	CodeSettingsSaveFailed ErrorCode = "api_err_settings_save_failed"
	// CodeSettingsTargetBloodSugarRange is a target blood sugar outside its range. Params: max.
	CodeSettingsTargetBloodSugarRange ErrorCode = "api_err_settings_target_blood_sugar_range"
	// CodeSettingsInsulinSensitivityRange is an insulin sensitivity factor outside its range. Params: max.
	CodeSettingsInsulinSensitivityRange ErrorCode = "api_err_settings_insulin_sensitivity_range"
	// CodeSettingsEventLogTrailingRowsRange is a trailing row count outside its range. Params: max.
	CodeSettingsEventLogTrailingRowsRange ErrorCode = "api_err_settings_event_log_trailing_rows_range"
	// CodeSettingsEventHistoryFetchLimitRange is an event fetch limit outside its range. Params: max.
	CodeSettingsEventHistoryFetchLimitRange ErrorCode = "api_err_settings_event_history_fetch_limit_range"
	// CodeSettingsTimespanHistoryFetchLimitRange is a timer fetch limit outside its range. Params: max.
	CodeSettingsTimespanHistoryFetchLimitRange ErrorCode = "api_err_settings_timespan_history_fetch_limit_range"
	// CodeSettingsSessionExpireRange is a session length outside its range. Params: min, max, both in hours.
	CodeSettingsSessionExpireRange ErrorCode = "api_err_settings_session_expire_range"
	// CodeSettingsDayTimeOffsetRange is a day start offset outside its range.
	CodeSettingsDayTimeOffsetRange ErrorCode = "api_err_settings_day_time_offset_range"
	// CodeUserNameRequired is a user name that is empty after trimming.
	CodeUserNameRequired ErrorCode = "api_err_user_name_required"
	// CodeUserNameTooLong is a user name over the limit. Params: max.
	CodeUserNameTooLong ErrorCode = "api_err_user_name_too_long"
	// CodeUserNameTaken is a user name another user already has.
	CodeUserNameTaken ErrorCode = "api_err_user_name_taken"
	// CodeUserCustomCSSTooLarge is custom CSS over the limit. Params: max_kb.
	CodeUserCustomCSSTooLarge ErrorCode = "api_err_user_custom_css_too_large"
	// CodeUserLanguageUnknown is a language that is not in the UI language list.
	CodeUserLanguageUnknown ErrorCode = "api_err_user_language_unknown"
	// CodeUserUnitUnknown is a preferred weight or distance unit that is not in the unit list.
	CodeUserUnitUnknown ErrorCode = "api_err_user_unit_unknown"
)

// Password codes; gosec mistakes their names for credentials.
//
//nolint:gosec // error codes, not credentials
const (
	// CodeUserPasswordTooLong is a new password over the byte limit. Params: max.
	CodeUserPasswordTooLong ErrorCode = "api_err_user_password_too_long"
	// CodeUserPasswordTooShort is a new password under the length limit. Params: min.
	CodeUserPasswordTooShort ErrorCode = "api_err_user_password_too_short"
	// CodeUserPasswordChangeFailed is a failure to hash or store a new password.
	CodeUserPasswordChangeFailed ErrorCode = "api_err_user_password_change_failed"
)

// Sessions.
const (
	// CodeSessionNotFound is a session id that is not one of the user's sessions.
	CodeSessionNotFound ErrorCode = "api_err_session_not_found"
	// CodeSessionLoadFailed is a failure to load the user's sessions.
	CodeSessionLoadFailed ErrorCode = "api_err_session_load_failed"
	// CodeSessionLogoutFailed is a failure to log out a session.
	CodeSessionLogoutFailed ErrorCode = "api_err_session_logout_failed"
	// CodeSessionRenameFailed is a failure to rename a session.
	CodeSessionRenameFailed ErrorCode = "api_err_session_rename_failed"
	// CodeSessionNameRequired is a session renamed to an empty name.
	CodeSessionNameRequired ErrorCode = "api_err_session_name_required"
)

// Data sources.
const (
	// CodeDataSourceLoadFailed is a failure to load the food data sources.
	CodeDataSourceLoadFailed ErrorCode = "api_err_data_source_load_failed"
	// CodeDataSourceRequestUnreadable is a data source request whose id is missing or not a number.
	CodeDataSourceRequestUnreadable ErrorCode = "api_err_data_source_request_unreadable"
	// CodeDataSourceQueryRequired is a food search without a query.
	CodeDataSourceQueryRequired ErrorCode = "api_err_data_source_query_required"
	// CodeDataSourceQueryLength is a food search query outside 1 to 255 characters.
	CodeDataSourceQueryLength ErrorCode = "api_err_data_source_query_length"
	// CodeDataSourceSearchFailed is a failure to search a data source.
	CodeDataSourceSearchFailed ErrorCode = "api_err_data_source_search_failed"
)

// Dashboards (views on the stats page).
const (
	// CodeDashboardLoadFailed is a failure to load the user's dashboards.
	CodeDashboardLoadFailed ErrorCode = "api_err_dashboard_load_failed"
	// CodeDashboardSaveFailed is a failure to create or update a dashboard.
	CodeDashboardSaveFailed ErrorCode = "api_err_dashboard_save_failed"
	// CodeDashboardDeleteFailed is a failure to delete a dashboard.
	CodeDashboardDeleteFailed ErrorCode = "api_err_dashboard_delete_failed"
	// CodeDashboardNameRequired is a dashboard saved without a name.
	CodeDashboardNameRequired ErrorCode = "api_err_dashboard_name_required"
	// CodeDashboardNotFound is a dashboard id that cannot be one of the user's.
	CodeDashboardNotFound ErrorCode = "api_err_dashboard_not_found"
)

// Charts on the stats page, shared by the stats handlers.
const (
	// CodeChartSettingsInvalid is a chart whose group, aggregation or measure is not valid.
	CodeChartSettingsInvalid ErrorCode = "api_err_chart_settings_invalid"
	// CodeChartStartInvalid is a chart start time that cannot be parsed.
	CodeChartStartInvalid ErrorCode = "api_err_chart_start_invalid"
	// CodeChartEndInvalid is a chart end time that cannot be parsed.
	CodeChartEndInvalid ErrorCode = "api_err_chart_end_invalid"
	// CodeChartLoadFailed is a failure to load the data for a chart.
	CodeChartLoadFailed ErrorCode = "api_err_chart_load_failed"
)

// Event logs.
const (
	// CodeEventNotFound is an event id that is not the user's, or is missing.
	CodeEventNotFound ErrorCode = "api_err_event_not_found"
	// CodeEventNameRequired is an event log saved without an event name.
	CodeEventNameRequired ErrorCode = "api_err_event_name_required"
	// CodeEventFoodNameRequired is an event log food row without a name.
	CodeEventFoodNameRequired ErrorCode = "api_err_event_food_name_required"
	// CodeEventFoodNotSaved is an event log food row that names no saved food.
	CodeEventFoodNotSaved ErrorCode = "api_err_event_food_not_saved"
	// CodeEventFoodPortionNegative is an event log food row with a negative amount.
	CodeEventFoodPortionNegative ErrorCode = "api_err_event_food_portion_negative"
	// CodeEventSaveFailed is a failure to save an event log.
	CodeEventSaveFailed ErrorCode = "api_err_event_save_failed"
	// CodeEventSavedLoadFailed is an event log saved but not readable back.
	CodeEventSavedLoadFailed ErrorCode = "api_err_event_saved_load_failed"
	// CodeEventDeleteFailed is a failure to delete an event log.
	CodeEventDeleteFailed ErrorCode = "api_err_event_delete_failed"
	// CodeEventLoadFailed is a failure to load one event.
	CodeEventLoadFailed ErrorCode = "api_err_event_load_failed"
	// CodeEventRequestUnreadable is a request for one event whose id is missing or not a number.
	CodeEventRequestUnreadable ErrorCode = "api_err_event_request_unreadable"
	// CodeEventsLoadFailed is a failure to load the user's events.
	CodeEventsLoadFailed ErrorCode = "api_err_events_load_failed"
	// CodeEventsRequestUnreadable is a request for events whose paging values cannot be read.
	CodeEventsRequestUnreadable ErrorCode = "api_err_events_request_unreadable"
)

// Body logs.
const (
	// CodeBodyLogNotFound is a body log id that is not the user's, or is missing.
	CodeBodyLogNotFound ErrorCode = "api_err_bodylog_not_found"
	// CodeBodyLogMetricsRequired is a body log with no values.
	CodeBodyLogMetricsRequired ErrorCode = "api_err_bodylog_metrics_required"
	// CodeBodyLogMetricMissing is a body log that names a body metric which was deleted.
	CodeBodyLogMetricMissing ErrorCode = "api_err_bodylog_metric_missing"
	// CodeBodyLogSaveFailed is a failure to save a body log.
	CodeBodyLogSaveFailed ErrorCode = "api_err_bodylog_save_failed"
	// CodeBodyLogDeleteFailed is a failure to delete a body log.
	CodeBodyLogDeleteFailed ErrorCode = "api_err_bodylog_delete_failed"
	// CodeBodyLogsLoadFailed is a failure to load the user's body logs.
	CodeBodyLogsLoadFailed ErrorCode = "api_err_bodylogs_load_failed"
)

// Body metrics.
const (
	// CodeBodyMetricNotFound is a body metric id that is not the user's, or is missing.
	CodeBodyMetricNotFound ErrorCode = "api_err_body_metric_not_found"
	// CodeBodyMetricNameRequired is a body metric saved without a name.
	CodeBodyMetricNameRequired ErrorCode = "api_err_body_metric_name_required"
	// CodeBodyMetricAlreadyExists is a body metric name the user already has. Params: name.
	CodeBodyMetricAlreadyExists ErrorCode = "api_err_body_metric_already_exists"
	// CodeBodyMetricSaveFailed is a failure to save a body metric.
	CodeBodyMetricSaveFailed ErrorCode = "api_err_body_metric_save_failed"
	// CodeBodyMetricDeleteFailed is a failure to delete a body metric.
	CodeBodyMetricDeleteFailed ErrorCode = "api_err_body_metric_delete_failed"
	// CodeBodyMetricsLoadFailed is a failure to load the user's body metrics.
	CodeBodyMetricsLoadFailed ErrorCode = "api_err_body_metrics_load_failed"
)

// Goals.
const (
	// CodeGoalNotFound is a goal id that is not the user's, or is missing.
	CodeGoalNotFound ErrorCode = "api_err_goal_not_found"
	// CodeGoalNameRequired is a goal saved without a name.
	CodeGoalNameRequired ErrorCode = "api_err_goal_name_required"
	// CodeGoalTargetNegative is a goal target below 0.
	CodeGoalTargetNegative ErrorCode = "api_err_goal_target_negative"
	// CodeGoalAggregationInvalid is a goal with no valid way to combine values.
	CodeGoalAggregationInvalid ErrorCode = "api_err_goal_aggregation_invalid"
	// CodeGoalTargetColInvalid is a goal with no valid thing to track.
	CodeGoalTargetColInvalid ErrorCode = "api_err_goal_target_col_invalid"
	// CodeGoalMetricRequired is a goal that tracks body metrics but names none.
	CodeGoalMetricRequired ErrorCode = "api_err_goal_metric_required"
	// CodeGoalTagRequired is a goal that tracks time but names no tag.
	CodeGoalTagRequired ErrorCode = "api_err_goal_tag_required"
	// CodeGoalComparisonInvalid is a goal with no valid comparison to its target.
	CodeGoalComparisonInvalid ErrorCode = "api_err_goal_comparison_invalid"
	// CodeGoalTimeRangeInvalid is a goal with no valid time range.
	CodeGoalTimeRangeInvalid ErrorCode = "api_err_goal_time_range_invalid"
	// CodeGoalAlreadyExists is a goal name the user already has. Params: name.
	CodeGoalAlreadyExists ErrorCode = "api_err_goal_already_exists"
	// CodeGoalSaveFailed is a failure to save a goal.
	CodeGoalSaveFailed ErrorCode = "api_err_goal_save_failed"
	// CodeGoalDeleteFailed is a failure to delete a goal.
	CodeGoalDeleteFailed ErrorCode = "api_err_goal_delete_failed"
	// CodeGoalsLoadFailed is a failure to load the user's goals.
	CodeGoalsLoadFailed ErrorCode = "api_err_goals_load_failed"
)

// Tags.
const (
	// CodeTagRequestUnreadable is a tag request whose namespace or name is missing.
	CodeTagRequestUnreadable ErrorCode = "api_err_tag_request_unreadable"
	// CodeTagNotFound is a rename whose current tag is missing from the request.
	CodeTagNotFound ErrorCode = "api_err_tag_not_found"
	// CodeTagNamespaceRequired is a tag saved without a namespace.
	CodeTagNamespaceRequired ErrorCode = "api_err_tag_namespace_required"
	// CodeTagNameRequired is a tag saved without a name.
	CodeTagNameRequired ErrorCode = "api_err_tag_name_required"
	// CodeTagPartTooLong is a tag namespace or name over the limit. Params: max.
	CodeTagPartTooLong ErrorCode = "api_err_tag_part_too_long"
	// CodeTagRenameUnchanged is a rename that changes neither the namespace nor the name.
	CodeTagRenameUnchanged ErrorCode = "api_err_tag_rename_unchanged"
	// CodeTagAlreadyExists is a tag the user already has. Params: namespace, name.
	CodeTagAlreadyExists ErrorCode = "api_err_tag_already_exists"
	// CodeTagRenameAlreadyExists is a rename onto a tag the user already has. Params: namespace, name.
	CodeTagRenameAlreadyExists ErrorCode = "api_err_tag_rename_already_exists"
	// CodeTagSaveFailed is a failure to save a tag.
	CodeTagSaveFailed ErrorCode = "api_err_tag_save_failed"
	// CodeTagDeleteFailed is a failure to delete a tag.
	CodeTagDeleteFailed ErrorCode = "api_err_tag_delete_failed"
	// CodeTagSearchTooLong is a tag search over the length limit. Params: max.
	CodeTagSearchTooLong ErrorCode = "api_err_tag_search_too_long"
	// CodeTagSearchFailed is a failure to search the user's tags.
	CodeTagSearchFailed ErrorCode = "api_err_tag_search_failed"
	// CodeTagsLoadFailed is a failure to load the user's tags or namespaces.
	CodeTagsLoadFailed ErrorCode = "api_err_tags_load_failed"
)

// Tag colors.
const (
	// CodeTagColorRequestUnreadable is a tag color request whose namespace is missing.
	CodeTagColorRequestUnreadable ErrorCode = "api_err_tag_color_request_unreadable"
	// CodeTagColorInvalid is a color that is neither a hex color nor a theme color.
	CodeTagColorInvalid ErrorCode = "api_err_tag_color_invalid"
	// CodeTagColorSaveFailed is a failure to save a tag color.
	CodeTagColorSaveFailed ErrorCode = "api_err_tag_color_save_failed"
	// CodeTagColorDeleteFailed is a failure to remove a tag color.
	CodeTagColorDeleteFailed ErrorCode = "api_err_tag_color_delete_failed"
	// CodeTagColorsLoadFailed is a failure to load the user's tag colors.
	CodeTagColorsLoadFailed ErrorCode = "api_err_tag_colors_load_failed"
)

// Timers (timespans; the UI calls them timers).
const (
	// CodeTimerNotFound is a timer request without a valid id.
	CodeTimerNotFound ErrorCode = "api_err_timer_not_found"
	// CodeTimerStopBeforeStart is a timer whose stop time is before its start time.
	CodeTimerStopBeforeStart ErrorCode = "api_err_timer_stop_before_start"
	// CodeTimerSaveFailed is a failure to save a timer.
	CodeTimerSaveFailed ErrorCode = "api_err_timer_save_failed"
	// CodeTimerDeleteFailed is a failure to delete a timer.
	CodeTimerDeleteFailed ErrorCode = "api_err_timer_delete_failed"
	// CodeTimerTagsSaveFailed is a failure to save the tags of a timer.
	CodeTimerTagsSaveFailed ErrorCode = "api_err_timer_tags_save_failed"
	// CodeTimersRequestUnreadable is a request for timers whose paging values cannot be read.
	CodeTimersRequestUnreadable ErrorCode = "api_err_timers_request_unreadable"
	// CodeTimersLoadFailed is a failure to load the user's timers.
	CodeTimersLoadFailed ErrorCode = "api_err_timers_load_failed"
)

// Activities.
const (
	// CodeActivityNotFound is an activity request without a valid id.
	CodeActivityNotFound ErrorCode = "api_err_activity_not_found"
	// CodeActivityDeleteFailed is a failure to delete an activity.
	CodeActivityDeleteFailed ErrorCode = "api_err_activity_delete_failed"
	// CodeActivitySaveFailed is a failure to save an activity.
	CodeActivitySaveFailed ErrorCode = "api_err_activity_save_failed"
	// CodeActivityNameRequired is an activity without a name.
	CodeActivityNameRequired ErrorCode = "api_err_activity_name_required"
	// CodeActivityNameTooLong is an activity name over the length limit. Params: max.
	CodeActivityNameTooLong ErrorCode = "api_err_activity_name_too_long"
	// CodeActivityTagRequired is an activity without a tag namespace or tag name.
	CodeActivityTagRequired ErrorCode = "api_err_activity_tag_required"
	// CodeActivityTagTooLong is a tag part over the length limit. Params: max.
	CodeActivityTagTooLong ErrorCode = "api_err_activity_tag_too_long"
	// CodeActivityDurationNotPositive is an activity duration of 0 or less.
	CodeActivityDurationNotPositive ErrorCode = "api_err_activity_duration_not_positive"
	// CodeActivitiesLoadFailed is a failure to load the user's activities.
	CodeActivitiesLoadFailed ErrorCode = "api_err_activities_load_failed"
)

// Reminders.
const (
	// CodeReminderNotFound is a reminder request without a valid id.
	CodeReminderNotFound ErrorCode = "api_err_reminder_not_found"
	// CodeReminderUnreadable is a reminder whose stored settings cannot be read.
	CodeReminderUnreadable ErrorCode = "api_err_reminder_unreadable"
	// CodeReminderSaveFailed is a failure to save a reminder.
	CodeReminderSaveFailed ErrorCode = "api_err_reminder_save_failed"
	// CodeReminderDeleteFailed is a failure to delete a reminder.
	CodeReminderDeleteFailed ErrorCode = "api_err_reminder_delete_failed"
	// CodeReminderActivitiesSaveFailed is a failure to save the activities of a reminder.
	CodeReminderActivitiesSaveFailed ErrorCode = "api_err_reminder_activities_save_failed"
	// CodeReminderNameRequired is a new reminder without a name.
	CodeReminderNameRequired ErrorCode = "api_err_reminder_name_required"
	// CodeReminderNameTooLong is a reminder name over the length limit. Params: max.
	CodeReminderNameTooLong ErrorCode = "api_err_reminder_name_too_long"
	// CodeReminderIntervalNotPositive is a reminder interval of 0 or less.
	CodeReminderIntervalNotPositive ErrorCode = "api_err_reminder_interval_not_positive"
	// CodeReminderSoundInvalid is a reminder sound that is not in the list of sounds.
	CodeReminderSoundInvalid ErrorCode = "api_err_reminder_sound_invalid"
	// CodeReminderActivityModeInvalid is a reminder activity mode that is neither random nor all.
	CodeReminderActivityModeInvalid ErrorCode = "api_err_reminder_activity_mode_invalid"
	// CodeReminderAlarmModeInvalid is a reminder alarm mode that is neither reminder nor alarm.
	CodeReminderAlarmModeInvalid ErrorCode = "api_err_reminder_alarm_mode_invalid"
	// CodeRemindersLoadFailed is a failure to load the user's reminders.
	CodeRemindersLoadFailed ErrorCode = "api_err_reminders_load_failed"
)

// Exercises.
const (
	// CodeExerciseNameRequired is an exercise without a name.
	CodeExerciseNameRequired ErrorCode = "api_err_exercise_name_required"
	// CodeExerciseNotFound is an exercise request without a valid id.
	CodeExerciseNotFound ErrorCode = "api_err_exercise_not_found"
	// CodeExerciseDeleteFailed is a failure to delete an exercise.
	CodeExerciseDeleteFailed ErrorCode = "api_err_exercise_delete_failed"
	// CodeExerciseSaveFailed is a failure to save an exercise.
	CodeExerciseSaveFailed ErrorCode = "api_err_exercise_save_failed"
	// CodeExerciseNoLongerExists is an exercise update for an exercise that has been removed.
	CodeExerciseNoLongerExists ErrorCode = "api_err_exercise_no_longer_exists"
	// CodeExercisesLoadFailed is a failure to load the user's exercises.
	CodeExercisesLoadFailed ErrorCode = "api_err_exercises_load_failed"
	// CodeExerciseHistoryLoadFailed is a failure to load the workout logs of one exercise.
	CodeExerciseHistoryLoadFailed ErrorCode = "api_err_exercise_history_load_failed"
	// CodeExerciseHistoryRequestUnreadable is an exercise history request with a bad n.
	CodeExerciseHistoryRequestUnreadable ErrorCode = "api_err_exercise_history_request_unreadable"
)

// Workouts.
const (
	// CodeWorkoutNameRequired is a workout without a name.
	CodeWorkoutNameRequired ErrorCode = "api_err_workout_name_required"
	// CodeWorkoutNotFound is a workout request without a valid id.
	CodeWorkoutNotFound ErrorCode = "api_err_workout_not_found"
	// CodeWorkoutDeleteFailed is a failure to delete a workout.
	CodeWorkoutDeleteFailed ErrorCode = "api_err_workout_delete_failed"
	// CodeWorkoutSaveFailed is a failure to save a workout.
	CodeWorkoutSaveFailed ErrorCode = "api_err_workout_save_failed"
	// CodeWorkoutNoLongerExists is a workout update for a workout that has been removed.
	CodeWorkoutNoLongerExists ErrorCode = "api_err_workout_no_longer_exists"
	// CodeWorkoutsLoadFailed is a failure to load the user's workouts.
	CodeWorkoutsLoadFailed ErrorCode = "api_err_workouts_load_failed"
	// CodeWorkoutUnreadable is a workout structure a builder could not have sent: a step without a
	// known kind, a unit its kind cannot use, or a negative number.
	CodeWorkoutUnreadable ErrorCode = "api_err_workout_unreadable"
	// CodeWorkoutTooLarge is a workout structure over the size limit.
	CodeWorkoutTooLarge ErrorCode = "api_err_workout_too_large"
	// CodeWorkoutEmpty is a workout with no sets.
	CodeWorkoutEmpty ErrorCode = "api_err_workout_empty"
	// CodeWorkoutSetEmpty is a workout set with no steps. Params: set.
	CodeWorkoutSetEmpty ErrorCode = "api_err_workout_set_empty"
)

// Plans.
const (
	// CodePlanNameRequired is a plan without a name.
	CodePlanNameRequired ErrorCode = "api_err_plan_name_required"
	// CodePlanNotFound is a plan request without a valid id.
	CodePlanNotFound ErrorCode = "api_err_plan_not_found"
	// CodePlanDeleteFailed is a failure to delete a plan.
	CodePlanDeleteFailed ErrorCode = "api_err_plan_delete_failed"
	// CodePlanSaveFailed is a failure to save a plan or move it to another workout.
	CodePlanSaveFailed ErrorCode = "api_err_plan_save_failed"
	// CodePlanNoLongerExists is a plan update for a plan that has been removed.
	CodePlanNoLongerExists ErrorCode = "api_err_plan_no_longer_exists"
	// CodePlansLoadFailed is a failure to load the user's plans.
	CodePlansLoadFailed ErrorCode = "api_err_plans_load_failed"
	// CodePlanUnreadable is a plan structure or position the plan builder made that cannot be read.
	CodePlanUnreadable ErrorCode = "api_err_plan_unreadable"
	// CodePlanTooLarge is a plan structure over the size limit.
	CodePlanTooLarge ErrorCode = "api_err_plan_too_large"
	// CodePlanEmpty is a plan with no workouts.
	CodePlanEmpty ErrorCode = "api_err_plan_empty"
)

// Workout logs.
const (
	// CodeWorkoutLogNoSteps is a workout log with no steps.
	CodeWorkoutLogNoSteps ErrorCode = "api_err_workout_log_no_steps"
	// CodeWorkoutLogUnreadable is a workout log or workout structure the runner produced that cannot be read.
	CodeWorkoutLogUnreadable ErrorCode = "api_err_workout_log_unreadable"
	// CodeWorkoutLogNotFound is a workout log request without a valid id.
	CodeWorkoutLogNotFound ErrorCode = "api_err_workout_log_not_found"
	// CodeWorkoutLogDeleteFailed is a failure to delete a workout log.
	CodeWorkoutLogDeleteFailed ErrorCode = "api_err_workout_log_delete_failed"
	// CodeWorkoutLogSaveFailed is a failure to save a workout log.
	CodeWorkoutLogSaveFailed ErrorCode = "api_err_workout_log_save_failed"
	// CodeWorkoutLogNoLongerExists is a workout log update for a log that has been removed.
	CodeWorkoutLogNoLongerExists ErrorCode = "api_err_workout_log_no_longer_exists"
	// CodeWorkoutLogSavedNotLoaded is a workout log that was saved but could not be read back.
	CodeWorkoutLogSavedNotLoaded ErrorCode = "api_err_workout_log_saved_not_loaded"
	// CodeWorkoutLogsLoadFailed is a failure to load the user's workout history.
	CodeWorkoutLogsLoadFailed ErrorCode = "api_err_workout_logs_load_failed"
	// CodeWorkoutLogsRequestUnreadable is a request for workout logs whose paging values cannot be read.
	CodeWorkoutLogsRequestUnreadable ErrorCode = "api_err_workout_logs_request_unreadable"
)

// Personal access tokens. The names say "token" but the values are error codes.
//
//nolint:gosec // G101: error codes, not credentials
const (
	// CodeAccessTokenNameRequired is an access token without a name.
	CodeAccessTokenNameRequired ErrorCode = "api_err_access_token_name_required"
	// CodeAccessTokenNameTooLong is an access token name over the limit. Params: max.
	CodeAccessTokenNameTooLong ErrorCode = "api_err_access_token_name_too_long"
	// CodeAccessTokenScopesInvalid is a scopes string that does not parse.
	CodeAccessTokenScopesInvalid ErrorCode = "api_err_access_token_scopes_invalid"
	// CodeAccessTokenScopesEmpty is an access token given nothing it may do.
	CodeAccessTokenScopesEmpty ErrorCode = "api_err_access_token_scopes_empty"
	// CodeAccessTokenExpiresPast is an expiry that has already passed.
	CodeAccessTokenExpiresPast ErrorCode = "api_err_access_token_expires_past"
	// CodeAccessTokenSaveFailed is a failure to make an access token.
	CodeAccessTokenSaveFailed ErrorCode = "api_err_access_token_save_failed"
	// CodeAccessTokensLoadFailed is a failure to load the user's access tokens.
	CodeAccessTokensLoadFailed ErrorCode = "api_err_access_tokens_load_failed"
	// CodeAccessTokenDeleteFailed is a failure to delete an access token.
	CodeAccessTokenDeleteFailed ErrorCode = "api_err_access_token_delete_failed"
	// CodeAccessTokenNotFound is a token id that is not one of the user's tokens.
	CodeAccessTokenNotFound ErrorCode = "api_err_access_token_not_found"
	// CodeAccessTokenUpdateFailed is a failure to save changes to an access token.
	CodeAccessTokenUpdateFailed ErrorCode = "api_err_access_token_update_failed"
)
