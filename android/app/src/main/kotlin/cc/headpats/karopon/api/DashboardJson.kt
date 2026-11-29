package cc.headpats.karopon.api

import cc.headpats.karopon.model.Aggregation
import cc.headpats.karopon.model.ChartType
import cc.headpats.karopon.model.ExerciseMeasure
import cc.headpats.karopon.model.Dashboard
import cc.headpats.karopon.model.DashboardCard
import cc.headpats.karopon.model.GraphStyle
import cc.headpats.karopon.model.StatsGroupBy
import cc.headpats.karopon.model.TimeRange
import cc.headpats.karopon.model.TimeUnit
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

// Dashboards: a TblUserDashboard row whose data is the web's DashboardCard[] as JSON
// (src/ui/src/pages/statspage/common.ts).

private fun JSONArray?.strings(): List<String> = if (this == null) emptyList() else (0 until length()).map { optString(it) }

private fun JSONArray?.longs(): List<Long> = if (this == null) emptyList() else (0 until length()).map { optLong(it) }

private fun parseRange(o: JSONObject) = TimeRange(
    name = o.optString("name"),
    rangeStart = o.optString("rangeStart"),
    rangeEnd = o.optString("rangeEnd"),
    groupBy = StatsGroupBy.entries.firstOrNull { it.name == o.optString("groupBy") } ?: StatsGroupBy.DAY,
    aggregation = Aggregation.entries.firstOrNull { it.name == o.optString("aggregationFunc") } ?: Aggregation.SUM,
)

private fun parseCard(o: JSONObject, index: Int) = DashboardCard(
    id = if (o.has("id")) o.optInt("id", index) else index,
    type = ChartType.from(o.optString("type")),
    title = o.optString("title"),
    visibleMacros = o.optJSONArray("visibleMacros").strings(),
    visibleEventLogs = o.optJSONArray("visibleEventLogs").strings(),
    selectedTags = o.optJSONArray("selectedTags").strings(),
    selectedMetrics = o.optJSONArray("selectedMetrics").strings(),
    selectedExercises = o.optJSONArray("selectedExercises").longs(),
    exerciseMeasure = ExerciseMeasure.from(o.optString("exerciseMeasure")),
    graphStyle = GraphStyle.from(o.optString("graphStyle")) ?: GraphStyle.LINE,
    hiddenLabels = o.optJSONArray("hiddenLabels").strings(),
    timeRanges = o.optJSONArray("timeRanges").objects().map(::parseRange),
    curTimeRange = o.optInt("curTimeRange", 0),
    useNetwork = o.optBoolean("useNetwork"),
    hideZeroValues = o.optBoolean("hideZeroValues"),
    hideValueLabels = o.optBoolean("hideValueLabels"),
    showYAxis = o.optBoolean("showYAxis"),
    // Like the web's CardTimeUnit: exercise cards without a unit show minutes, the rest hours.
    timeUnit = if (o.has("timeUnit")) {
        TimeUnit.from(o.optString("timeUnit"))
    } else if (o.optString("type") == ChartType.EXERCISE.json) {
        TimeUnit.MINUTES
    } else {
        TimeUnit.HOURS
    },
)

/** Parses a TblUserDashboard. Cards that can't be read leave the dashboard empty with [Dashboard.parseError] set, like the web. */
internal fun parseDashboard(o: JSONObject): Dashboard {
    val id = o.getLong("id")
    val name = o.optString("name")
    return try {
        val cards = JSONArray(o.optString("data")).objects().mapIndexed { i, c -> parseCard(c, i) }
        // Ids key the list, so make them unique like the web's NormalizeCardIds.
        val seen = mutableSetOf<Int>()
        var next = (cards.maxOfOrNull { it.id } ?: -1) + 1
        Dashboard(id, name, cards.map { if (seen.add(it.id)) it else it.copy(id = next++).also { c -> seen.add(c.id) } }, null)
    } catch (_: JSONException) {
        Dashboard(id, name, emptyList(), "Dashboard data is not a list of charts")
    }
}
