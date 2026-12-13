package v1

import (
	"karopon/src/api/actions/body"
	"karopon/src/api/actions/food"
	"karopon/src/api/actions/timetrack"
	"karopon/src/api/actions/workout"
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
	get.Handle("/foods", a.serve(food.ListFoods))
	get.Handle("/events", a.serve(food.ListEvents))
	get.Handle("/events/{id}", a.serve(food.GetEvent))
	get.Handle("/eventlogs", a.serve(food.ListEventLogs))
	get.Handle("/eventfoodlogs", a.serve(food.ListEventFoodLogs))
	get.Handle("/bodylog", a.serve(body.ListBodyLogs))
	get.Handle("/bodymetrics", a.serve(body.ListBodyMetrics))
	get.Handle("/time", anyToken(a.getServerTime))
	get.Handle("/datasources", a.serve(food.ListDataSources))
	get.Handle("/datasources/{id}/{query}", a.serve(food.SearchDataSource))
	get.Handle("/goals", need(database.PermListGoals, a.getUserGoals))
	get.Handle("/tags", a.serve(timetrack.ListTags))
	get.Handle("/tags/namespaces", a.serve(timetrack.ListTagNamespaces))
	get.Handle("/tags/search", a.serve(timetrack.SearchTags))
	get.Handle("/timespans", a.serve(timetrack.ListTimespans))
	get.Handle("/timespans/tagged", a.serve(timetrack.ListTaggedTimespans))
	get.Handle("/sessions", account(a.getUserSessions))
	get.Handle("/accesstokens", account(a.getUserAccessTokens))
	get.Handle("/dashboards", need(database.PermListDashboards, a.getUserDashboards))
	get.Handle("/tag/colors", a.serve(timetrack.ListTagColors))
	get.Handle("/activities", a.serve(timetrack.ListActivities))
	get.Handle("/reminders", a.serve(timetrack.ListReminders))
	get.Handle("/exercises", a.serve(workout.ListExercises))
	get.Handle("/exercises/{id}/history", a.serve(workout.GetExerciseHistory))
	get.Handle("/workouts", a.serve(workout.ListWorkouts))
	get.Handle("/plans", a.serve(workout.ListPlans))
	get.Handle("/workoutlogs", a.serve(workout.ListWorkoutRuns))

	post := api.Methods("POST", "OPTIONS").Subrouter()
	post.Use(auth.RequireAuth(), requireScope)
	post.Handle("/user/update", account(a.updateUser))
	post.Handle("/food/new", a.serve(food.CreateFood))
	post.Handle("/food/update", a.serve(food.UpdateFood))
	post.Handle("/food/delete", a.serve(food.DeleteFood))
	post.Handle("/eventlog/new", a.serve(food.CreateEventLog))
	post.Handle("/eventlog/delete", a.serve(food.DeleteEventLog))
	post.Handle("/eventfoodlog/update", a.serve(food.UpdateEventFoodLog))
	post.Handle("/bodylog/new", a.serve(body.CreateBodyLog))
	post.Handle("/bodylog/update", a.serve(body.UpdateBodyLog))
	post.Handle("/bodylog/delete", a.serve(body.DeleteBodyLog))
	post.Handle("/bodymetric/new", a.serve(body.CreateBodyMetric))
	post.Handle("/bodymetric/delete", a.serve(body.DeleteBodyMetric))
	post.Handle("/goal/new", need(database.PermCreateGoal, a.newUserGoal))
	post.Handle("/goal/update", need(database.PermUpdateGoal, a.updateUserGoal))
	post.Handle("/goal/delete", need(database.PermDeleteGoal, a.deleteUserGoal))
	post.Handle("/tag/new", a.serve(timetrack.CreateTag))
	post.Handle("/tag/delete", a.serve(timetrack.DeleteTag))
	post.Handle("/tag/update", a.serve(timetrack.UpdateTag))
	post.Handle("/timespan/new", a.serve(timetrack.CreateTimespan))
	post.Handle("/timespan/delete", a.serve(timetrack.DeleteTimespan))
	post.Handle("/timespan/update", a.serve(timetrack.UpdateTimespan))
	post.Handle("/timespan/update/tags", a.serve(timetrack.SetTimespanTags))
	post.Handle("/activity/new", a.serve(timetrack.CreateActivity))
	post.Handle("/activity/update", a.serve(timetrack.UpdateActivity))
	post.Handle("/activity/delete", a.serve(timetrack.DeleteActivity))
	post.Handle("/exercise/new", a.serve(workout.CreateExercise))
	post.Handle("/exercise/update", a.serve(workout.UpdateExercise))
	post.Handle("/exercise/delete", a.serve(workout.DeleteExercise))
	post.Handle("/workout/new", a.serve(workout.CreateWorkout))
	post.Handle("/workout/update", a.serve(workout.UpdateWorkout))
	post.Handle("/workout/delete", a.serve(workout.DeleteWorkout))
	post.Handle("/plan/new", a.serve(workout.CreatePlan))
	post.Handle("/plan/update", a.serve(workout.UpdatePlan))
	post.Handle("/plan/delete", a.serve(workout.DeletePlan))
	post.Handle("/plan/position", a.serve(workout.SetPlanPosition))
	post.Handle("/workoutlog/new", a.serve(workout.CreateWorkoutRun))
	post.Handle("/workoutlog/update", a.serve(workout.UpdateWorkoutRun))
	post.Handle("/workoutlog/delete", a.serve(workout.DeleteWorkoutRun))
	post.Handle("/reminder/new", a.serve(timetrack.CreateReminder))
	post.Handle("/reminder/update", a.serve(timetrack.UpdateReminder))
	post.Handle("/reminder/update/activities", a.serve(timetrack.SetReminderActivities))
	post.Handle("/reminder/delete", a.serve(timetrack.DeleteReminder))
	post.Handle("/session/delete", account(a.deleteUserSession))
	post.Handle("/session/update", account(a.updateUserSession))
	post.Handle("/accesstoken/new", account(a.addUserAccessToken))
	post.Handle("/accesstoken/update", account(a.updateUserAccessToken))
	post.Handle("/accesstoken/delete", account(a.deleteUserAccessToken))
	post.Handle("/tag/color/set", a.serve(timetrack.SetTagColor))
	post.Handle("/tag/color/delete", a.serve(timetrack.DeleteTagColor))
	post.Handle("/dashboard/new", need(database.PermCreateDashboard, a.newUserDashboard))
	post.Handle("/dashboard/update", need(database.PermUpdateDashboard, a.updateUserDashboard))
	post.Handle("/dashboard/delete", need(database.PermDeleteDashboard, a.deleteUserDashboard))
	post.Handle("/stats/time", a.serve(timetrack.GetTimeStats))
	post.Handle("/stats/bodylog", a.serve(body.GetBodyLogStats))
	post.Handle("/stats/macros", a.serve(food.GetMacroStats))
	post.Handle("/stats/eventlogs", a.serve(food.GetEventLogStats))
	post.Handle("/stats/exercises", a.serve(workout.GetExerciseStats))
}
