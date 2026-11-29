package cc.headpats.karopon.api

import cc.headpats.karopon.model.Aggregation
import cc.headpats.karopon.model.BodyLog
import cc.headpats.karopon.model.BodyMetricPoint
import cc.headpats.karopon.model.BodyMetric
import cc.headpats.karopon.model.CalorieFormula
import cc.headpats.karopon.model.DataSource
import cc.headpats.karopon.model.Event
import cc.headpats.karopon.model.EventLog
import cc.headpats.karopon.model.EventLogPoint
import cc.headpats.karopon.model.ExercisePoint
import cc.headpats.karopon.model.Food
import cc.headpats.karopon.model.FoodLog
import cc.headpats.karopon.model.Goal
import cc.headpats.karopon.model.GoalComparison
import cc.headpats.karopon.model.GoalTargetColumn
import cc.headpats.karopon.model.GoalTimeExpr
import cc.headpats.karopon.model.MacroPoint
import cc.headpats.karopon.model.ReminderRow
import cc.headpats.karopon.model.StatsQuery
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.TagColor
import cc.headpats.karopon.model.TagDurationPoint
import cc.headpats.karopon.model.Timespan
import cc.headpats.karopon.model.UserSettings
import org.json.JSONArray
import org.json.JSONObject

// JSON <-> model mapping. Field names follow the Go structs' json tags (src/database/table_data.go).

/** Go encodes empty slices as null, so a missing or null array reads as empty. */
internal fun JSONArray?.objects(): List<JSONObject> =
    if (this == null) emptyList() else (0 until length()).map { getJSONObject(it) }

internal fun parseUser(o: JSONObject) = UserSettings(
    id = o.getLong("id"),
    name = o.optString("name"),
    showDiabetes = o.optBoolean("show_diabetes"),
    targetBloodSugar = o.optDouble("target_blood_sugar", 0.0),
    insulinSensitivityFactor = o.optDouble("insulin_sensitivity_factor", 0.0),
    calorieFormula = CalorieFormula.from(o.optString("caloric_calc_method")),
    eventHistoryFetchLimit = o.optInt("event_history_fetch_limit", -1),
    eventLogTrailingRows = o.optInt("event_log_trailing_rows", 1),
    fillEventlogFromLast = o.optBoolean("fill_eventlog_from_last"),
    timespanHistoryFetchLimit = o.optInt("timespan_history_fetch_limit", 0),
    dayTimeOffsetSeconds = o.optLong("day_time_offset_seconds"),
)

internal fun parseFood(o: JSONObject) = Food(
    id = o.optLong("id"),
    name = o.optString("name"),
    unit = o.optString("unit"),
    portion = o.optDouble("portion", 1.0),
    protein = o.optDouble("protein", 0.0),
    carb = o.optDouble("carb", 0.0),
    fibre = o.optDouble("fibre", 0.0),
    fat = o.optDouble("fat", 0.0),
)

internal fun parseEvent(o: JSONObject) = Event(o.getLong("id"), o.optString("name"))

internal fun parseDataSource(o: JSONObject) = DataSource(o.getLong("id"), o.optString("name"))

private fun parseFoodLog(o: JSONObject) = FoodLog(
    id = o.optLong("id"),
    name = o.optString("name"),
    unit = o.optString("unit"),
    portion = o.optDouble("portion", 0.0),
    protein = o.optDouble("protein", 0.0),
    carb = o.optDouble("carb", 0.0),
    fibre = o.optDouble("fibre", 0.0),
    fat = o.optDouble("fat", 0.0),
)

/** Parses a UserEventFoodLog: {"eventlog": {...}, "foodlogs": [...]}. */
internal fun parseEventLog(o: JSONObject): EventLog {
    val log = o.getJSONObject("eventlog")
    return EventLog(
        id = log.getLong("id"),
        event = log.optString("event"),
        userTime = log.optLong("user_time"),
        bloodGlucose = log.optDouble("blood_glucose", 0.0),
        bloodGlucoseTarget = log.optDouble("blood_glucose_target", 0.0),
        insulinSensitivityFactor = log.optDouble("insulin_sensitivity_factor", 0.0),
        insulinToCarbRatio = log.optDouble("insulin_to_carb_ratio", 0.0),
        recommendedInsulinAmount = log.optDouble("recommended_insulin_amount", 0.0),
        actualInsulinTaken = log.optDouble("actual_insulin_taken", 0.0),
        foods = o.optJSONArray("foodlogs").objects().map(::parseFoodLog),
    )
}

