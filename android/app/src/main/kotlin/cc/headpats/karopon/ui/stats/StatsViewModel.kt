package cc.headpats.karopon.ui.stats

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.BodyLog
import cc.headpats.karopon.model.BodyMetric
import cc.headpats.karopon.model.CalorieFormula
import cc.headpats.karopon.model.ChartData
import cc.headpats.karopon.model.ChartRange
import cc.headpats.karopon.model.ChartType
import cc.headpats.karopon.model.Dashboard
import cc.headpats.karopon.model.DashboardCard
import cc.headpats.karopon.model.DataRow
import cc.headpats.karopon.model.EventLog
import cc.headpats.karopon.model.Exercise
import cc.headpats.karopon.model.StatsGroupBy
import cc.headpats.karopon.model.StatsQuery
import cc.headpats.karopon.model.TimeRange
import cc.headpats.karopon.model.Timespan
import cc.headpats.karopon.model.bodyLogRows
import cc.headpats.karopon.model.buildBodyLogChart
import cc.headpats.karopon.model.buildEventLogChart
import cc.headpats.karopon.model.buildMacroChart
import cc.headpats.karopon.model.buildTimeChart
import cc.headpats.karopon.model.eventLogRows
import cc.headpats.karopon.model.exerciseLabels
import cc.headpats.karopon.model.exerciseRows
import cc.headpats.karopon.model.macroRows
import cc.headpats.karopon.model.parseRelativeTime
import cc.headpats.karopon.model.timeRows
import java.time.ZoneId
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

private const val STALE_AFTER_MS = 30_000L

// The web's colors per series, as theme roles (--color-c-<role>).
private val MACRO_COLORS = mapOf(
    "fat" to "pink", "carbs" to "yellow", "net_carbs" to "yellow", "fibre" to "blue", "protein" to "green", "calorie" to "red",
)
private val MACRO_UNITS = mapOf("fat" to "g", "carbs" to "g", "net_carbs" to "g", "fibre" to "g", "protein" to "g", "calorie" to "kcal")
private val EVENTLOG_COLORS = mapOf("blood_glucose" to "l-blue", "recommended_insulin_amount" to "red", "actual_insulin_taken" to "green")
private val EVENTLOG_UNITS = mapOf("blood_glucose" to "mmol/L", "recommended_insulin_amount" to "u", "actual_insulin_taken" to "u")

// Tags and metrics take colors in turn: the five base hues first, so small charts stay distinct.
private val PALETTE = listOf("", "l-", "d-").flatMap { tier -> listOf("red", "yellow", "green", "blue", "pink").map { tier + it } }

/**
 * Dashboards and what their cards chart. Cards set to use the server ("useNetwork") ask the
 * stats endpoints; the rest are built from the logs loaded here, within the same fetch limits
 * the web uses.
 */
