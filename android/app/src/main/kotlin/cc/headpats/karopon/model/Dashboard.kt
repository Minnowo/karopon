package cc.headpats.karopon.model

import android.content.Context
import androidx.annotation.StringRes
import cc.headpats.karopon.R

// Stats dashboards, ported from the web (src/ui/src/pages/statspage/common.ts). A dashboard's
// cards are a JSON blob the server stores as is.

/** What a card charts. Serialized lowercase. */
enum class ChartType(val json: String) {
    MACROS("macros"),
    EVENTLOGS("eventlogs"),
    BODYLOG("bodylog"),
    TIME("time"),
    EXERCISE("exercise"),
    ;

    companion object {
        fun from(json: String) = entries.firstOrNull { it.json == json }
    }
}

/** What an exercise card shows for each step of a saved workout run. Server: ExerciseMeasure. */
enum class ExerciseMeasure(val json: String, val unit: String) {
    // Sent as seconds; shown in the card's time unit, so it has no unit of its own.
    TIME("TIME", ""),
    REPS("REPS", "reps"),
    // Steps can be logged in any unit, so weight and volume have none.
    WEIGHT("WEIGHT", ""),
    VOLUME("VOLUME", ""),
    ;

    companion object {
        fun from(json: String) = entries.firstOrNull { it.json == json } ?: TIME
    }
}

enum class GraphStyle(val json: String, @StringRes val labelRes: Int) {
    LINE("line", R.string.stats_graph_line),
    BAR("bar", R.string.stats_graph_bar),
    TABLE("table", R.string.stats_graph_table),
    PIE("pie", R.string.stats_graph_pie),
    ;

    companion object {
        fun from(json: String) = entries.firstOrNull { it.json == json }
    }
}

/** How a time card shows durations. The builders work in hours. */
enum class TimeUnit(val json: String, val abbr: String, val scale: Double, val precision: Int) {
    HOURS("hours", "h", 1.0, 2),
    MINUTES("minutes", "min", 60.0, 0),
    DAYS("days", "d", 1 / 24.0, 2),
    // Shown as a duration ("1h 05m") rather than a number.
    MIXED("mixed", "", 1.0, 2),
    ;

    companion object {
        fun from(json: String) = entries.firstOrNull { it.json == json } ?: HOURS
    }
}

/**
 * A named range of relative time expressions, like "7 days" = now-7d to now+1d by day. A range
 * the user named carries [name]; the built-in ones carry [nameRes] and an empty [name].
 */
data class TimeRange(
    val name: String,
    val rangeStart: String,
    val rangeEnd: String,
    val groupBy: StatsGroupBy,
    val aggregation: Aggregation,
    @StringRes val nameRes: Int? = null,
) {
    fun label(context: Context): String = nameRes?.let { context.getString(it) } ?: name
}

/** The web's CommonRanges, used when a card has none. */
val CommonRanges = listOf(
    TimeRange("", "now-24h", "now+24h", StatsGroupBy.MINUTE, Aggregation.SUM, R.string.stats_range_24_hours),
    TimeRange("", "now-7d", "now+1d", StatsGroupBy.DAY, Aggregation.SUM, R.string.stats_range_7_days),
    TimeRange("", "now-28d", "now+1d", StatsGroupBy.DAY, Aggregation.SUM, R.string.stats_range_28_days),
)

/**
 * One chart on a dashboard. Series are keyed as the web stores them: macro and event log keys
 * like "net_carbs", "namespace:name" tags, and body metric names. [type] is null for a type
 * this build doesn't know.
 */
data class DashboardCard(
    val id: Int,
    val type: ChartType?,
    val title: String,
    val visibleMacros: List<String>,
    val visibleEventLogs: List<String>,
    val selectedTags: List<String>,
    val selectedMetrics: List<String>,
    // Exercise cards: exercise IDs, one series each, and what to show for them.
    val selectedExercises: List<Long>,
    val exerciseMeasure: ExerciseMeasure,
    val graphStyle: GraphStyle,
    val hiddenLabels: List<String>,
    val timeRanges: List<TimeRange>,
    val curTimeRange: Int,
    val useNetwork: Boolean,
    val hideZeroValues: Boolean,
    val hideValueLabels: Boolean,
    val showYAxis: Boolean,
    val timeUnit: TimeUnit,
) {
    /** True when the values are durations, which [timeUnit] scales and formats. */
    val showsTime get() = type == ChartType.TIME || (type == ChartType.EXERCISE && exerciseMeasure == ExerciseMeasure.TIME)

    /** The card's ranges, or the common ones when it has none. */
    val ranges get() = timeRanges.ifEmpty { CommonRanges }
}

/** Server: TblUserDashboard, with its cards parsed. [unreadable] is set when they couldn't be. */
data class Dashboard(val id: Long, val name: String, val cards: List<DashboardCard>, val unreadable: Boolean)

/** One bucket of a chart: the time and a value per series. */
data class DataRow(val x: Long, val y: DoubleArray)

/** A chart's series and rows. labels[i], colors[i] and units[i] describe row.y[i]. Colors are web theme roles like "pink". */
data class ChartData(
    val labels: List<String>,
    val colors: List<String>,
    val units: List<String>,
    val rows: List<DataRow>,
) {
    companion object {
        val Empty = ChartData(emptyList(), emptyList(), emptyList(), emptyList())
    }
}

/** Display names for the web's series keys; tags and metric names show as they are. */
fun seriesName(context: Context, key: String): String = when (key) {
    "fat" -> context.getString(R.string.stats_series_fat)
    "carbs" -> context.getString(R.string.stats_series_carbs)
    "net_carbs" -> context.getString(R.string.stats_series_net_carbs)
    "fibre" -> context.getString(R.string.stats_series_fibre)
    "protein" -> context.getString(R.string.stats_series_protein)
    "calorie" -> context.getString(R.string.stats_series_calories)
    "blood_glucose" -> context.getString(R.string.stats_series_blood_glucose)
    "recommended_insulin_amount" -> context.getString(R.string.stats_series_recommended_insulin)
    "actual_insulin_taken" -> context.getString(R.string.stats_series_insulin_taken)
    else -> key
}
