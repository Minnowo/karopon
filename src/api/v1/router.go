package v1

import (
	"karopon/src/api/auth"
	"karopon/src/api/middleware"
	"karopon/src/api/userreg"
	"karopon/src/database"

	"github.com/rs/zerolog/log"

	"github.com/gorilla/mux"
)

type APIV1 struct {
	Db      database.DB
	UserReg *userreg.UserRegistry
	router  *mux.Router
}

func (a *APIV1) check() {
	if a.UserReg == nil {
		log.Panic().Msg("user registry is nil")
	}
	if a.Db == nil {
		log.Panic().Msg("database must not be nil")
	}
}

func (a *APIV1) Init() {

	a.check()
}

// Deinit is part of the api.API interface; v1 holds nothing that needs releasing.
func (a *APIV1) Deinit() {
}

func (a *APIV1) Register(r *mux.Router) {

	a.check()
	a.router = r

	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.Cors)

	api.Use(auth.ParseAuth(a.UserReg))

	api.HandleFunc("/login", a.api_login).Methods("POST")

	api.HandleFunc("/logout", a.getLogout)

	// Every route below is wrapped with the access it needs from a personal access token:
	// read or write of an area, any token, or a login only (account). See route_scopes.go.
	get := api.Methods("GET", "OPTIONS").Subrouter()
	get.Use(auth.RequireAuth(), requireScope)
	get.Handle("/whoami", anyToken(a.getUser))
	get.Handle("/user", anyToken(a.getUser))
	get.Handle("/foods", need(database.PermListFoods, a.getUserFoods))
	get.Handle("/events", need(database.PermListEvents, a.getUserEvents))
	get.Handle("/events/{id}", need(database.PermGetEvent, a.getUserEvent))
	get.Handle("/eventlogs", need(database.PermListEventLogs, a.getUserEventLogs))
	get.Handle("/eventfoodlogs", need(database.PermListEventFoodLogs, a.getUserEventFoodLogs))
	get.Handle("/bodylog", need(database.PermListBodyLogs, a.getUserBodyLogs))
	get.Handle("/bodymetrics", need(database.PermListBodyMetrics, a.getUserBodyMetrics))
	get.Handle("/time", anyToken(a.getServerTime))
	get.Handle("/datasources", need(database.PermListDataSources, a.getDataSources))
	get.Handle("/datasources/{id}/{query}", need(database.PermSearchDataSource, a.getDataSourceFood))
	get.Handle("/goals", need(database.PermListGoals, a.getUserGoals))
	get.Handle("/tags", need(database.PermListTags, a.getUserTags))
	get.Handle("/tags/namespaces", need(database.PermListTagNamespaces, a.getUserTagNamespaces))
	get.Handle("/tags/search", need(database.PermSearchTags, a.getUserNamespaceTagSearch))
	get.Handle("/timespans", need(database.PermListTimespans, a.getUserTimespans))
	get.Handle("/timespans/tagged", need(database.PermListTaggedTimespans, a.getUserTimespansTagged))
	get.Handle("/sessions", account(a.getUserSessions))
	get.Handle("/accesstokens", account(a.getUserAccessTokens))
	get.Handle("/dashboards", need(database.PermListDashboards, a.getUserDashboards))
	get.Handle("/tag/colors", need(database.PermListTagColors, a.getUserTagColors))
	get.Handle("/activities", need(database.PermListActivities, a.getUserActivities))
	get.Handle("/reminders", need(database.PermListReminders, a.getUserReminders))
	get.Handle("/exercises", need(database.PermListExercises, a.getUserExercises))
	get.Handle("/exercises/{id}/history", need(database.PermGetExerciseHistory, a.getUserExerciseHistory))
	get.Handle("/workouts", need(database.PermListWorkouts, a.getUserWorkouts))
	get.Handle("/plans", need(database.PermListPlans, a.getUserPlans))
	get.Handle("/workoutlogs", need(database.PermListWorkoutRuns, a.getUserWorkoutLogs))

	post := api.Methods("POST", "OPTIONS").Subrouter()
	post.Use(auth.RequireAuth(), requireScope)
	post.Handle("/user/update", account(a.updateUser))
	post.Handle("/food/new", need(database.PermCreateFood, a.addUserFood))
	post.Handle("/food/update", need(database.PermUpdateFood, a.updateUserFood))
	post.Handle("/food/delete", need(database.PermDeleteFood, a.deleteUserFood))
	post.Handle("/eventlog/new", need(database.PermCreateEventLog, a.createUserEvent))
	post.Handle("/eventlog/delete", need(database.PermDeleteEventLog, a.deleteUserEventLog))
	post.Handle("/eventfoodlog/update", need(database.PermUpdateEventFoodLog, a.updateUserEventFoodLog))
	post.Handle("/bodylog/new", need(database.PermCreateBodyLog, a.createUserBodyLog))
	post.Handle("/bodylog/update", need(database.PermUpdateBodyLog, a.updateUserBodyLog))
	post.Handle("/bodylog/delete", need(database.PermDeleteBodyLog, a.deleteUserBodyLog))
	post.Handle("/bodymetric/new", need(database.PermCreateBodyMetric, a.createUserBodyMetric))
	post.Handle("/bodymetric/delete", need(database.PermDeleteBodyMetric, a.deleteUserBodyMetric))
	post.Handle("/goal/new", need(database.PermCreateGoal, a.newUserGoal))
	post.Handle("/goal/update", need(database.PermUpdateGoal, a.updateUserGoal))
	post.Handle("/goal/delete", need(database.PermDeleteGoal, a.deleteUserGoal))
	post.Handle("/tag/new", need(database.PermCreateTag, a.newUserTag))
	post.Handle("/tag/delete", need(database.PermDeleteTag, a.deleteUserTag))
	post.Handle("/tag/update", need(database.PermUpdateTag, a.updateUserTag))
	post.Handle("/timespan/new", need(database.PermCreateTimespan, a.newUserTimespan))
	post.Handle("/timespan/delete", need(database.PermDeleteTimespan, a.deleteUserTimespan))
	post.Handle("/timespan/update", need(database.PermUpdateTimespan, a.updateUserTimespan))
	post.Handle("/timespan/update/tags", need(database.PermSetTimespanTags, a.updateUserTimespanTags))
	post.Handle("/activity/new", need(database.PermCreateActivity, a.addUserActivity))
	post.Handle("/activity/update", need(database.PermUpdateActivity, a.updateUserActivity))
	post.Handle("/activity/delete", need(database.PermDeleteActivity, a.deleteUserActivity))
	post.Handle("/exercise/new", need(database.PermCreateExercise, a.addUserExercise))
	post.Handle("/exercise/update", need(database.PermUpdateExercise, a.updateUserExercise))
	post.Handle("/exercise/delete", need(database.PermDeleteExercise, a.deleteUserExercise))
	post.Handle("/workout/new", need(database.PermCreateWorkout, a.addUserWorkout))
	post.Handle("/workout/update", need(database.PermUpdateWorkout, a.updateUserWorkout))
	post.Handle("/workout/delete", need(database.PermDeleteWorkout, a.deleteUserWorkout))
	post.Handle("/plan/new", need(database.PermCreatePlan, a.addUserPlan))
	post.Handle("/plan/update", need(database.PermUpdatePlan, a.updateUserPlan))
	post.Handle("/plan/delete", need(database.PermDeletePlan, a.deleteUserPlan))
	post.Handle("/plan/position", need(database.PermSetPlanPosition, a.setUserPlanPosition))
	post.Handle("/workoutlog/new", need(database.PermCreateWorkoutRun, a.addUserWorkoutLog))
	post.Handle("/workoutlog/update", need(database.PermUpdateWorkoutRun, a.updateUserWorkoutLog))
	post.Handle("/workoutlog/delete", need(database.PermDeleteWorkoutRun, a.deleteUserWorkoutLog))
	post.Handle("/reminder/new", need(database.PermCreateReminder, a.addUserReminder))
	post.Handle("/reminder/update", need(database.PermUpdateReminder, a.updateUserReminder))
	post.Handle("/reminder/update/activities", need(database.PermSetReminderActivities, a.updateUserReminderActivities))
	post.Handle("/reminder/delete", need(database.PermDeleteReminder, a.deleteUserReminder))
	post.Handle("/session/delete", account(a.deleteUserSession))
	post.Handle("/session/update", account(a.updateUserSession))
	post.Handle("/accesstoken/new", account(a.addUserAccessToken))
	post.Handle("/accesstoken/update", account(a.updateUserAccessToken))
	post.Handle("/accesstoken/delete", account(a.deleteUserAccessToken))
	post.Handle("/tag/color/set", need(database.PermSetTagColor, a.setUserTagColor))
	post.Handle("/tag/color/delete", need(database.PermDeleteTagColor, a.deleteUserTagColor))
	post.Handle("/dashboard/new", need(database.PermCreateDashboard, a.newUserDashboard))
	post.Handle("/dashboard/update", need(database.PermUpdateDashboard, a.updateUserDashboard))
	post.Handle("/dashboard/delete", need(database.PermDeleteDashboard, a.deleteUserDashboard))
	post.Handle("/stats/time", need(database.PermGetTimeStats, a.postStatsTime))
	post.Handle("/stats/bodylog", need(database.PermGetBodyLogStats, a.postBodyLogStats))
	post.Handle("/stats/macros", need(database.PermGetMacroStats, a.postMacroStats))
	post.Handle("/stats/eventlogs", need(database.PermGetEventLogStats, a.postEventLogStats))
	post.Handle("/stats/exercises", need(database.PermGetExerciseStats, a.postExerciseStats))
}
