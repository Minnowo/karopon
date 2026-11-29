package cc.headpats.karopon.api

import android.webkit.CookieManager
import cc.headpats.karopon.model.BodyLog
import cc.headpats.karopon.model.BodyMetric
import cc.headpats.karopon.model.BodyMetricPoint
import cc.headpats.karopon.model.Dashboard
import cc.headpats.karopon.model.DataSource
import cc.headpats.karopon.model.Event
import cc.headpats.karopon.model.EventLog
import cc.headpats.karopon.model.EventLogPoint
import cc.headpats.karopon.model.Exercise
import cc.headpats.karopon.model.ExerciseMeasure
import cc.headpats.karopon.model.ExercisePoint
import cc.headpats.karopon.model.Food
import cc.headpats.karopon.model.Goal
import cc.headpats.karopon.model.MacroPoint
import cc.headpats.karopon.model.NewWorkoutStepLog
import cc.headpats.karopon.model.ReminderRow
import cc.headpats.karopon.model.StatsQuery
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.TagColor
import cc.headpats.karopon.model.TagDurationPoint
import cc.headpats.karopon.model.Timespan
import cc.headpats.karopon.model.UserSettings
import cc.headpats.karopon.model.Workout
import cc.headpats.karopon.model.WorkoutLog
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject

/** A request the server rejected. [message] is the server's reason. */
class ApiException(val status: Int, message: String) : Exception(message) {
    val isUnauthorized get() = status == 401
}

/**
 * Talks to a Karopon server's JSON API (src/api/v1). Every call runs on the IO dispatcher.
 *
 * Signs requests with the WebView's session cookies, so the native client shares the web
 * UI's login. A native login (token auth) can replace this later.
 */
class ApiClient(baseUrl: String) {

    private val root = baseUrl.trimEnd('/')

    suspend fun getUser(): UserSettings = parseUser(JSONObject(get("/api/user")))

    suspend fun getFoods(): List<Food> = JSONArray(get("/api/foods")).objects().map(::parseFood)

    suspend fun getEvents(): List<Event> = JSONArray(get("/api/events")).objects().map(::parseEvent)

    /** The newest [limit] event logs, or all of them for -1. */
    suspend fun getEventLogs(limit: Int): List<EventLog> =
        JSONArray(get("/api/eventfoodlogs?n=$limit")).objects().map(::parseEventLog)

    /** The server scales the food to a portion of 1 and returns it with its new id. */
    suspend fun newFood(food: Food): Food = parseFood(JSONObject(post("/api/food/new", foodJson(food))))

    suspend fun updateFood(food: Food) {
        post("/api/food/update", foodJson(food))
    }

    suspend fun deleteFood(id: Long) {
        post("/api/food/delete", JSONObject().put("id", id))
    }

    suspend fun newEventLog(log: EventLog): EventLog =
        parseEventLog(JSONObject(post("/api/eventlog/new", createEventLogJson(log))))

    suspend fun updateEventLog(log: EventLog): EventLog =
        parseEventLog(JSONObject(post("/api/eventfoodlog/update", updateEventLogJson(log))))

    suspend fun deleteEventLog(id: Long) {
        post("/api/eventlog/delete", JSONObject().put("id", id))
    }

    suspend fun getDataSources(): List<DataSource> =
        JSONArray(get("/api/datasources")).objects().map(::parseDataSource)

    /** Foods from a data source whose name matches [query]. Their portion is whatever the source uses. */
    suspend fun searchDataSource(dataSourceId: Long, query: String): List<Food> {
        // A path segment, so spaces must be %20 rather than URLEncoder's +.
        val encoded = URLEncoder.encode(query, "UTF-8").replace("+", "%20")
        return JSONArray(get("/api/datasources/$dataSourceId/$encoded")).objects().map(::parseFood)
    }

    // Timespans

    /** The newest [limit] timespans with their tags; 0 uses the user's setting, -1 gets all. */
    suspend fun getTimespans(limit: Int): List<Timespan> =
        JSONArray(get("/api/timespans/tagged?n=$limit")).objects().map(::parseTimespan)

    suspend fun newTimespan(span: Timespan): Timespan =
        parseTimespan(JSONObject(post("/api/timespan/new", taggedTimespanJson(span))))

    /** Saves the start, stop and note; tags are saved separately with [updateTimespanTags]. */
    suspend fun updateTimespan(span: Timespan) {
        post("/api/timespan/update", timespanJson(span))
    }