internal fun foodJson(food: Food): JSONObject = JSONObject()
    .put("id", food.id)
    .put("name", food.name)
    .put("unit", food.unit)
    .put("portion", food.portion)
    .put("protein", food.protein)
    .put("carb", food.carb)
    .put("fibre", food.fibre)
    .put("fat", food.fat)

private fun foodLogJson(food: FoodLog, event: String): JSONObject = JSONObject()
    .put("name", food.name)
    .put("event", event)
    .put("unit", food.unit)
    .put("portion", food.portion)
    .put("protein", food.protein)
    .put("carb", food.carb)
    .put("fibre", food.fibre)
    .put("fat", food.fat)

private fun JSONObject.putInsulin(log: EventLog) = this
    .put("blood_glucose", log.bloodGlucose)
    .put("blood_glucose_target", log.bloodGlucoseTarget)
    .put("insulin_sensitivity_factor", log.insulinSensitivityFactor)
    .put("insulin_to_carb_ratio", log.insulinToCarbRatio)
    .put("recommended_insulin_amount", log.recommendedInsulinAmount)
    .put("actual_insulin_taken", log.actualInsulinTaken)

/** Server: CreateUserEventLog. The event is looked up by name, and created if it's new. */
internal fun createEventLogJson(log: EventLog): JSONObject = JSONObject()
    .put("event", JSONObject().put("id", 0).put("name", log.event))
    .put("foods", JSONArray(log.foods.map { foodLogJson(it, log.event) }))
    .put("created_time", log.userTime)
    .put("photo_ids", JSONArray())
    .putInsulin(log)

/** Server: UpdateUserEventLog. It replaces all of the log's foods, so their ids don't matter. */
internal fun updateEventLogJson(log: EventLog): JSONObject = JSONObject()
    .put(
        "eventlog",
        JSONObject()
            .put("id", log.id)
            .put("event", log.event)
            .put("user_time", log.userTime)
            .putInsulin(log),
    )
    .put("foodlogs", JSONArray(log.foods.map { foodLogJson(it, log.event) }))

// Tags and timespans

internal fun parseTag(o: JSONObject) = Tag(o.optString("namespace"), o.optString("name"))

internal fun tagJson(tag: Tag): JSONObject = JSONObject().put("namespace", tag.namespace).put("name", tag.name)

internal fun parseTagColor(o: JSONObject) = TagColor(o.optString("namespace"), o.optString("color"))

internal fun tagColorJson(color: TagColor): JSONObject = JSONObject().put("namespace", color.namespace).put("color", color.color)

/** Parses a TaggedTimespan: {"timespan": {...}, "tags": [...]}. A stop time of 0 means it's running. */
internal fun parseTimespan(o: JSONObject): Timespan {
    val span = o.getJSONObject("timespan")
    return Timespan(
        id = span.getLong("id"),
        startTime = span.optLong("start_time"),
        stopTime = span.optLong("stop_time"),
        // Go's *string: null when there's no note.
        note = if (span.isNull("note")) null else span.optString("note"),
        tags = o.optJSONArray("tags").objects().map(::parseTag),
    )
}

/** Server: TblUserTimespan. */
internal fun timespanJson(span: Timespan): JSONObject = JSONObject()
    .put("id", span.id)
    .put("start_time", span.startTime)
    .put("stop_time", span.stopTime)
    .put("note", span.note ?: JSONObject.NULL)

/** Server: TaggedTimespan. */
internal fun taggedTimespanJson(span: Timespan): JSONObject = JSONObject()
    .put("timespan", timespanJson(span))
    .put("tags", JSONArray(span.tags.map(::tagJson)))

// Body

internal fun parseBodyMetric(o: JSONObject) = BodyMetric(o.getLong("id"), o.optString("name"), o.optString("unit"))

internal fun bodyMetricJson(metric: BodyMetric): JSONObject =
    JSONObject().put("id", metric.id).put("name", metric.name).put("unit", metric.unit)

/** Parses a UserBodyLog: {"bodylog": {...}, "metrics": [{"body_metric_id", "value"}, ...]}. */
internal fun parseBodyLog(o: JSONObject): BodyLog {
    val log = o.getJSONObject("bodylog")
    return BodyLog(
        id = log.getLong("id"),
        userTime = log.optLong("user_time"),
        values = o.optJSONArray("metrics").objects().associate { it.getLong("body_metric_id") to it.optDouble("value", 0.0) },
    )
}

