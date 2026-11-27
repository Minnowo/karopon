package cc.headpats.karopon.model

// Mirrors of the server's JSON types (src/ui/src/api/types.ts), trimmed to the fields the
// native client uses so far. Times are Unix milliseconds, as the server sends them.

/** A namespace:name tag, e.g. "project:karopon". */
data class Tag(val namespace: String, val name: String) {
    override fun toString() = "$namespace:$name"
}

/**
 * Color for a tag namespace: "#rgb", "#rrggbb", or a theme color variable like "--color-c-pink".
 * Server: TblUserTagColor.
 */
data class TagColor(val namespace: String, val color: String)

// Food

/**
 * A food in the user's library. The server stores nutrition for a portion of 1 unit
 * (it divides by the portion on save), so foods it sends always have portion 1.
 */
data class Food(
    val id: Long,
    val name: String,
    val unit: String,
    val portion: Double,
    val protein: Double,
    val carb: Double,
    val fibre: Double,
    val fat: Double,
)

/** A food eaten at an event. Nutrition is the total for the portion eaten. */
data class FoodLog(
    val id: Long,
    val name: String,
    val unit: String,
    val portion: Double,
    val protein: Double,
    val carb: Double,
    val fibre: Double,
    val fat: Double,
)

/** A named kind of event, e.g. "Lunch". Created on the server the first time it's logged. */
data class Event(val id: Long, val name: String)

/** A logged event and the foods eaten at it. Server: UserEventFoodLog. */
data class EventLog(
    val id: Long,
    val event: String,
    val userTime: Long,
    val bloodGlucose: Double,
    val bloodGlucoseTarget: Double,
    val insulinSensitivityFactor: Double,
    val insulinToCarbRatio: Double,
    val recommendedInsulinAmount: Double,
    val actualInsulinTaken: Double,
    val foods: List<FoodLog>,
)

/** A third-party food database on the server (e.g. USDA FDC). */
data class DataSource(val id: Long, val name: String)

/** The user's settings that the native client uses. Server: TblUser. */
data class UserSettings(
    val id: Long,
    val name: String,
    val showDiabetes: Boolean,
    val targetBloodSugar: Double,
    val insulinSensitivityFactor: Double,
    val calorieFormula: CalorieFormula,
    val eventHistoryFetchLimit: Int,
    // Empty food rows kept at the end of the event editor.
    val eventLogTrailingRows: Int,
    // Picking an event name copies the last log of that event into the editor.
    val fillEventlogFromLast: Boolean,
    val timespanHistoryFetchLimit: Int,
    // When the user's day starts, in seconds after midnight. Not a UTC offset.
    val dayTimeOffsetSeconds: Long,
)

// Goals

enum class GoalTargetColumn { CALORIES, NET_CARBS, FAT, CARBS, FIBRE, PROTEIN, BLOOD_SUGAR, BODY_METRIC, TIME }

/** How values in a period are combined. Server: database.AggregationFunc, also a goal's aggregation_type. */
enum class Aggregation { SUM, AVG, MIN, MAX }

enum class GoalComparison { EQUAL_TO, LESS_THAN, GREATER_THAN, LESS_THAN_OR_EQUAL_TO, GREATER_THAN_OR_EQUAL_TO }

enum class GoalTimeExpr { HOURLY, DAILY, WEEKLY, MONTHLY, YEARLY }

/**
 * A target for one period, like "at least 120 g of protein a day". [targetMetric] is the body
 * metric's name for BODY_METRIC goals and the encoded tags for TIME goals (see Goals.kt).
 * Server: TblUserGoal.
 */
data class Goal(
    val id: Long,
    val name: String,
    val targetValue: Double,
    val targetCol: GoalTargetColumn,
    val targetMetric: String,
    val aggregation: Aggregation,
    val comparison: GoalComparison,
    val timeExpr: GoalTimeExpr,
)

// Time

/** A tracked span of time. stopTime is 0 while it's still running. Server: TaggedTimespan. */
data class Timespan(
    val id: Long,
    val startTime: Long,
    val stopTime: Long,
    val note: String?,
    val tags: List<Tag>,
) {
    val isRunning get() = stopTime == 0L
}

// Body

data class BodyMetric(val id: Long, val name: String, val unit: String)

/** One body measurement session; values are keyed by BodyMetric id. Server: UserBodyLog. */
data class BodyLog(val id: Long, val userTime: Long, val values: Map<Long, Double>)

// Activity

/** Duration is in seconds. Server: ActivityWithTag. */
data class Activity(val id: Long, val name: String, val duration: Int, val tag: Tag)

/** Server: ReminderWithActivities. */
data class Reminder(
    val id: Long,
    val name: String,
    val enabled: Boolean,
    val intervalMinutes: Int,
    val isAlarm: Boolean,
    val activities: List<Activity>,
)
