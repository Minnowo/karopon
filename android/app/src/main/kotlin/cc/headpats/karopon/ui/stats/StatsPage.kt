package cc.headpats.karopon.ui.stats

import android.content.Context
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.R
import cc.headpats.karopon.model.ChartData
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

private fun StatsGroupBy.label(context: Context): String = context.getString(
    when (this) {
        StatsGroupBy.SECOND -> R.string.stats_group_second
        StatsGroupBy.MINUTE -> R.string.stats_group_minute
        StatsGroupBy.HOUR -> R.string.stats_group_hour
        StatsGroupBy.DAY -> R.string.stats_group_day
        StatsGroupBy.WEEK -> R.string.stats_group_week
        StatsGroupBy.MONTH -> R.string.stats_group_month
        StatsGroupBy.YEAR -> R.string.stats_group_year
        StatsGroupBy.ONE -> R.string.stats_group_all
    },
)

/** How a card writes its values: one decimal, or the time unit's precision, or a duration for "mixed" time. */
private fun valueFormat(card: DashboardCard): ValueFormat {
    if (card.showsTime && card.timeUnit == TimeUnit.MIXED) {
        return ValueFormat { h -> formatDuration((h * 60).roundToLong() * 60_000) }
    }
    val precision = if (card.showsTime) card.timeUnit.precision else 1
    return ValueFormat { String.format(Locale.getDefault(), "%.${precision}f", it) }
}

/** What a screen reader hears for a chart: its kind, series, span and each series' range. */
private fun chartSummary(context: Context, style: GraphStyle, data: ChartData, cols: List<Int>, groupBy: StatsGroupBy, fmt: ValueFormat): String {
    val names = cols.joinToString(", ") { seriesName(context, data.labels[it]) }
    val span = when (data.rows.size) {
        1 -> xLabel(context, data.rows[0].x, groupBy)
        else -> context.resources.getQuantityString(
            R.plurals.stats_points_from_to,
            data.rows.size,
            data.rows.size,
            xLabel(context, data.rows.first().x, groupBy),
            xLabel(context, data.rows.last().x, groupBy),
        )
    }
    val ranges = cols.joinToString(". ") { k ->
        val values = data.rows.map { it.y[k] }
        val unit = data.units.getOrNull(k).orEmpty()
        context.getString(
            R.string.stats_series_range,
            seriesName(context, data.labels[k]),
            withUnit(fmt.format(values.min()), unit),
            withUnit(fmt.format(values.max()), unit),
        )
    }
    return context.getString(R.string.stats_chart_summary, context.getString(style.labelRes), names, span, ranges)
}