class StatsViewModel(
    private val api: ApiClient,
    // The series name of an exercise that no longer exists, from its ID.
    private val deletedExerciseLabel: (Long) -> String,
) : ViewModel() {

    var dashboards by mutableStateOf<List<Dashboard>>(emptyList())
        private set

    /** Index of the dashboard showing. */
    var selected by mutableIntStateOf(0)

    private var eventLogs: List<EventLog> = emptyList()
    private var timespans: List<Timespan> = emptyList()
    private var bodyLogs: List<BodyLog> = emptyList()
    var bodyMetrics: List<BodyMetric> = emptyList()
        private set
    private var exercises: List<Exercise> = emptyList()
    private var formula = CalorieFormula.AUTO
    private var dayOffsetSeconds = 0L

    /** Bumped on every load, so charts rebuild from the new data. */
    var version by mutableLongStateOf(0L)
        private set

    var loaded by mutableStateOf(false)
        private set
    var loadError by mutableStateOf<Throwable?>(null)
        private set
    var refreshing by mutableStateOf(false)
        private set

    private var lastLoaded = 0L
    private var loadJob: Job? = null

    init {
        refresh()
    }

    fun refresh() {
        if (loadJob?.isActive == true) {
            return
        }
        loadJob = viewModelScope.launch {
            refreshing = true
            try {
                coroutineScope {
                    val me = api.getUser()
                    val d = async { api.getDashboards() }
                    val e = async { api.getEventLogs(me.eventHistoryFetchLimit) }
                    val t = async { api.getTimespans(me.timespanHistoryFetchLimit) }
                    val b = async { api.getBodyLogs() }
                    val m = async { api.getBodyMetrics() }
                    val x = async { api.getExercises() }
                    dashboards = d.await()
                    eventLogs = e.await()
                    timespans = t.await()
                    bodyLogs = b.await()
                    bodyMetrics = m.await()
                    exercises = x.await()
                    formula = me.calorieFormula
                    dayOffsetSeconds = me.dayTimeOffsetSeconds
                }
                selected = selected.coerceIn(0, maxOf(0, dashboards.lastIndex))
                loaded = true
                loadError = null
                lastLoaded = System.currentTimeMillis()
                version++
            } catch (e: Exception) {
                loadError = e
            } finally {
                refreshing = false
            }
        }
    }

    fun refreshIfStale() {
        if (System.currentTimeMillis() - lastLoaded > STALE_AFTER_MS) {
            refresh()
        }
    }

    /** What [card] shows for [range] grouped by [groupBy] (the web's DashboardCard data effect plus displayData). */
    suspend fun chartData(card: DashboardCard, range: TimeRange, groupBy: StatsGroupBy): ChartData {
        val type = card.type ?: return ChartData.Empty
        if (type == ChartType.EXERCISE) {
            return exerciseChartData(card, range, groupBy)
        }
        val labels = when (type) {
            ChartType.MACROS -> card.visibleMacros
            ChartType.EVENTLOGS -> card.visibleEventLogs
            ChartType.TIME -> card.selectedTags
            ChartType.BODYLOG -> card.selectedMetrics
            ChartType.EXERCISE -> error("exercise cards are built by exerciseChartData")
        }
        if (labels.isEmpty()) {
            return ChartData.Empty
        }
        val colors = when (type) {
            ChartType.MACROS -> labels.map { MACRO_COLORS[it] ?: "red" }
            ChartType.EVENTLOGS -> labels.map { EVENTLOG_COLORS[it] ?: "red" }
            else -> labels.indices.map { PALETTE[it % PALETTE.size] }
        }
        val units = when (type) {
            ChartType.MACROS -> labels.map { MACRO_UNITS[it].orEmpty() }
            ChartType.EVENTLOGS -> labels.map { EVENTLOG_UNITS[it].orEmpty() }
            ChartType.BODYLOG -> labels.map { name -> bodyMetrics.firstOrNull { it.name == name }?.unit.orEmpty() }
            ChartType.TIME -> labels.map { card.timeUnit.abbr }
            ChartType.EXERCISE -> error("exercise cards are built by exerciseChartData")
        }

        val rows: List<DataRow> = if (card.useNetwork) {
            val q = StatsQuery(range.rangeStart, range.rangeEnd, groupBy, range.aggregation, ZoneId.systemDefault().id)
            when (type) {
                ChartType.MACROS -> macroRows(api.getMacroStats(q), labels)
                ChartType.EVENTLOGS -> eventLogRows(api.getEventLogStats(q), labels)
                ChartType.TIME -> timeRows(api.getTimeStats(q, labels), labels)
                ChartType.BODYLOG -> bodyLogRows(api.getBodyLogStats(q, labels), labels)
                ChartType.EXERCISE -> error("exercise cards are built by exerciseChartData")
            }
        } else {
            val now = System.currentTimeMillis()
            val start = parseRelativeTime(range.rangeStart, dayOffsetSeconds, now) ?: return ChartData.Empty
            val end = parseRelativeTime(range.rangeEnd, dayOffsetSeconds, now) ?: return ChartData.Empty
            val r = ChartRange(start, end, groupBy, range.aggregation)
            when (type) {
                ChartType.MACROS -> buildMacroChart(eventLogs, r, formula, labels)
                ChartType.EVENTLOGS -> buildEventLogChart(eventLogs, r, labels)
                ChartType.TIME -> buildTimeChart(timespans, r, labels)
                ChartType.BODYLOG -> buildBodyLogChart(bodyLogs, bodyMetrics, r, labels)
                ChartType.EXERCISE -> error("exercise cards are built by exerciseChartData")
            }
        }
        // Time is built in hours; the card's unit scales it.
        val scaled = if (type == ChartType.TIME && card.timeUnit.scale != 1.0) {
            rows.map { row -> DataRow(row.x, DoubleArray(row.y.size) { row.y[it] * card.timeUnit.scale }) }
        } else {
            rows
        }
        return ChartData(labels, colors, units, scaled)
    }

    /**
     * An exercise card, one series per exercise ID. Always from the server, like the web, as
     * workout logs aren't loaded here.
     */
    private suspend fun exerciseChartData(card: DashboardCard, range: TimeRange, groupBy: StatsGroupBy): ChartData {
        val ids = card.selectedExercises
        if (ids.isEmpty()) {
            return ChartData.Empty
        }
        val labels = exerciseLabels(ids, exercises.associate { it.id to it.name }, deletedExerciseLabel)
        val colors = labels.indices.map { PALETTE[it % PALETTE.size] }
        val unit = if (card.showsTime) card.timeUnit.abbr else card.exerciseMeasure.unit
        val units = labels.map { unit }
        val q = StatsQuery(range.rangeStart, range.rangeEnd, groupBy, range.aggregation, ZoneId.systemDefault().id)
        val rows = exerciseRows(api.getExerciseStats(q, ids, card.exerciseMeasure), ids, card.exerciseMeasure)
        // Time is built in hours; the card's unit scales it.
        val scale = if (card.showsTime) card.timeUnit.scale else 1.0
        val scaled = if (scale == 1.0) rows else rows.map { row -> DataRow(row.x, DoubleArray(row.y.size) { row.y[it] * scale }) }
        return ChartData(labels, colors, units, scaled)
    }
}