/** A UserBodyLog. The server only reads created on insert; a new log is created now. */
internal fun bodyLogJson(log: BodyLog): JSONObject = JSONObject()
    .put(
        "bodylog",
        JSONObject().put("id", log.id).put("created", System.currentTimeMillis()).put("user_time", log.userTime),
    )
    .put(
        "metrics",
        JSONArray(
            log.values.map { (metricId, value) ->
                JSONObject().put("bodylog_id", log.id).put("body_metric_id", metricId).put("value", value)
            },
        ),
    )

/** An enum value by name; unknown or missing values read as [default]. */
private inline fun <reified T : Enum<T>> JSONObject.enum(key: String, default: T): T =
    enumValues<T>().firstOrNull { it.name == optString(key) } ?: default

internal fun parseGoal(o: JSONObject) = Goal(
    id = o.getLong("id"),
    name = o.optString("name"),
    targetValue = o.optDouble("target_value", 0.0),
    targetCol = o.enum("target_col", GoalTargetColumn.CALORIES),
    targetMetric = o.optString("target_metric"),
    aggregation = o.enum("aggregation_type", Aggregation.SUM),
    comparison = o.enum("value_comparison", GoalComparison.EQUAL_TO),
    timeExpr = o.enum("time_expr", GoalTimeExpr.DAILY),
)

/** A TblUserGoal. The server sets user_id and created. */
internal fun goalJson(goal: Goal): JSONObject = JSONObject()
    .put("id", goal.id)
    .put("name", goal.name)
    .put("target_value", goal.targetValue)
    .put("target_col", goal.targetCol.name)
    .put("target_metric", goal.targetMetric)
    .put("aggregation_type", goal.aggregation.name)
    .put("value_comparison", goal.comparison.name)
    .put("time_expr", goal.timeExpr.name)

/** The fields every stats request shares. */
internal fun statsQueryJson(q: StatsQuery): JSONObject = JSONObject()
    .put("start", q.start)
    .put("end", q.end)
    .put("groupby", q.groupBy.name)
    .put("aggregate", q.aggregate.name)
    .put("timezone", q.timezone)

internal fun parseMacroPoint(o: JSONObject) = MacroPoint(
    bucket = o.optLong("bucket"),
    carb = o.optDouble("carb", 0.0),
    netCarb = o.optDouble("net_carb", 0.0),
    fat = o.optDouble("fat", 0.0),
    fibre = o.optDouble("fibre", 0.0),
    protein = o.optDouble("protein", 0.0),
    calorie = o.optDouble("calorie", 0.0),
)

internal fun parseEventLogPoint(o: JSONObject) = EventLogPoint(
    bucket = o.optLong("bucket"),
    bloodGlucose = o.optDouble("blood_glucose", 0.0),
    recommendedInsulinAmount = o.optDouble("recommended_insulin_amount", 0.0),
    actualInsulinTaken = o.optDouble("actual_insulin_taken", 0.0),
)

internal fun parseBodyMetricPoint(o: JSONObject) =
    BodyMetricPoint(o.optString("metric"), o.optLong("bucket"), o.optDouble("value", 0.0))

internal fun parseExercisePoint(o: JSONObject) =
    ExercisePoint(o.optLong("exercise_id"), o.optLong("bucket"), o.optDouble("value", 0.0))

internal fun parseTagDurationPoint(o: JSONObject) =
    TagDurationPoint(o.optString("tag"), o.optLong("bucket"), o.optLong("duration_milli"))

// Reminders

/** Server: ReminderWithActivities; only the reminder is used. */
internal fun parseReminderRow(o: JSONObject): ReminderRow {
    val r = o.getJSONObject("reminder")
    return ReminderRow(
        id = r.getLong("id"),
        name = r.optString("name"),
        enabled = r.optBoolean("enabled"),
        intervalMinutes = r.optInt("interval_minutes"),
        lastActivityAt = r.optLong("last_activity_at"),
        cron = r.optString("cron"),
        activityMode = r.optString("activity_mode"),
        sound = r.optString("sound"),
        alarmMode = r.optString("alarm_mode"),
        activeTimers = r.optString("active_timers"),
    )
}

/** Server: TblUserReminder. */
internal fun reminderJson(r: ReminderRow): JSONObject = JSONObject()
    .put("id", r.id)
    .put("name", r.name)
    .put("enabled", r.enabled)
    .put("interval_minutes", r.intervalMinutes)
    .put("last_activity_at", r.lastActivityAt)
    .put("cron", r.cron)
    .put("activity_mode", r.activityMode)
    .put("sound", r.sound)
    .put("alarm_mode", r.alarmMode)
    .put("active_timers", r.activeTimers)
