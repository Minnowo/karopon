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
	get.Handle("/foods", read(database.AreaFood, a.getUserFoods))
	get.Handle("/events", read(database.AreaFood, a.getUserEvents))
	get.Handle("/events/{id}", read(database.AreaFood, a.getUserEvent))
	get.Handle("/eventlogs", read(database.AreaFood, a.getUserEventLogs))
	get.Handle("/eventfoodlogs", read(database.AreaFood, a.getUserEventFoodLogs))
	get.Handle("/bodylog", read(database.AreaBody, a.getUserBodyLogs))
	get.Handle("/bodymetrics", read(database.AreaBody, a.getUserBodyMetrics))
	get.Handle("/time", anyToken(a.getServerTime))
	get.Handle("/datasources", read(database.AreaFood, a.getDataSources))
	get.Handle("/datasources/{id}/{query}", read(database.AreaFood, a.getDataSourceFood))
	get.Handle("/goals", read(database.AreaGoals, a.getUserGoals))
	get.Handle("/tags", read(database.AreaTime, a.getUserTags))
	get.Handle("/tags/namespaces", read(database.AreaTime, a.getUserTagNamespaces))
	get.Handle("/tags/search", read(database.AreaTime, a.getUserNamespaceTagSearch))
	get.Handle("/timespans", read(database.AreaTime, a.getUserTimespans))
	get.Handle("/timespans/tagged", read(database.AreaTime, a.getUserTimespansTagged))
	get.Handle("/sessions", account(a.getUserSessions))
	get.Handle("/accesstokens", account(a.getUserAccessTokens))
	get.Handle("/dashboards", read(database.AreaGoals, a.getUserDashboards))
	get.Handle("/tag/colors", read(database.AreaTime, a.getUserTagColors))
	get.Handle("/activities", read(database.AreaTime, a.getUserActivities))
	get.Handle("/reminders", read(database.AreaTime, a.getUserReminders))
	get.Handle("/exercises", read(database.AreaWorkout, a.getUserExercises))
	get.Handle("/exercises/{id}/history", read(database.AreaWorkout, a.getUserExerciseHistory))
	get.Handle("/workouts", read(database.AreaWorkout, a.getUserWorkouts))
	get.Handle("/plans", read(database.AreaWorkout, a.getUserPlans))
	get.Handle("/workoutlogs", read(database.AreaWorkout, a.getUserWorkoutLogs))

	post := api.Methods("POST", "OPTIONS").Subrouter()
	post.Use(auth.RequireAuth(), requireScope)
	post.Handle("/user/update", account(a.updateUser))
	post.Handle("/food/new", write(database.AreaFood, a.addUserFood))
	post.Handle("/food/update", write(database.AreaFood, a.updateUserFood))
	post.Handle("/food/delete", write(database.AreaFood, a.deleteUserFood))
	post.Handle("/eventlog/new", write(database.AreaFood, a.createUserEvent))
	post.Handle("/eventlog/delete", write(database.AreaFood, a.deleteUserEventLog))
	post.Handle("/eventfoodlog/update", write(database.AreaFood, a.updateUserEventFoodLog))
	post.Handle("/bodylog/new", write(database.AreaBody, a.createUserBodyLog))
	post.Handle("/bodylog/update", write(database.AreaBody, a.updateUserBodyLog))
	post.Handle("/bodylog/delete", write(database.AreaBody, a.deleteUserBodyLog))
	post.Handle("/bodymetric/new", write(database.AreaBody, a.createUserBodyMetric))
	post.Handle("/bodymetric/delete", write(database.AreaBody, a.deleteUserBodyMetric))
	post.Handle("/goal/new", write(database.AreaGoals, a.newUserGoal))
	post.Handle("/goal/update", write(database.AreaGoals, a.updateUserGoal))
	post.Handle("/goal/delete", write(database.AreaGoals, a.deleteUserGoal))
	post.Handle("/tag/new", write(database.AreaTime, a.newUserTag))
	post.Handle("/tag/delete", write(database.AreaTime, a.deleteUserTag))
	post.Handle("/tag/update", write(database.AreaTime, a.updateUserTag))
	post.Handle("/timespan/new", write(database.AreaTime, a.newUserTimespan))
	post.Handle("/timespan/delete", write(database.AreaTime, a.deleteUserTimespan))
	post.Handle("/timespan/update", write(database.AreaTime, a.updateUserTimespan))
	post.Handle("/timespan/update/tags", write(database.AreaTime, a.updateUserTimespanTags))
	post.Handle("/activity/new", write(database.AreaTime, a.addUserActivity))
	post.Handle("/activity/update", write(database.AreaTime, a.updateUserActivity))
	post.Handle("/activity/delete", write(database.AreaTime, a.deleteUserActivity))
	post.Handle("/exercise/new", write(database.AreaWorkout, a.addUserExercise))
	post.Handle("/exercise/update", write(database.AreaWorkout, a.updateUserExercise))
	post.Handle("/exercise/delete", write(database.AreaWorkout, a.deleteUserExercise))
	post.Handle("/workout/new", write(database.AreaWorkout, a.addUserWorkout))
	post.Handle("/workout/update", write(database.AreaWorkout, a.updateUserWorkout))
	post.Handle("/workout/delete", write(database.AreaWorkout, a.deleteUserWorkout))
	post.Handle("/plan/new", write(database.AreaWorkout, a.addUserPlan))
	post.Handle("/plan/update", write(database.AreaWorkout, a.updateUserPlan))
	post.Handle("/plan/delete", write(database.AreaWorkout, a.deleteUserPlan))
	post.Handle("/plan/position", write(database.AreaWorkout, a.setUserPlanPosition))
	post.Handle("/workoutlog/new", write(database.AreaWorkout, a.addUserWorkoutLog))
	post.Handle("/workoutlog/update", write(database.AreaWorkout, a.updateUserWorkoutLog))
	post.Handle("/workoutlog/delete", write(database.AreaWorkout, a.deleteUserWorkoutLog))
	post.Handle("/reminder/new", write(database.AreaTime, a.addUserReminder))
	post.Handle("/reminder/update", write(database.AreaTime, a.updateUserReminder))
	post.Handle("/reminder/update/activities", write(database.AreaTime, a.updateUserReminderActivities))
	post.Handle("/reminder/delete", write(database.AreaTime, a.deleteUserReminder))
	post.Handle("/session/delete", account(a.deleteUserSession))
	post.Handle("/session/update", account(a.updateUserSession))
	post.Handle("/accesstoken/new", account(a.addUserAccessToken))
	post.Handle("/accesstoken/delete", account(a.deleteUserAccessToken))
	post.Handle("/tag/color/set", write(database.AreaTime, a.setUserTagColor))
	post.Handle("/tag/color/delete", write(database.AreaTime, a.deleteUserTagColor))
	post.Handle("/dashboard/new", write(database.AreaGoals, a.newUserDashboard))
	post.Handle("/dashboard/update", write(database.AreaGoals, a.updateUserDashboard))
	post.Handle("/dashboard/delete", write(database.AreaGoals, a.deleteUserDashboard))
	post.Handle("/stats/time", read(database.AreaTime, a.postStatsTime))
	post.Handle("/stats/bodylog", read(database.AreaBody, a.postBodyLogStats))
	post.Handle("/stats/macros", read(database.AreaFood, a.postMacroStats))
	post.Handle("/stats/eventlogs", read(database.AreaFood, a.postEventLogStats))
	post.Handle("/stats/exercises", read(database.AreaWorkout, a.postExerciseStats))
}