    suspend fun updateTimespanTags(span: Timespan) {
        post("/api/timespan/update/tags", taggedTimespanJson(span))
    }

    suspend fun deleteTimespan(id: Long) {
        post("/api/timespan/delete", JSONObject().put("id", id))
    }

    // Tags

    suspend fun getTags(): List<Tag> = JSONArray(get("/api/tags")).objects().map(::parseTag)

    suspend fun getNamespaces(): List<String> {
        val arr = JSONArray(get("/api/tags/namespaces"))
        return (0 until arr.length()).map { arr.getString(it) }
    }

    /** Tags in [namespace] whose name matches [query]. */
    suspend fun searchTags(namespace: String, query: String): List<Tag> {
        val ns = URLEncoder.encode(namespace, "UTF-8")
        val q = URLEncoder.encode(query, "UTF-8")
        return JSONArray(get("/api/tags/search?namespace=$ns&s=$q")).objects().map(::parseTag)
    }

    suspend fun newTag(tag: Tag): Tag = parseTag(JSONObject(post("/api/tag/new", tagJson(tag))))

    suspend fun deleteTag(tag: Tag) {
        post("/api/tag/delete", tagJson(tag))
    }

    /** Renames a tag everywhere it's used. With [merge], renaming onto an existing tag folds this one into it. */
    suspend fun updateTag(tag: Tag, renamed: Tag, merge: Boolean) {
        post(
            "/api/tag/update",
            tagJson(tag).put("new_namespace", renamed.namespace).put("new_name", renamed.name).put("merge", merge),
        )
    }

    suspend fun getTagColors(): List<TagColor> = JSONArray(get("/api/tag/colors")).objects().map(::parseTagColor)

    suspend fun setTagColors(colors: List<TagColor>) {
        request("POST", "/api/tag/color/set", JSONArray(colors.map(::tagColorJson)).toString())
    }

    suspend fun deleteTagColors(namespaces: List<String>) {
        post("/api/tag/color/delete", JSONObject().put("namespace", JSONArray(namespaces)))
    }

    // Body

    /** Every body log, newest first. */
    suspend fun getBodyLogs(): List<BodyLog> = JSONArray(get("/api/bodylog")).objects().map(::parseBodyLog)

    /** Every body metric, sorted by name. */
    suspend fun getBodyMetrics(): List<BodyMetric> = JSONArray(get("/api/bodymetrics")).objects().map(::parseBodyMetric)

    suspend fun newBodyLog(log: BodyLog): BodyLog = parseBodyLog(JSONObject(post("/api/bodylog/new", bodyLogJson(log))))

    /** Saves the time and replaces every value. */
    suspend fun updateBodyLog(log: BodyLog): BodyLog = parseBodyLog(JSONObject(post("/api/bodylog/update", bodyLogJson(log))))

    suspend fun deleteBodyLog(id: Long) {
        post("/api/bodylog/delete", JSONObject().put("id", id))
    }

    /** The server trims the name and unit; a blank name is rejected. */
    suspend fun newBodyMetric(metric: BodyMetric): BodyMetric =
        parseBodyMetric(JSONObject(post("/api/bodymetric/new", bodyMetricJson(metric))))

    /** Also deletes every value recorded for it. */
    suspend fun deleteBodyMetric(id: Long) {
        post("/api/bodymetric/delete", JSONObject().put("id", id))
    }

    // Goals

    /** Sorted by name. */
    suspend fun getGoals(): List<Goal> = JSONArray(get("/api/goals")).objects().map(::parseGoal)

    suspend fun newGoal(goal: Goal): Goal = parseGoal(JSONObject(post("/api/goal/new", goalJson(goal))))

    suspend fun updateGoal(goal: Goal): Goal = parseGoal(JSONObject(post("/api/goal/update", goalJson(goal))))

    suspend fun deleteGoal(goal: Goal) {
        post("/api/goal/delete", goalJson(goal))
    }

    // Stats

    suspend fun getMacroStats(q: StatsQuery): List<MacroPoint> =
        JSONArray(post("/api/stats/macros", statsQueryJson(q))).objects().map(::parseMacroPoint)

    suspend fun getEventLogStats(q: StatsQuery): List<EventLogPoint> =
        JSONArray(post("/api/stats/eventlogs", statsQueryJson(q))).objects().map(::parseEventLogPoint)

