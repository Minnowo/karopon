package cc.headpats.karopon.ui.body

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedCard
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import cc.headpats.karopon.R
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.BodyLog
import cc.headpats.karopon.model.BodyMetric
import cc.headpats.karopon.ui.components.ConfirmDialog
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.components.PageLoadFailed
import cc.headpats.karopon.ui.components.PageStatus
import cc.headpats.karopon.ui.components.SectionHeader
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatTime
import kotlinx.coroutines.launch
import kotlin.math.abs

/** The Body page's ViewModel, shared with the Body metrics screen. */
@Composable
fun bodyViewModel(baseUrl: String): BodyViewModel = viewModel(key = "body:$baseUrl") { BodyViewModel(ApiClient(baseUrl)) }

/** A body log being created, copied or edited. */
private data class LogEdit(val log: BodyLog, val isNew: Boolean)

/**
 * Latest measurements with the change since the one before, and every body log (the web's body
 * page). [onManageMetrics] opens the Body metrics screen. [baseUrl] is null while the server starts.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun BodyPage(baseUrl: String?, onManageMetrics: () -> Unit, modifier: Modifier = Modifier) {
    val context = LocalContext.current
    if (baseUrl == null) {
        PageStatus(stringResource(R.string.food_starting_server), modifier)
        return
    }
    val vm = bodyViewModel(baseUrl)
    LaunchedEffect(vm) { vm.refreshIfStale() }

    var edit by remember { mutableStateOf<LogEdit?>(null) }
    var deleting by remember { mutableStateOf<BodyLog?>(null) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()
    val newLogLabel = stringResource(R.string.body_new_log)
    val copyLabel = stringResource(R.string.food_copy)
    val editLabel = stringResource(R.string.common_edit)
    val deleteLabel = stringResource(R.string.common_delete)

    LaunchedEffect(vm.loadError) {
        val error = vm.loadError
        if (error != null && vm.loaded) {
            snackbar.showSnackbar(errorText(context, error))
        }
    }

    fun newLog(from: BodyLog? = null) {
        edit = LogEdit(BodyLog(0, System.currentTimeMillis(), from?.values.orEmpty()), isNew = true)
    }

    Box(modifier = modifier.fillMaxSize()) {
        PullToRefreshBox(isRefreshing = vm.refreshing && vm.loaded, onRefresh = vm::refresh) {
            when {
                !vm.loaded && vm.loadError != null -> PageLoadFailed(errorText(context, vm.loadError!!), onRetry = vm::refresh)
                !vm.loaded -> PageStatus(stringResource(R.string.food_loading), showProgress = true)
                vm.metrics.isEmpty() -> NoMetrics(onManageMetrics)
                else -> LazyColumn(contentPadding = PaddingValues(bottom = 88.dp)) {
                    item {
                        OutlinedButton(onClick = onManageMetrics, modifier = Modifier.padding(start = 16.dp, top = 8.dp)) {
                            Icon(Icons.Filled.Edit, contentDescription = null, modifier = Modifier.padding(end = 8.dp))
                            Text(stringResource(R.string.home_menu_body_metrics))
                        }
                    }
                    if (vm.logs.isNotEmpty()) {
                        item { SectionHeader(stringResource(R.string.body_latest)) }
                        item { LatestCards(vm.metrics, vm.logs) }
                    }
                    item { SectionHeader(stringResource(R.string.time_section_history)) }
                    if (vm.logs.isEmpty()) {
                        item {
                            Text(
                                stringResource(R.string.body_none_yet),
                                style = MaterialTheme.typography.bodyLarge,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.padding(horizontal = 16.dp),
                            )
                        }
                    }
                    items(vm.logs, key = { it.id }) { log ->
                        BodyLogItem(
                            log = log,
                            metrics = vm.metrics,
                            onEdit = { edit = LogEdit(log, isNew = false) },
                            actions = listOf(
                                MenuAction(copyLabel) { newLog(from = log) },
                                MenuAction(editLabel) { edit = LogEdit(log, isNew = false) },
                                MenuAction(deleteLabel, destructive = true) { deleting = log },
                            ),
                        )
                    }
                }
            }
        }

        if (vm.loaded && vm.metrics.isNotEmpty()) {
            ExtendedFloatingActionButton(
                text = { Text(newLogLabel) },
                icon = { Icon(Icons.Filled.Add, contentDescription = null) },
                onClick = { newLog() },
                modifier = Modifier
                    .align(Alignment.BottomEnd)
                    .padding(16.dp)
                    .semantics { contentDescription = newLogLabel },
            )
        }
        SnackbarHost(snackbar, modifier = Modifier.align(Alignment.BottomCenter))
    }

    edit?.let { current ->
        BodyLogEditorDialog(
            title = if (current.isNew) newLogLabel else stringResource(R.string.body_edit_log),
            actionLabel = if (current.isNew) stringResource(R.string.food_create) else stringResource(R.string.common_save),
            initial = current.log,
            metrics = vm.metrics,
            onSave = { if (current.isNew) vm.createLog(it) else vm.updateLog(it) },
            onDismiss = { edit = null },
        )
    }
    deleting?.let { log ->
        ConfirmDialog(
            message = stringResource(R.string.body_delete_log_message, formatTime(context, log.userTime)),
            confirmLabel = deleteLabel,
            onConfirm = {
                deleting = null
                scope.launch {
                    try {
                        vm.deleteLog(log)
                    } catch (e: Exception) {
                        snackbar.showSnackbar(errorText(context, e))
                    }
                }
            },
            onDismiss = { deleting = null },
        )
    }
}

/** No metrics means nothing to measure, so point at the metrics screen. */
@Composable
private fun NoMetrics(onManageMetrics: () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(32.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically),
    ) {
        Text(
            stringResource(R.string.body_choose_metrics),
            style = MaterialTheme.typography.bodyLarge,
            textAlign = TextAlign.Center,
        )
        Button(onClick = onManageMetrics) { Text(stringResource(R.string.body_add_metrics)) }
    }
}