/** Dashboards of charts (the web's stats page). Viewing only for now; they're set up in the web app. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun StatsPage(baseUrl: String?, modifier: Modifier = Modifier) {
    if (baseUrl == null) {
        PageStatus(stringResource(R.string.stats_starting_server), modifier)
        return
    }
    // The view model outlives the activity, so it gets the application context, not the activity.
    val appContext = LocalContext.current.applicationContext
    val vm: StatsViewModel = viewModel(key = "stats:$baseUrl") {
        StatsViewModel(ApiClient(baseUrl)) { id -> appContext.getString(R.string.stats_deleted_exercise, id) }
    }
    LaunchedEffect(vm) { vm.refreshIfStale() }
    val snackbar = remember { SnackbarHostState() }
    val context = LocalContext.current

    LaunchedEffect(vm.loadError) {
        val error = vm.loadError
        if (error != null && vm.loaded) {
            snackbar.showSnackbar(errorText(context, error))
        }
    }

    Box(modifier = modifier.fillMaxSize()) {
        PullToRefreshBox(isRefreshing = vm.refreshing && vm.loaded, onRefresh = vm::refresh) {
            when {
                !vm.loaded && vm.loadError != null -> PageLoadFailed(errorText(context, vm.loadError!!), onRetry = vm::refresh)
                !vm.loaded -> PageStatus(stringResource(R.string.stats_loading), showProgress = true)
                vm.dashboards.isEmpty() -> PageStatus(stringResource(R.string.stats_no_dashboards))
                else -> {
                    val dashboard = vm.dashboards[vm.selected.coerceIn(0, vm.dashboards.lastIndex)]
                    LazyColumn(contentPadding = PaddingValues(start = 16.dp, top = 8.dp, end = 16.dp, bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
                        if (vm.dashboards.size > 1) {
                            item {
                                DropdownField(
                                    label = stringResource(R.string.stats_dashboard),
                                    options = vm.dashboards.indices.toList(),
                                    selected = vm.selected,
                                    optionLabel = { vm.dashboards[it].name },
                                    onSelect = { vm.selected = it },
                                    modifier = Modifier.fillMaxWidth(),
                                )
                            }
                        }
                        if (dashboard.unreadable) {
                            item { Text(stringResource(R.string.stats_dashboard_unreadable), color = MaterialTheme.colorScheme.error) }
                        }
                        if (dashboard.cards.isEmpty() && !dashboard.unreadable) {
                            item { Text(stringResource(R.string.stats_no_charts), style = MaterialTheme.typography.bodyLarge) }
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
@Composable
private fun CardView(vm: StatsViewModel, card: DashboardCard) {
    val context = LocalContext.current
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
                Text(stringResource(R.string.stats_unsupported_chart), style = MaterialTheme.typography.bodyMedium)
                return@Column
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                DropdownField(
                    label = stringResource(R.string.stats_range),
                    options = ranges.indices.toList(),
                    selected = rangeIndex,
                    optionLabel = { ranges[it].label(context) },
                    onSelect = {
                        rangeIndex = it
                        groupByOverride = null
                    },
                    modifier = Modifier.weight(1f),
                )
                // A pie adds up the whole range, so grouping doesn't change it.
                if (style != GraphStyle.PIE) {
                    DropdownField(
                        label = stringResource(R.string.stats_group_by),
                        options = StatsGroupBy.entries,
                        selected = groupBy,
                        optionLabel = { it.label(context) },
                        onSelect = { groupByOverride = it },
                        modifier = Modifier.weight(1f),
                    )
                }
            }
            DropdownField(
                label = stringResource(R.string.stats_chart),
                options = GraphStyle.entries,
                selected = style,
                optionLabel = { context.getString(it.labelRes) },
                onSelect = { style = it },
                modifier = Modifier.fillMaxWidth(),
            )

            when (val s = state) {
                ChartState.Loading -> Box(Modifier.fillMaxWidth().height(120.dp), contentAlignment = Alignment.Center) {
                    CircularProgressIndicator()
                }
                is ChartState.Failed -> Text(
                    stringResource(R.string.stats_chart_failed, errorText(context, s.error)),
                    color = MaterialTheme.colorScheme.error,
                )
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
    val context = LocalContext.current
    val cols = data.labels.indices.filter { data.labels[it] !in hidden }
    val options = ChartOptions(card.hideZeroValues, card.hideValueLabels, card.showYAxis)
    val empty = data.rows.isEmpty() || (style == GraphStyle.PIE && cols.sumOf { k -> data.rows.sumOf { it.y[k] } } == 0.0)

    if (empty) {
        Text(
            stringResource(R.string.stats_no_information),
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.primary,
            textAlign = TextAlign.Center,
            modifier = Modifier.fillMaxWidth().padding(16.dp),
        )
    } else if (cols.isEmpty()) {
        Text(stringResource(R.string.stats_all_hidden), style = MaterialTheme.typography.bodyMedium)
    } else {
        val summary = chartSummary(context, style, data, cols, groupBy, fmt)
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
                FilterChip(
                    selected = on,
                    onClick = { onHiddenChange(if (on) hidden + SUM_ROW_KEY else hidden - SUM_ROW_KEY) },
                    label = { Text(stringResource(R.string.stats_sum)) },
                )
            }
            data.labels.forEachIndexed { i, key ->
                val on = key !in hidden
                FilterChip(
                    selected = on,
                    onClick = { onHiddenChange(if (on) hidden + key else hidden - key) },
                    label = { Text(seriesName(context, key)) },
                    leadingIcon = { Box(Modifier.size(12.dp).background(colors[i], CircleShape)) },
                )
            }
        }
    }
}