    /** [metrics] are body metric names. */
    suspend fun getBodyLogStats(q: StatsQuery, metrics: List<String>): List<BodyMetricPoint> =
        JSONArray(post("/api/stats/bodylog", statsQueryJson(q).put("metrics", JSONArray(metrics)))).objects()
            .map(::parseBodyMetricPoint)

    /** [exercises] are exercise IDs, one series each. */
    suspend fun getExerciseStats(q: StatsQuery, exercises: List<Long>, measure: ExerciseMeasure): List<ExercisePoint> {
        val body = statsQueryJson(q).put("exercises", JSONArray(exercises)).put("measure", measure.json)
        return JSONArray(post("/api/stats/exercises", body)).objects().map(::parseExercisePoint)
    }

    /** [tags] are "namespace:name" strings. */
    suspend fun getTimeStats(q: StatsQuery, tags: List<String>): List<TagDurationPoint> {
        val body = statsQueryJson(q).put("columns", JSONArray()).put("tags", JSONArray(tags))
        return JSONArray(post("/api/stats/time", body)).objects().map(::parseTagDurationPoint)
    }

    // Dashboards

    suspend fun getDashboards(): List<Dashboard> = JSONArray(get("/api/dashboards")).objects().map(::parseDashboard)

    // Workouts

    suspend fun getExercises(): List<Exercise> = JSONArray(get("/api/exercises")).objects().map(::parseExercise)

    suspend fun newExercise(e: Exercise): Exercise = parseExercise(JSONObject(post("/api/exercise/new", exerciseJson(e))))

    suspend fun updateExercise(e: Exercise) {
        post("/api/exercise/update", exerciseJson(e))
    }

    suspend fun deleteExercise(id: Long) {
        post("/api/exercise/delete", JSONObject().put("id", id))
    }

    suspend fun getWorkouts(): List<Workout> = JSONArray(get("/api/workouts")).objects().map(::parseWorkout)

    suspend fun newWorkout(w: Workout): Workout = parseWorkout(JSONObject(post("/api/workout/new", workoutJson(w))))

    suspend fun updateWorkout(w: Workout) {
        post("/api/workout/update", workoutJson(w))
    }

    suspend fun deleteWorkout(id: Long) {
        post("/api/workout/delete", JSONObject().put("id", id))
    }

    /** Newest first. */
    suspend fun getWorkoutLogs(): List<WorkoutLog> = JSONArray(get("/api/workoutlogs")).objects().map(::parseWorkoutLog)

    suspend fun newWorkoutLog(log: WorkoutLog, steps: List<NewWorkoutStepLog>): WorkoutLog =
        parseWorkoutLog(JSONObject(post("/api/workoutlog/new", newWorkoutLogJson(log, steps))))

    suspend fun updateWorkoutLog(log: WorkoutLog): WorkoutLog =
        parseWorkoutLog(JSONObject(post("/api/workoutlog/update", workoutLogJson(log))))

    suspend fun deleteWorkoutLog(id: Long) {
        post("/api/workoutlog/delete", JSONObject().put("id", id))
    }

    // Reminders

    suspend fun getReminders(): List<ReminderRow> = JSONArray(get("/api/reminders")).objects().map(::parseReminderRow)

    suspend fun updateReminder(r: ReminderRow) {
        post("/api/reminder/update", reminderJson(r))
    }

    private suspend fun get(path: String) = request("GET", path, null)

    private suspend fun post(path: String, body: JSONObject) = request("POST", path, body.toString())

    private suspend fun request(method: String, path: String, body: String?): String = withContext(Dispatchers.IO) {
        val conn = URL(root + path).openConnection() as HttpURLConnection
        try {
            conn.requestMethod = method
            conn.connectTimeout = 10_000
            conn.readTimeout = 20_000
            CookieManager.getInstance().getCookie(root)?.let { conn.setRequestProperty("Cookie", it) }

            if (body != null) {
                conn.doOutput = true
                conn.setRequestProperty("Content-Type", "application/json")
                conn.outputStream.use { it.write(body.toByteArray()) }
            }

            val status = conn.responseCode
            val stream = if (status in 200..299) conn.inputStream else conn.errorStream
            val text = stream?.bufferedReader()?.use { it.readText() } ?: ""
            if (status != HttpURLConnection.HTTP_OK) {
                throw ApiException(status, text.trim().ifEmpty { conn.responseMessage ?: "HTTP $status" })
            }
            text
        } finally {
            conn.disconnect()
        }
    }
}