/** Two cards per row, for each metric that has a value. A grid rather than a scrolling row, so it doesn't fight the pager. */
@Composable
private fun LatestCards(metrics: List<BodyMetric>, logs: List<BodyLog>) {
    val shown = metrics.mapNotNull { metric ->
        // Most recent log that has this metric, and the one before it.
        val values = logs.mapNotNull { it.values[metric.id] }
        values.firstOrNull()?.let { Triple(metric, it, values.getOrNull(1)) }
    }
    Column(modifier = Modifier.padding(horizontal = 16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        shown.chunked(2).forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                row.forEach { (metric, latest, previous) -> MetricCard(metric, latest, previous, Modifier.weight(1f)) }
                if (row.size == 1) {
                    Spacer(Modifier.weight(1f))
                }
            }
        }
    }
}

@Composable
private fun MetricCard(metric: BodyMetric, latest: Double, previous: Double?, modifier: Modifier) {
    val context = LocalContext.current
    // Rounded like the values, so float noise doesn't show as "+0".
    val change = previous?.let { Math.round((latest - it) * 1000) / 1000.0 }
    val changeText = when {
        change == null -> null
        change == 0.0 -> context.getString(R.string.body_change_none)
        change > 0 -> "+${formatMeasurement(change, metric)}"
        else -> formatMeasurement(change, metric)
    }
    val latestText = formatMeasurement(latest, metric)
    val spoken = when {
        change == null -> context.getString(R.string.body_spoken_value, metric.name, latestText)
        change == 0.0 -> context.getString(R.string.body_spoken_no_change, metric.name, latestText)
        change > 0 -> context.getString(R.string.body_spoken_up, metric.name, latestText, formatMeasurement(change, metric))
        else -> context.getString(R.string.body_spoken_down, metric.name, latestText, formatMeasurement(abs(change), metric))
    }

    OutlinedCard(modifier = modifier.clearAndSetSemantics { contentDescription = spoken }) {
        Column(modifier = Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(metric.name, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
            Row(verticalAlignment = Alignment.Bottom) {
                Text(formatMeasurement(latest), style = MaterialTheme.typography.headlineSmall)
                if (metric.unit.isNotEmpty()) {
                    Text(
                        metric.unit,
                        style = MaterialTheme.typography.labelLarge,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(start = 4.dp, bottom = 3.dp),
                    )
                }
            }
            Text(
                changeText ?: stringResource(R.string.body_first_entry),
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun BodyLogItem(log: BodyLog, metrics: List<BodyMetric>, onEdit: () -> Unit, actions: List<MenuAction>) {
    val context = LocalContext.current
    val rows = metrics.mapNotNull { m -> log.values[m.id]?.let { m to it } }
    ListItem(
        headlineContent = { Text(formatTime(context, log.userTime)) },
        supportingContent = {
            if (rows.isEmpty()) {
                Text(stringResource(R.string.body_no_metrics_recorded))
            } else {
                Column {
                    rows.forEach { (metric, value) ->
                        Row(modifier = Modifier.fillMaxWidth()) {
                            Text(metric.name, modifier = Modifier.weight(1f))
                            Text(formatMeasurement(value, metric))
                        }
                    }
                }
            }
        },
        trailingContent = { OverflowMenu(stringResource(R.string.body_log_actions_for, formatTime(context, log.userTime)), actions) },
        modifier = Modifier.clickable(onClickLabel = stringResource(R.string.common_edit), onClick = onEdit),
    )
}
