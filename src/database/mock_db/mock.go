package mock_db

import (
	"context"
	"io"
	"karopon/src/database"
	"time"

	"github.com/vinovest/sqlx"
)

// BaseMockDB panics on every db call.
// It is intended to be used as a base for mocking, so the mocker can implement only what they care about.
type BaseMockDB struct{}

func (p *BaseMockDB) DBx() *sqlx.DB {
	panic("not implemented")
}

func (p *BaseMockDB) Base() *database.SQLxDB {
	panic("not implemented")
}

func (p *BaseMockDB) WithTx(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	panic("not implemented")
}

func (p *BaseMockDB) WithTxRead(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	panic("not implemented")
}

func (p *BaseMockDB) ExportUserCSV(ctx context.Context, w io.Writer) error {
	panic("not implemented")
}

func (p *BaseMockDB) ExportUserEventsCSV(ctx context.Context, w io.Writer) error {
	panic("not implemented")
}

func (p *BaseMockDB) ExportUserEventLogsCSV(ctx context.Context, w io.Writer) error {
	panic("not implemented")
}

func (p *BaseMockDB) ExportUserFoodsCSV(ctx context.Context, w io.Writer) error {
	panic("not implemented")
}

func (p *BaseMockDB) ExportUserFoodLogsCSV(ctx context.Context, w io.Writer) error {
	panic("not implemented")
}

func (p *BaseMockDB) ExportBodyLogCSV(ctx context.Context, w io.Writer) error {
	panic("not implemented")
}

func (p *BaseMockDB) ExportVersionCSV(ctx context.Context, w io.Writer) error {
	panic("not implemented")
}

func (p *BaseMockDB) Migrate(ctx context.Context) error {
	panic("not implemented")
}

func (p *BaseMockDB) GetMigrationMaxVersion() database.Version {
	panic("not implemented")
}

func (p *BaseMockDB) GetVersion(ctx context.Context) (database.Version, error) {
	panic("not implemented")
}

func (p *BaseMockDB) SetVersion(ctx context.Context, version database.Version) error {
	panic("not implemented")
}

func (p *BaseMockDB) SetVersionTx(tx *sqlx.Tx, version database.Version) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUser(ctx context.Context, user *database.TblUser) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUser(ctx context.Context, user *database.TblUser) error {
	panic("not implemented")
}

func (p *BaseMockDB) UsernameTaken(ctx context.Context, userID int, username string) (bool, error) {
	panic("not implemented")
}

