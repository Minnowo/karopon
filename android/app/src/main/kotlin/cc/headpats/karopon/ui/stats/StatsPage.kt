package cc.headpats.karopon.ui.stats

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.background
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedCard
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.ChartData
import cc.headpats.karopon.model.ChartType
import cc.headpats.karopon.model.DashboardCard
import cc.headpats.karopon.model.GraphStyle
import cc.headpats.karopon.model.StatsGroupBy
import cc.headpats.karopon.model.TimeUnit
import cc.headpats.karopon.model.seriesName
import cc.headpats.karopon.ui.components.DropdownField
import cc.headpats.karopon.ui.components.PageLoadFailed
import cc.headpats.karopon.ui.components.PageStatus
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatDuration
import java.util.Locale
import kotlin.math.roundToLong

private const val NO_INFORMATION = "There is no information to show for this time range."

private fun StatsGroupBy.label() = name.lowercase().replaceFirstChar { it.uppercase() }.let { if (this == StatsGroupBy.ONE) "All together" else it }

/** How a card writes its values: one decimal, or the time unit's precision, or a duration for "mixed" time. */
private fun valueFormat(card: DashboardCard): ValueFormat {
    if (card.type == ChartType.TIME && card.timeUnit == TimeUnit.MIXED) {
        return ValueFormat { h -> formatDuration((h * 60).roundToLong() * 60_000) }
    }
    val precision = if (card.type == ChartType.TIME) card.timeUnit.precision else 1
    return ValueFormat { String.format(Locale.getDefault(), "%.${precision}f", it) }
}

/** What a screen reader hears for a chart: its kind, series, span and each series' range. */
private fun chartSummary(style: GraphStyle, data: ChartData, cols: List<Int>, groupBy: StatsGroupBy, fmt: ValueFormat): String {
    val names = cols.joinToString(", ") { seriesName(data.labels[it]) }
    val span = when (data.rows.size) {
        1 -> xLabel(data.rows[0].x, groupBy)
        else -> "${data.rows.size} points from ${xLabel(data.rows.first().x, groupBy)} to ${xLabel(data.rows.last().x, groupBy)}"
    }
    val ranges = cols.joinToString(". ") { k ->
        val values = data.rows.map { it.y[k] }
        val unit = data.units.getOrNull(k).orEmpty()
        "${seriesName(data.labels[k])} from ${withUnit(fmt.format(values.min()), unit)} to ${withUnit(fmt.format(values.max()), unit)}"
    }
    return "${style.label} chart of $names, $span. $ranges. Choose Table to hear every value."
}

/** Dashboards of charts (the web's stats page). Viewing only for now; they're set up in the web app. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun StatsPage(baseUrl: String?, modifier: Modifier = Modifier) {
    if (baseUrl == null) {
        PageStatus("Starting the server...", modifier)
        return
    }
    val vm: StatsViewModel = viewModel(key = "stats:$baseUrl") { StatsViewModel(ApiClient(baseUrl)) }
    LaunchedEffect(vm) { vm.refreshIfStale() }
    val snackbar = remember { SnackbarHostState() }

    LaunchedEffect(vm.loadError) {
        val error = vm.loadError
        if (error != null && vm.loaded) {
            snackbar.showSnackbar(errorText(error))
        }
    }

    Box(modifier = modifier.fillMaxSize()) {
        PullToRefreshBox(isRefreshing = vm.refreshing && vm.loaded, onRefresh = vm::refresh) {
            when {
                !vm.loaded && vm.loadError != null -> PageLoadFailed(errorText(vm.loadError!!), onRetry = vm::refresh)
                !vm.loaded -> PageStatus("Loading...", showProgress = true)
                vm.dashboards.isEmpty() -> PageStatus("No dashboards yet. Create one on the web app's Stats page; it shows here too.")
                else -> {
                    val dashboard = vm.dashboards[vm.selected.coerceIn(0, vm.dashboards.lastIndex)]
                    LazyColumn(contentPadding = PaddingValues(start = 16.dp, top = 8.dp, end = 16.dp, bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
                        if (vm.dashboards.size > 1) {
                            item {
                                DropdownField(
                                    label = "Dashboard",
                                    options = vm.dashboards.indices.toList(),
                                    selected = vm.selected,
                                    optionLabel = { vm.dashboards[it].name },
                                    onSelect = { vm.selected = it },
                                    modifier = Modifier.fillMaxWidth(),
                                )
                            }
                        }
                        dashboard.parseError?.let { error ->
                            item { Text(error, color = MaterialTheme.colorScheme.error) }
                        }
                        if (dashboard.cards.isEmpty() && dashboard.parseError == null) {
                            item { Text("This dashboard has no charts.", style = MaterialTheme.typography.bodyLarge) }
                        }
                        items(dashboard.cards, key = { "${dashboard.id}-${it.id}" }) { card ->
                            CardView(vm, card)
                        }
                    }
                }
            }
        }
        SnackbarHost(snackbar, modifier = Modifier.align(Alignment.BottomCenter))
    }
}

/** The result of building a card's chart. */
private sealed interface ChartState {
    data object Loading : ChartState
    data class Ready(val data: ChartData) : ChartState
    data class Failed(val error: Throwable) : ChartState
}

