package cc.headpats.karopon.model

// Mirrors of the stats endpoints' request and point types (src/ui/src/api/types_stats*.ts).

/** Time bucket size for stats. Server: database.GroupBy. */
enum class StatsGroupBy { SECOND, MINUTE, HOUR, DAY, WEEK, MONTH, YEAR, ONE }

/**
 * A stats range: [start] and [end] are relative time expressions like "now-0d" or "now+1w",
 * resolved by the server in [timezone] with the user's day start offset.
 */
data class StatsQuery(
    val start: String,
    val end: String,
    val groupBy: StatsGroupBy,
    val aggregate: Aggregation,
    val timezone: String,
)

/** Server: MacronutrientPoint. */
data class MacroPoint(
    val bucket: Long,
    val carb: Double,
    val netCarb: Double,
    val fat: Double,
    val fibre: Double,
    val protein: Double,
    val calorie: Double,
)

/** Server: EventLogPoint. */
data class EventLogPoint(
    val bucket: Long,
    val bloodGlucose: Double,
    val recommendedInsulinAmount: Double,
    val actualInsulinTaken: Double,
)

/** Server: BodyLogMetricPoint. */
data class BodyMetricPoint(val metric: String, val bucket: Long, val value: Double)

/** Server: ExercisePoint. [value] is in seconds for the TIME measure. */
data class ExercisePoint(val exerciseId: Long, val bucket: Long, val value: Double)

/** Server: TimespanTagDurationPoint. */
data class TagDurationPoint(val tag: String, val bucket: Long, val durationMillis: Long)
