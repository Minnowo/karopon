package cc.headpats.karopon.model

import java.time.DayOfWeek
import java.time.Instant
import java.time.ZoneId
import java.time.temporal.ChronoUnit
import java.time.temporal.TemporalAdjusters
import kotlin.math.roundToLong

// Chart data for dashboard cards, ported from the web (src/ui/src/pages/statspage/data_build*.ts).
// The local builders bucket data already loaded on the device; the network ones shape the
// server's stats points. Values are in each series' own unit; time is in hours.

/** The start of the bucket [millis] falls in, in local time (the web's DateToGroupByBucket). */
fun bucketOf(groupBy: StatsGroupBy, millis: Long, zone: ZoneId = ZoneId.systemDefault()): Long {
    val t = Instant.ofEpochMilli(millis).atZone(zone)
    val start = when (groupBy) {
        StatsGroupBy.ONE -> return 0
        StatsGroupBy.SECOND -> t.truncatedTo(ChronoUnit.SECONDS)
        StatsGroupBy.MINUTE -> t.truncatedTo(ChronoUnit.MINUTES)
        StatsGroupBy.HOUR -> t.truncatedTo(ChronoUnit.HOURS)
        StatsGroupBy.DAY -> t.truncatedTo(ChronoUnit.DAYS)
        StatsGroupBy.WEEK -> t.truncatedTo(ChronoUnit.DAYS).with(TemporalAdjusters.previousOrSame(DayOfWeek.MONDAY))
        StatsGroupBy.MONTH -> t.truncatedTo(ChronoUnit.DAYS).withDayOfMonth(1)
        StatsGroupBy.YEAR -> t.truncatedTo(ChronoUnit.DAYS).withDayOfYear(1)
    }
    return start.toInstant().toEpochMilli()
}

/** One series in one bucket, aggregated as the web does: Sum, Avg (divided at the end), Min, Max. */
private class Acc {
    var n = 0
    var v = 0.0

    fun add(value: Double, agg: Aggregation) {
        when (agg) {
            Aggregation.SUM -> {
                n = 1
                v += value
            }
            Aggregation.AVG -> {
                n++
                v += value
            }
            Aggregation.MIN -> if (n == 0 || value < v) {
                n = 1
                v = value
            }
            Aggregation.MAX -> if (n == 0 || value > v) {
                n = 1
                v = value
            }
        }
    }

    fun result(agg: Aggregation) = if (agg == Aggregation.AVG && n > 0) v / n else v
}

/** Buckets (time, series index, value) samples into rows sorted by time. */
private class Buckets(private val series: Int, private val groupBy: StatsGroupBy, private val agg: Aggregation) {
    private val rows = sortedMapOf<Long, Array<Acc?>>()

    fun add(millis: Long, index: Int, value: Double) {
        val row = rows.getOrPut(bucketOf(groupBy, millis)) { arrayOfNulls(series) }
        (row[index] ?: Acc().also { row[index] = it }).add(value, agg)
    }

    fun rows() = rows.map { (x, accs) -> DataRow(x, DoubleArray(series) { accs[it]?.result(agg) ?: 0.0 }) }
}

/** Where a card's data comes from: the time range resolved, its grouping and aggregation. */
data class ChartRange(val startMs: Long, val endMs: Long, val groupBy: StatsGroupBy, val aggregation: Aggregation)

private fun macroValue(key: String, m: Macros, formula: CalorieFormula): Double = when (key) {
    "fat" -> m.fat
    "carbs" -> m.carb
    "net_carbs" -> m.netCarbs
    "fibre" -> m.fibre
    "protein" -> m.protein
    "calorie" -> m.calories(formula)
    else -> 0.0
}

fun buildMacroChart(logs: List<EventLog>, range: ChartRange, formula: CalorieFormula, series: List<String>): List<DataRow> {
    val b = Buckets(series.size, range.groupBy, range.aggregation)
    for (log in logs) {
        if (log.userTime < range.startMs || log.userTime > range.endMs) {
            continue
        }
        val m = log.macros
        series.forEachIndexed { i, key -> b.add(log.userTime, i, macroValue(key, m, formula)) }
    }
    return b.rows()
}

private fun eventLogValue(key: String, log: EventLog): Double = when (key) {
    "blood_glucose" -> log.bloodGlucose
    "recommended_insulin_amount" -> log.recommendedInsulinAmount
    "actual_insulin_taken" -> log.actualInsulinTaken
    else -> 0.0
}

fun buildEventLogChart(logs: List<EventLog>, range: ChartRange, series: List<String>): List<DataRow> {
    val b = Buckets(series.size, range.groupBy, range.aggregation)
    for (log in logs) {
        if (log.userTime < range.startMs || log.userTime > range.endMs) {
            continue
        }
        series.forEachIndexed { i, key -> b.add(log.userTime, i, eventLogValue(key, log)) }
    }
    return b.rows()
}