/**
 * One chart with its controls (the web's DashboardCardComponent, minus editing). The range,
 * grouping, style and hidden series can be changed while looking, but aren't saved, like the web.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun CardView(vm: StatsViewModel, card: DashboardCard) {
    val ranges = card.ranges
    var rangeIndex by remember(card) { mutableStateOf(card.curTimeRange.coerceIn(0, ranges.lastIndex)) }
    var groupByOverride by remember(card) { mutableStateOf<StatsGroupBy?>(null) }
    var style by remember(card) { mutableStateOf(card.graphStyle) }
    var hidden by remember(card) { mutableStateOf(card.hiddenLabels.toSet()) }
    val range = ranges[rangeIndex]
    val groupBy = groupByOverride ?: range.groupBy
    val fmt = remember(card) { valueFormat(card) }

    val state by produceState<ChartState>(ChartState.Loading, card, range, groupBy, vm.version) {
        value = ChartState.Loading
        value = try {
            ChartState.Ready(vm.chartData(card, range, groupBy))
        } catch (e: Exception) {
            ChartState.Failed(e)
        }
    }

    OutlinedCard(modifier = Modifier.fillMaxWidth()) {
        Column(modifier = Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(card.title, style = MaterialTheme.typography.titleMedium, modifier = Modifier.semantics { heading() })
            if (card.type == null) {
                Text("This kind of chart isn't supported in the app yet.", style = MaterialTheme.typography.bodyMedium)
                return@Column
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                DropdownField(
                    label = "Range",
                    options = ranges.indices.toList(),
                    selected = rangeIndex,
                    optionLabel = { ranges[it].name },
                    onSelect = {
                        rangeIndex = it
                        groupByOverride = null
                    },
                    modifier = Modifier.weight(1f),
                )
                // A pie adds up the whole range, so grouping doesn't change it.
                if (style != GraphStyle.PIE) {
                    DropdownField(
                        label = "Group by",
                        options = StatsGroupBy.entries,
                        selected = groupBy,
                        optionLabel = { it.label() },
                        onSelect = { groupByOverride = it },
                        modifier = Modifier.weight(1f),
                    )
                }
            }
            SingleChoiceSegmentedButtonRow(modifier = Modifier.fillMaxWidth()) {
                GraphStyle.entries.forEachIndexed { i, s ->
                    SegmentedButton(
                        selected = s == style,
                        onClick = { style = s },
                        shape = SegmentedButtonDefaults.itemShape(i, GraphStyle.entries.size),
                    ) { Text(s.label) }
                }
            }

            when (val s = state) {
                ChartState.Loading -> Box(Modifier.fillMaxWidth().height(120.dp), contentAlignment = Alignment.Center) {
                    CircularProgressIndicator()
                }
                is ChartState.Failed -> Text("Couldn't load this chart: ${errorText(s.error)}", color = MaterialTheme.colorScheme.error)
                is ChartState.Ready -> Chart(s.data, card, style, groupBy, fmt, hidden, onHiddenChange = { hidden = it })
            }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Chart(
    data: ChartData,
    card: DashboardCard,
    style: GraphStyle,
    groupBy: StatsGroupBy,
    fmt: ValueFormat,
    hidden: Set<String>,
    onHiddenChange: (Set<String>) -> Unit,
) {
    val cols = data.labels.indices.filter { data.labels[it] !in hidden }
    val options = ChartOptions(card.hideZeroValues, card.hideValueLabels, card.showYAxis)
    val empty = data.rows.isEmpty() || (style == GraphStyle.PIE && cols.sumOf { k -> data.rows.sumOf { it.y[k] } } == 0.0)

    if (empty) {
        Text(
            NO_INFORMATION,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.primary,
            textAlign = TextAlign.Center,
            modifier = Modifier.fillMaxWidth().padding(16.dp),
        )
    } else if (cols.isEmpty()) {
        Text("Every series is hidden. Turn one back on below.", style = MaterialTheme.typography.bodyMedium)
    } else {
        val summary = chartSummary(style, data, cols, groupBy, fmt)
        when (style) {
            GraphStyle.LINE -> LineChart(data, cols, groupBy, fmt, options, summary)
            GraphStyle.BAR -> StackedBarChart(data, cols, groupBy, fmt, options, summary)
            GraphStyle.PIE -> PieChart(data, cols, fmt, summary)
            GraphStyle.TABLE -> ChartTable(data, cols, groupBy, fmt, options, showSum = cols.size >= 2 && SUM_ROW_KEY !in hidden)
        }
    }

    if (data.labels.isNotEmpty()) {
        val colors = seriesColors(data)
        // Series toggles: hiding one redraws the chart without it, like clicking the web's legend.
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.padding(top = 4.dp)) {
            if (style == GraphStyle.TABLE && data.labels.size >= 2) {
                val on = SUM_ROW_KEY !in hidden
                FilterChip(selected = on, onClick = { onHiddenChange(if (on) hidden + SUM_ROW_KEY else hidden - SUM_ROW_KEY) }, label = { Text("Sum") })
            }
            data.labels.forEachIndexed { i, key ->
                val on = key !in hidden
                FilterChip(
                    selected = on,
                    onClick = { onHiddenChange(if (on) hidden + key else hidden - key) },
                    label = { Text(seriesName(key)) },
                    leadingIcon = { Box(Modifier.size(12.dp).background(colors[i], CircleShape)) },
                )
            }
        }
    }
}
