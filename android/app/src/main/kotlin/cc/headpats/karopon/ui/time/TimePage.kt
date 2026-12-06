package cc.headpats.karopon.ui.time

import android.content.Context
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import cc.headpats.karopon.R
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.Timespan
import cc.headpats.karopon.ui.components.ConfirmDialog
import cc.headpats.karopon.ui.components.PageLoadFailed
import cc.headpats.karopon.ui.components.PageStatus
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.components.SectionHeader
import cc.headpats.karopon.ui.components.TagChip
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatClock
import cc.headpats.karopon.ui.components.formatDuration
import cc.headpats.karopon.ui.components.formatTime
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/** The Time page's ViewModel, shared with the Tags screen. */
@Composable
fun timeViewModel(baseUrl: String): TimeViewModel = viewModel(key = "time:$baseUrl") { TimeViewModel(ApiClient(baseUrl)) }

/** Edits in progress: a new timer, or an existing one. */
private data class TimerEdit(val original: Timespan?)

/** Running and past timers (the web's time page), from the server at [baseUrl]; null while it starts. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TimePage(baseUrl: String?, modifier: Modifier = Modifier) {
    if (baseUrl == null) {
        PageStatus(stringResource(R.string.time_starting_server), modifier)
        return
    }
    val vm = timeViewModel(baseUrl)
    LaunchedEffect(vm) { vm.refreshIfStale() }

    var edit by remember { mutableStateOf<TimerEdit?>(null) }
    var deleting by remember { mutableStateOf<Timespan?>(null) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()
    val colors = vm.colorMap
    val context = LocalContext.current

    LaunchedEffect(vm.loadError) {
        val error = vm.loadError
        if (error != null && vm.loaded) {
            snackbar.showSnackbar(errorText(context, error))
        }
    }

    fun run(action: suspend () -> Unit) {
        scope.launch {
            try {
                action()
            } catch (e: Exception) {
                snackbar.showSnackbar(errorText(context, e))
            }
        }
    }

    fun actions(span: Timespan) = listOf(
        MenuAction(context.getString(R.string.time_continue)) { run { vm.continueTimer(span) } },
        MenuAction(context.getString(R.string.common_edit)) { edit = TimerEdit(span) },
        MenuAction(context.getString(R.string.common_delete), destructive = true) { deleting = span },
    )

    Box(modifier = modifier.fillMaxSize()) {
        PullToRefreshBox(isRefreshing = vm.refreshing && vm.loaded, onRefresh = vm::refresh) {
            when {
                !vm.loaded && vm.loadError != null -> PageLoadFailed(errorText(context, vm.loadError!!), onRetry = vm::refresh)
                !vm.loaded -> PageStatus(stringResource(R.string.time_loading), showProgress = true)
                else -> {
                    val (running, finished) = vm.timespans.partition { it.isRunning }
                    LazyColumn(contentPadding = PaddingValues(bottom = 88.dp)) {
                        item {
                            OutlinedButton(
                                onClick = { edit = TimerEdit(null) },
                                modifier = Modifier.padding(start = 16.dp, top = 8.dp),
                            ) {
                                Icon(Icons.Filled.Add, contentDescription = null, modifier = Modifier.padding(end = 8.dp))
                                Text(stringResource(R.string.time_new_timer_with_tags))
                            }
                        }
                        if (running.isNotEmpty()) {
                            item { SectionHeader(stringResource(R.string.time_section_running)) }
                            items(running, key = { it.id }) { span ->
                                RunningTimer(
                                    span = span,
                                    colors = colors,
                                    onStop = { run { vm.stopTimer(span) } },
                                    onEdit = { edit = TimerEdit(span) },
                                    actions = actions(span),
                                )
                            }
                        }
                        item { SectionHeader(stringResource(R.string.time_section_history)) }
                        if (finished.isEmpty()) {
                            item {
                                Text(
                                    stringResource(R.string.time_no_finished),
                                    style = MaterialTheme.typography.bodyLarge,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    modifier = Modifier.padding(horizontal = 16.dp),
                                )
                            }
                        }
                        items(finished, key = { it.id }) { span ->
                            FinishedTimer(span, colors, onEdit = { edit = TimerEdit(span) }, actions = actions(span))
                        }
                    }
                }
            }
        }

        if (vm.loaded) {
            ExtendedFloatingActionButton(
                text = { Text(stringResource(R.string.time_start_timer)) },
                icon = { Icon(Icons.Filled.PlayArrow, contentDescription = null) },
                onClick = { run { vm.startTimer(emptyList(), null) } },
                // The label doesn't reach the accessibility tree on its own, so name the button.
                modifier = Modifier
                    .align(Alignment.BottomEnd)
                    .padding(16.dp)
                    .semantics { contentDescription = context.getString(R.string.time_start_timer) },
            )
        }
        SnackbarHost(snackbar, modifier = Modifier.align(Alignment.BottomCenter))
    }

    edit?.let { current ->
        TimerEditorDialog(
            original = current.original,
            namespaces = vm.namespaces,
            colors = colors,
            searchTags = vm::searchTags,
            onNewNamespace = vm::addNamespace,
            onSave = { span ->
                val original = current.original
                if (original == null) vm.startTimer(span.tags, span.note) else vm.saveTimer(original, span)
            },
            onDismiss = { edit = null },
        )
    }
    deleting?.let { span ->
        ConfirmDialog(
            message = stringResource(R.string.time_delete_message),
            confirmLabel = stringResource(R.string.common_delete),
            onConfirm = {
                deleting = null
                run { vm.deleteTimer(span) }
            },
            onDismiss = { deleting = null },
        )
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Tags(span: Timespan, colors: Map<String, String>) {
    if (span.tags.isEmpty()) {
        Text(stringResource(R.string.time_no_tags), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
    } else {
        FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            span.tags.forEach { TagChip(it, colors) }
        }
    }
}

@Composable
private fun RunningTimer(span: Timespan, colors: Map<String, String>, onStop: () -> Unit, onEdit: () -> Unit, actions: List<MenuAction>) {
    val context = LocalContext.current
    var now by remember { mutableLongStateOf(System.currentTimeMillis()) }
    LaunchedEffect(span.id) {
        while (true) {
            now = System.currentTimeMillis()
            delay(1000)
        }
    }

    Card(
        onClick = onEdit,
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.primaryContainer),
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 4.dp),
    ) {
        Column(modifier = Modifier.padding(start = 16.dp, bottom = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(modifier = Modifier.weight(1f).padding(top = 16.dp)) { Tags(span, colors) }
                OverflowMenu(stringResource(R.string.time_actions_for, formatTime(context, span.startTime)), actions)
            }
            span.note?.let { Text(it, style = MaterialTheme.typography.bodyMedium) }
            Text(
                formatClock(now - span.startTime),
                style = MaterialTheme.typography.displaySmall,
                // Read once as a duration rather than ticking digits.
                modifier = Modifier.semantics {
                    contentDescription = context.getString(R.string.time_running_for, formatDuration(now - span.startTime))
                },
            )
            Row(modifier = Modifier.fillMaxWidth().padding(end = 16.dp), verticalAlignment = Alignment.CenterVertically) {
                Text(stringResource(R.string.time_since, formatTime(context, span.startTime)), style = MaterialTheme.typography.labelLarge, modifier = Modifier.weight(1f))
                Button(onClick = onStop) { Text(stringResource(R.string.time_stop)) }
            }
        }
    }
}

@Composable
private fun FinishedTimer(span: Timespan, colors: Map<String, String>, onEdit: () -> Unit, actions: List<MenuAction>) {
    val context = LocalContext.current
    ListItem(
        headlineContent = { Tags(span, colors) },
        supportingContent = {
            Column {
                Text(stringResource(R.string.time_span, formatTime(context, span.startTime), stopText(context, span)))
                span.note?.let { Text(it, maxLines = 2) }
            }
        },
        trailingContent = {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(formatDuration(span.stopTime - span.startTime), style = MaterialTheme.typography.labelLarge)
                OverflowMenu(stringResource(R.string.time_actions_for, formatTime(context, span.startTime)), actions)
            }
        },
        modifier = Modifier.clickable(onClickLabel = stringResource(R.string.common_edit), onClick = onEdit),
    )
}

/** The stop time, without the date when it's the same day as the start. */
private fun stopText(context: Context, span: Timespan): String {
    val zone = ZoneId.systemDefault()
    val start = Instant.ofEpochMilli(span.startTime).atZone(zone)
    val stop = Instant.ofEpochMilli(span.stopTime).atZone(zone)
    return if (start.toLocalDate() == stop.toLocalDate()) {
        stop.format(DateTimeFormatter.ofLocalizedTime(FormatStyle.SHORT))
    } else {
        formatTime(context, span.stopTime)
    }
}