/** Hours on each selected tag, bucketed by when each timespan started. Running timers don't count. */
fun buildTimeChart(spans: List<Timespan>, range: ChartRange, tags: List<String>): List<DataRow> {
    val index = tags.withIndex().associate { it.value to it.index }
    val b = Buckets(tags.size, range.groupBy, range.aggregation)
    for (span in spans) {
        if (span.stopTime <= span.startTime || span.startTime < range.startMs || span.startTime > range.endMs) {
            continue
        }
        val hours = (span.stopTime - span.startTime) / 3_600_000.0
        span.tags.mapNotNull { index[it.toString()] }.distinct().forEach { b.add(span.startTime, it, hours) }
    }
    return b.rows()
}

/** Values of each selected metric (by name). */
fun buildBodyLogChart(logs: List<BodyLog>, metrics: List<BodyMetric>, range: ChartRange, names: List<String>): List<DataRow> {
    val nameById = metrics.associate { it.id to it.name }
    val index = names.withIndex().associate { it.value to it.index }
    val b = Buckets(names.size, range.groupBy, range.aggregation)
    for (log in logs) {
        if (log.userTime < range.startMs || log.userTime > range.endMs) {
            continue
        }
        for ((metricId, value) in log.values) {
            val i = nameById[metricId]?.let { index[it] } ?: continue
            b.add(log.userTime, i, value)
        }
    }
    return b.rows()
}

fun macroRows(points: List<MacroPoint>, series: List<String>): List<DataRow> = points.map { p ->
    val m = mapOf(
        "fat" to p.fat, "carbs" to p.carb, "net_carbs" to p.netCarb, "fibre" to p.fibre, "protein" to p.protein, "calorie" to p.calorie,
    )
    DataRow(p.bucket, DoubleArray(series.size) { m[series[it]] ?: 0.0 })
}

fun eventLogRows(points: List<EventLogPoint>, series: List<String>): List<DataRow> = points.map { p ->
    val m = mapOf(
        "blood_glucose" to p.bloodGlucose,
        "recommended_insulin_amount" to p.recommendedInsulinAmount,
        "actual_insulin_taken" to p.actualInsulinTaken,
    )
    DataRow(p.bucket, DoubleArray(series.size) { m[series[it]] ?: 0.0 })
}

/** One row per bucket, a column per label; [value] reads a point's value for its label. */
private fun <P> pivot(points: List<P>, labels: List<String>, bucket: (P) -> Long, label: (P) -> String, value: (P) -> Double): List<DataRow> {
    val index = labels.withIndex().associate { it.value to it.index }
    val rows = sortedMapOf<Long, DoubleArray>()
    for (p in points) {
        val row = rows.getOrPut(bucket(p)) { DoubleArray(labels.size) }
        index[label(p)]?.let { row[it] = value(p) }
    }
    return rows.map { (x, y) -> DataRow(x, y) }
}

/** Hours per tag, rounded to 2 decimals like the web. */
fun timeRows(points: List<TagDurationPoint>, tags: List<String>): List<DataRow> =
    pivot(points, tags, { it.bucket }, { it.tag }, { (it.durationMillis / 3_600_000.0 * 100).roundToLong() / 100.0 })

fun bodyLogRows(points: List<BodyMetricPoint>, names: List<String>): List<DataRow> =
    pivot(points, names, { it.bucket }, { it.metric }, { it.value })

/** A column per exercise ID. TIME comes in seconds and is turned into hours, like tag time, for the card's time unit to scale. */
fun exerciseRows(points: List<ExercisePoint>, exerciseIds: List<Long>, measure: ExerciseMeasure): List<DataRow> {
    val scale = if (measure == ExerciseMeasure.TIME) 1 / 3600.0 else 1.0
    return pivot(points, exerciseIds.map { it.toString() }, { it.bucket }, { it.exerciseId.toString() }, { it.value * scale })
}

/**
 * Series names for an exercise card, like the web's ExerciseLabels: labels key the legend and the
 * hidden series, so a deleted exercise, or a name used twice, gets its ID added.
 */
fun exerciseLabels(exerciseIds: List<Long>, names: Map<Long, String>, deletedLabel: (Long) -> String): List<String> {
    val counts = exerciseIds.mapNotNull { names[it] }.groupingBy { it }.eachCount()
    return exerciseIds.map { id ->
        val name = names[id]
        when {
            name == null -> deletedLabel(id)
            (counts[name] ?: 0) > 1 -> "$name (#$id)"
            else -> name
        }
    }
}