func (p *BaseMockDB) HasAnyUser(ctx context.Context) (bool, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUser(ctx context.Context, username string, user *database.TblUser) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserByID(ctx context.Context, id int, user *database.TblUser) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserSession(ctx context.Context, token []byte, session *database.TblUserSession) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserAccessToken(ctx context.Context, t *database.TblUserAccessToken) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserAccessTokens(ctx context.Context, userID int, out *[]database.TblUserAccessToken) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserAccessTokenByHash(
	ctx context.Context,
	hash []byte,
	out *database.TblUserAccessToken,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) SetUserAccessTokenLastUsed(ctx context.Context, id int, at database.TimeMillis) error {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserAccessToken(ctx context.Context, t *database.TblUserAccessToken) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserAccessToken(ctx context.Context, userID int, id int) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserSessions(ctx context.Context, userID int, session *[]database.TblUserSession) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserSession(ctx context.Context, session *database.TblUserSession) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserSessionByToken(ctx context.Context, token []byte) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserSessionByUserAndToken(ctx context.Context, userID int, token []byte) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserSessionsExpireAfter(ctx context.Context, t time.Time) error {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserSessionUserAgent(ctx context.Context, userID int, token []byte, userAgent string) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserFood(ctx context.Context, food *database.TblUserFood) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserFoods(ctx context.Context, food []database.TblUserFood) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserFoods(ctx context.Context, userID int, out *[]database.TblUserFood) error {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserFood(ctx context.Context, rewrite bool, food *database.TblUserFood) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserFood(ctx context.Context, userID int, foodID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserEvent(ctx context.Context, event *database.TblUserEvent) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserEvent(ctx context.Context, userID int, eventID int, event *database.TblUserEvent) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserEventByName(
	ctx context.Context,
	userID int,
	name string,
	event *database.TblUserEvent,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserEvents(ctx context.Context, userID int, events *[]database.TblUserEvent) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadAndOrCreateUserEventByNameTx(
	tx *sqlx.Tx,
	userID int,
	name string,
	out *database.TblUserEvent,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserEventLogTx(tx *sqlx.Tx, event *database.TblUserEventLog) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserEventLogWith(
	ctx context.Context,
	event *database.TblUserEventLog,
	foodlogs []database.TblUserFoodLog,
) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserEventLogs(ctx context.Context, userID int, events *[]database.TblUserEventLog) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserEventLogsTx(tx *sqlx.Tx, userID int, events *[]database.TblUserEventLog) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserEventLog(ctx context.Context, userID int, eventlogID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserEventFoodLog(
	ctx context.Context,
	userID int,
	eventlogID int,
	eflog *database.UserEventFoodLog,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserEventFoodLogs(ctx context.Context, userID int, eflogs *[]database.UserEventFoodLog) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserEventFoodLogsN(
	ctx context.Context,
	userID int,
	n int,
	offset int,
	eflogs *[]database.UserEventFoodLog,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserEventFoodLog(ctx context.Context, eflog *database.UpdateUserEventLog) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserFoodLog(ctx context.Context, food *database.TblUserFoodLog) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserFoodLogTx(tx *sqlx.Tx, food *database.TblUserFoodLog) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserBodyLogs(ctx context.Context, userID int, out *[]database.UserBodyLog) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserBodyLogs(ctx context.Context, log *database.UserBodyLog) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserBodyLog(ctx context.Context, log *database.UserBodyLog) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserBodyLog(ctx context.Context, userID int, bodyLogID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserBodyMetrics(ctx context.Context, userID int, out *[]database.TblUserBodyMetric) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserBodyMetric(ctx context.Context, metric *database.TblUserBodyMetric) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserBodyMetric(ctx context.Context, userID int, bodyMetricID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddDataSource(ctx context.Context, ds *database.TblDataSource) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadDataSources(ctx context.Context, ds *[]database.TblDataSource) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadDataSourceByName(ctx context.Context, name string, ds *database.TblDataSource) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddDataSourceFood(ctx context.Context, ds *database.TblDataSourceFood) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadDataSourceFoodBySimilarName(
	ctx context.Context,
	dataSourceID int,
	nameQuery string,
	out *[]database.TblDataSourceFood,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadDataSourceFoodBySimilarNameN(
	ctx context.Context,
	dataSourceID int,
	nameQuery string,
	n int,
	out *[]database.TblDataSourceFood,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserGoal(ctx context.Context, userID int, goalID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserGoals(ctx context.Context, userID int, out *[]database.TblUserGoal) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserGoal(ctx context.Context, userGoal *database.TblUserGoal) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserGoal(ctx context.Context, userGoal *database.TblUserGoal) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserTag(ctx context.Context, tag *database.TblUserTag) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserTag(ctx context.Context, userID int, namespace, name string) error {
	panic("not implemented")
}

func (p *BaseMockDB) GetOrCreateUserTag(ctx context.Context, userID int, namespace, name string) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserTag(
	ctx context.Context,
	userID int,
	namespace, name, newNamespace, newName string,
	merge bool,
) error {
	panic("not implemented")
}
func (p *BaseMockDB) LoadUserTags(ctx context.Context, userID int, out *[]database.TblUserTag) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserTagNamespaces(ctx context.Context, userID int, out *[]string) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserNamespaceTags(
	ctx context.Context,
	userID int,
	namespace string,
	out *[]database.TblUserTag,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserNamespaceTagsLikeN(
	ctx context.Context,
	userID int,
	namespace, tagNameLike string,
	n int,
	out *[]database.TblUserTag,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserTimespan(
	ctx context.Context,
	ts *database.TblUserTimespan,
	tags []database.TblUserTag,
) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserTimespan(ctx context.Context, userID int, tsID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserTimespan(ctx context.Context, ts *database.TblUserTimespan) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserTimespans(ctx context.Context, userID int, out *[]database.TblUserTimespan) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserTimespansN(
	ctx context.Context,
	userID int,
	n int,
	out *[]database.TblUserTimespan,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserTimespansWithTags(ctx context.Context, userID int, out *[]database.TaggedTimespan) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserTimespansWithTagsN(
	ctx context.Context,
	userID int,
	n int,
	offset int,
	out *[]database.TaggedTimespan,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) SetUserTimespanTags(
	ctx context.Context,
	userID, timespanID int,
	tags []database.TblUserTag,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserActivity(ctx context.Context, activity *database.TblUserActivity) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserActivities(ctx context.Context, userID int, out *[]database.ActivityWithTag) error {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserActivity(ctx context.Context, activity *database.TblUserActivity) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserActivity(ctx context.Context, userID int, activityID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserExercise(ctx context.Context, ex *database.TblUserExercise) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserExercise(ctx context.Context, ex *database.TblUserExercise) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserExercise(ctx context.Context, userID int, exerciseID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserExercises(ctx context.Context, userID int, out *[]database.TblUserExercise) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserWorkout(ctx context.Context, w *database.TblUserWorkout) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserWorkout(ctx context.Context, w *database.TblUserWorkout) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserWorkout(ctx context.Context, userID int, workoutID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserWorkouts(ctx context.Context, userID int, out *[]database.TblUserWorkout) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserPlan(ctx context.Context, plan *database.TblUserPlan) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserPlan(ctx context.Context, plan *database.TblUserPlan) error {
	panic("not implemented")
}

func (p *BaseMockDB) SetUserPlanPosition(ctx context.Context, userID int, planID int, week int, slot int) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserPlan(ctx context.Context, userID int, planID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserPlans(ctx context.Context, userID int, out *[]database.TblUserPlan) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserWorkoutLog(ctx context.Context, log *database.NewWorkoutLog) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserWorkoutLogsN(
	ctx context.Context,
	userID int,
	n int,
	offset int,
	out *[]database.WorkoutLogWithSteps,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserExerciseHistory(
	ctx context.Context,
	userID int,
	exerciseID int,
	n int,
	out *[]database.WorkoutLogWithSteps,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserWorkoutLog(
	ctx context.Context,
	userID int,
	workoutlogID int,
	out *database.WorkoutLogWithSteps,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserWorkoutLog(ctx context.Context, log *database.WorkoutLogWithSteps) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserWorkoutLog(ctx context.Context, userID int, workoutlogID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserReminder(
	ctx context.Context,
	r *database.TblUserReminder,
	activityIDs []int,
) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserReminders(ctx context.Context, userID int, out *[]database.ReminderWithActivities) error {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserReminder(ctx context.Context, r *database.TblUserReminder) error {
	panic("not implemented")
}

func (p *BaseMockDB) SetUserReminderActivities(
	ctx context.Context,
	userID, reminderID int,
	activityIDs []int,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserReminder(ctx context.Context, userID int, reminderID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserDashboards(ctx context.Context, userID int, out *[]database.TblUserDashboard) error {
	panic("not implemented")
}

func (p *BaseMockDB) AddUserDashboard(ctx context.Context, dashboard *database.TblUserDashboard) (int, error) {
	panic("not implemented")
}

func (p *BaseMockDB) UpdateUserDashboard(ctx context.Context, dashboard *database.TblUserDashboard) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserDashboard(ctx context.Context, userID, dashboardID int) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserTagColors(ctx context.Context, userID int, out *[]database.TblUserTagColor) error {
	panic("not implemented")
}

func (p *BaseMockDB) SetUserTagColors(ctx context.Context, color []database.TblUserTagColor) error {
	panic("not implemented")
}

func (p *BaseMockDB) DeleteUserTagColors(ctx context.Context, userID int, namespace []string) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserTimeData(
	ctx context.Context,
	userID int,
	startTime time.Time,
	endTime time.Time,
	tags []string,
	aggregation database.AggregationFunc,
	groupby database.GroupBy,
	timezone database.Timezone,
	dayOffset time.Duration,
	out *[]database.TimespanTagDurationPoint,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserBodyLogTimeData(
	ctx context.Context,
	userID int,
	startTime time.Time,
	endTime time.Time,
	metricNames []string,
	aggregation database.AggregationFunc,
	groupby database.GroupBy,
	timezone database.Timezone,
	dayOffset time.Duration,
	out *[]database.BodyLogMetricPoint,
) error {
	panic("not implemented")
}
func (p *BaseMockDB) LoadUserMacrosTimeData(
	ctx context.Context,
	userID int,
	startTime time.Time,
	endTime time.Time,
	calorieCalc database.CalorieCalcMethod,
	aggregation database.AggregationFunc,
	groupby database.GroupBy,
	timezone database.Timezone,
	dayOffset time.Duration,
	out *[]database.MacronutrientPoint,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserEventLogTimeData(
	ctx context.Context,
	userID int,
	startTime time.Time,
	endTime time.Time,
	aggregation database.AggregationFunc,
	groupby database.GroupBy,
	timezone database.Timezone,
	dayOffset time.Duration,
	out *[]database.EventLogPoint,
) error {
	panic("not implemented")
}

func (p *BaseMockDB) LoadUserExerciseTimeData(
	ctx context.Context,
	userID int,
	startTime time.Time,
	endTime time.Time,
	exerciseIDs []int,
	measure database.ExerciseMeasure,
	weightUnit database.WorkoutUnit,
	aggregation database.AggregationFunc,
	groupby database.GroupBy,
	timezone database.Timezone,
	dayOffset time.Duration,
	out *[]database.ExercisePoint,
) error {
	panic("not implemented")
}
