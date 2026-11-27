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
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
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
    if (baseUrl == null) {
        PageStatus("Starting the server...", modifier)
        return
    }
    val vm = bodyViewModel(baseUrl)
    LaunchedEffect(vm) { vm.refreshIfStale() }

    var edit by remember { mutableStateOf<LogEdit?>(null) }
    var deleting by remember { mutableStateOf<BodyLog?>(null) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()

    LaunchedEffect(vm.loadError) {
        val error = vm.loadError
        if (error != null && vm.loaded) {
            snackbar.showSnackbar(errorText(error))
        }
    }

    fun newLog(from: BodyLog? = null) {
        edit = LogEdit(BodyLog(0, System.currentTimeMillis(), from?.values.orEmpty()), isNew = true)
    }

    Box(modifier = modifier.fillMaxSize()) {
        PullToRefreshBox(isRefreshing = vm.refreshing && vm.loaded, onRefresh = vm::refresh) {
            when {
                !vm.loaded && vm.loadError != null -> PageLoadFailed(errorText(vm.loadError!!), onRetry = vm::refresh)
                !vm.loaded -> PageStatus("Loading...", showProgress = true)
                vm.metrics.isEmpty() -> NoMetrics(onManageMetrics)
                else -> LazyColumn(contentPadding = PaddingValues(bottom = 88.dp)) {
                    item {
                        OutlinedButton(onClick = onManageMetrics, modifier = Modifier.padding(start = 16.dp, top = 8.dp)) {
                            Icon(Icons.Filled.Edit, contentDescription = null, modifier = Modifier.padding(end = 8.dp))
                            Text("Body metrics")
                        }
                    }
                    if (vm.logs.isNotEmpty()) {
                        item { SectionHeader("Latest") }
                        item { LatestCards(vm.metrics, vm.logs) }
                    }
                    item { SectionHeader("History") }
                    if (vm.logs.isEmpty()) {
                        item {
                            Text(
                                "Nothing measured yet.",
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
                                MenuAction("Copy") { newLog(from = log) },
                                MenuAction("Edit") { edit = LogEdit(log, isNew = false) },
                                MenuAction("Delete", destructive = true) { deleting = log },
                            ),
                        )
                    }
                }
            }
        }

        if (vm.loaded && vm.metrics.isNotEmpty()) {
            ExtendedFloatingActionButton(
                text = { Text("New body log") },
                icon = { Icon(Icons.Filled.Add, contentDescription = null) },
                onClick = { newLog() },
                modifier = Modifier
                    .align(Alignment.BottomEnd)
                    .padding(16.dp)
                    .semantics { contentDescription = "New body log" },
            )
        }
        SnackbarHost(snackbar, modifier = Modifier.align(Alignment.BottomCenter))
    }

    edit?.let { current ->
        BodyLogEditorDialog(
            title = if (current.isNew) "New body log" else "Edit body log",
            actionLabel = if (current.isNew) "Create" else "Save",
            initial = current.log,
            metrics = vm.metrics,
            onSave = { if (current.isNew) vm.createLog(it) else vm.updateLog(it) },
            onDismiss = { edit = null },
        )
    }
    deleting?.let { log ->
        ConfirmDialog(
            message = "Delete the body log from ${formatTime(log.userTime)}?",
            confirmLabel = "Delete",
            onConfirm = {
                deleting = null
                scope.launch {
                    try {
                        vm.deleteLog(log)
                    } catch (e: Exception) {
                        snackbar.showSnackbar(errorText(e))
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
            "Choose what to measure first, like weight or waist size.",
            style = MaterialTheme.typography.bodyLarge,
            textAlign = TextAlign.Center,
        )
        Button(onClick = onManageMetrics) { Text("Add body metrics") }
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
    // Rounded like the values, so float noise doesn't show as "+0".
    val change = previous?.let { Math.round((latest - it) * 1000) / 1000.0 }
    val changeText = when {
        change == null -> null
        change == 0.0 -> "No change"
        change > 0 -> "+${formatMeasurement(change, metric)}"
        else -> formatMeasurement(change, metric)
    }
    val spoken = buildString {
        append("${metric.name}, ${formatMeasurement(latest, metric)}")
        when {
            change == null -> {}
            change == 0.0 -> append(", no change")
            change > 0 -> append(", up ${formatMeasurement(change, metric)}")
            else -> append(", down ${formatMeasurement(abs(change), metric)}")
        }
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
                changeText ?: "First entry",
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}

@Composable
private fun BodyLogItem(log: BodyLog, metrics: List<BodyMetric>, onEdit: () -> Unit, actions: List<MenuAction>) {
    val rows = metrics.mapNotNull { m -> log.values[m.id]?.let { m to it } }
    ListItem(
        headlineContent = { Text(formatTime(log.userTime)) },
        supportingContent = {
            if (rows.isEmpty()) {
                Text("No metrics recorded")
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
        trailingContent = { OverflowMenu("Actions for body log ${formatTime(log.userTime)}", actions) },
        modifier = Modifier.clickable(onClickLabel = "Edit", onClick = onEdit),
    )
}
