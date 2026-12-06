package cc.headpats.karopon.ui.workout

import android.content.Context
import android.content.Intent
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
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
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import cc.headpats.karopon.R
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.Actuals
import cc.headpats.karopon.model.Exercise
import cc.headpats.karopon.model.StepKind
import cc.headpats.karopon.model.Workout
import cc.headpats.karopon.model.WorkoutLog
import cc.headpats.karopon.model.asText
import cc.headpats.karopon.model.targetText
import cc.headpats.karopon.ui.components.ConfirmDialog
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.components.PageLoadFailed
import cc.headpats.karopon.ui.components.PageStatus
import cc.headpats.karopon.ui.components.SectionHeader
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatDuration
import cc.headpats.karopon.ui.components.formatTime
import kotlinx.coroutines.launch

/** The workout ViewModel, shared by the Workouts view, the Exercises screen and the runner. */
@Composable
fun workoutViewModel(baseUrl: String): WorkoutViewModel {
    val context = LocalContext.current.applicationContext
    return viewModel(key = "workout:$baseUrl") { WorkoutViewModel(ApiClient(baseUrl), context, baseUrl) }
}

/** Opens the share sheet with [text], which also offers copying it (the web's "Copy as Text"). */
fun shareText(context: Context, subject: String, text: String) {
    val send = Intent(Intent.ACTION_SEND)
        .setType("text/plain")
        .putExtra(Intent.EXTRA_SUBJECT, subject)
        .putExtra(Intent.EXTRA_TEXT, text)
    context.startActivity(Intent.createChooser(send, null).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
}

/** A workout being created, copied or edited. */
private data class WorkoutEdit(val workout: Workout, val isNew: Boolean)

/**
 * Workouts to start, edit or copy, and the logs of past runs (the web's workout page).
 * [onOpenExercises] and [onOpenRunner] open those screens over the tabs.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WorkoutsView(baseUrl: String?, onOpenExercises: () -> Unit, onOpenRunner: () -> Unit, modifier: Modifier = Modifier) {
    if (baseUrl == null) {
        PageStatus(stringResource(R.string.food_starting_server), modifier)
        return
    }
    val vm = workoutViewModel(baseUrl)
    LaunchedEffect(vm) { vm.refreshIfStale() }
    val context = LocalContext.current
    val newWorkout = stringResource(R.string.workout_new)

    var edit by remember { mutableStateOf<WorkoutEdit?>(null) }
    var deleting by remember { mutableStateOf<Workout?>(null) }
    var editingLog by remember { mutableStateOf<WorkoutLog?>(null) }
    var deletingLog by remember { mutableStateOf<WorkoutLog?>(null) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()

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

    fun start(w: Workout) {
        if (vm.run != null) {
            onOpenRunner()
        } else if (vm.start(context, w)) {
            onOpenRunner()
        } else {
            scope.launch { snackbar.showSnackbar(context.getString(R.string.workout_no_steps)) }
        }
    }

    Box(modifier = modifier.fillMaxSize()) {
        PullToRefreshBox(isRefreshing = vm.refreshing && vm.loaded, onRefresh = vm::refresh) {
            when {
                !vm.loaded && vm.loadError != null -> PageLoadFailed(errorText(context, vm.loadError!!), onRetry = vm::refresh)
                !vm.loaded -> PageStatus(stringResource(R.string.food_loading), showProgress = true)
                else -> LazyColumn(contentPadding = PaddingValues(bottom = 88.dp)) {
                    vm.run?.let { current ->
                        item { RunInProgress(current.name, finished = !current.running, onOpen = onOpenRunner) }
                    }
                    item {
                        OutlinedButton(onClick = onOpenExercises, modifier = Modifier.padding(start = 16.dp, top = 8.dp)) {
                            Text(stringResource(R.string.home_menu_exercises))
                        }
                    }
                    item { SectionHeader(stringResource(R.string.activity_view_workouts)) }
                    if (vm.workouts.isEmpty()) {
                        item {
                            Column(modifier = Modifier.padding(horizontal = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                                Text(stringResource(R.string.workout_none_yet), style = MaterialTheme.typography.bodyLarge)
                                OutlinedButton(onClick = { run { vm.addSample() } }) {
                                    Text(stringResource(R.string.workout_add_sample))
                                }
                            }
                        }
                    }
                    items(vm.workouts, key = { "workout-${it.id}" }) { workout ->
                        WorkoutItem(
                            workout = workout,
                            onStart = { start(workout) },
                            onEdit = { edit = WorkoutEdit(workout, isNew = false) },
                            actions = listOf(
                                MenuAction(stringResource(R.string.common_edit)) { edit = WorkoutEdit(workout, isNew = false) },
                                MenuAction(stringResource(R.string.food_copy)) {
                                    val copyName = context.getString(R.string.workout_copy_name, workout.name)
                                    edit = WorkoutEdit(workout.copy(id = 0, name = copyName), isNew = true)
                                },
                                MenuAction(stringResource(R.string.workout_share_as_text)) {
                                    shareText(context, workout.name, workout.asText(context, vm.exercises))
                                },
                                MenuAction(stringResource(R.string.common_delete), destructive = true) { deleting = workout },
                            ),
                        )
                    }
                    item { SectionHeader(stringResource(R.string.time_section_history)) }
                    if (vm.logs.isEmpty()) {
                        item {
                            Text(
                                stringResource(R.string.workout_no_logs),
                                style = MaterialTheme.typography.bodyLarge,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.padding(horizontal = 16.dp),
                            )
                        }
                    }
                    items(vm.logs, key = { "log-${it.id}" }) { log ->
                        LogItem(
                            log = log,
                            onOpen = { editingLog = log },
                            actions = listOf(
                                MenuAction(stringResource(R.string.common_edit)) { editingLog = log },
                                MenuAction(stringResource(R.string.common_delete), destructive = true) { deletingLog = log },
                            ),
                        )
                    }
                }
            }
        }

        if (vm.loaded) {
            ExtendedFloatingActionButton(
                text = { Text(newWorkout) },
                icon = { Icon(Icons.Filled.Add, contentDescription = null) },
                onClick = { edit = WorkoutEdit(NewWorkout, isNew = true) },
                modifier = Modifier
                    .align(Alignment.BottomEnd)
                    .padding(16.dp)
                    .semantics { contentDescription = newWorkout },
            )
        }
        SnackbarHost(snackbar, modifier = Modifier.align(Alignment.BottomCenter))
    }

    edit?.let { current ->
        WorkoutBuilderDialog(
            title = when {
                !current.isNew -> stringResource(R.string.workout_edit_title)
                current.workout.name.isEmpty() -> newWorkout
                else -> stringResource(R.string.workout_copy_title)
            },
            actionLabel = stringResource(if (current.isNew) R.string.food_create else R.string.common_save),
            initial = current.workout,
            exercises = vm.exercises,
            onCreateExercise = { vm.createExercise(Exercise(0, it, "")) },
            onSave = { if (current.isNew) vm.createWorkout(it) else vm.updateWorkout(it) },
            onDismiss = { edit = null },
        )
    }
    deleting?.let { workout ->
        ConfirmDialog(
            message = stringResource(R.string.workout_delete_message, workout.name),
            confirmLabel = stringResource(R.string.common_delete),
            onConfirm = {
                deleting = null
                run { vm.deleteWorkout(workout) }
            },
            onDismiss = { deleting = null },
        )
    }
    editingLog?.let { log ->
        WorkoutLogDialog(log = log, onSave = vm::updateLog, onDismiss = { editingLog = null })
    }
    deletingLog?.let { log ->
        ConfirmDialog(
            message = stringResource(R.string.workout_delete_log_message, log.name, formatTime(context, log.startTime)),
            confirmLabel = stringResource(R.string.common_delete),
            onConfirm = {
                deletingLog = null
                run { vm.deleteLog(log) }
            },
            onDismiss = { deletingLog = null },
        )
    }
}

@Composable
private fun RunInProgress(name: String, finished: Boolean, onOpen: () -> Unit) {
    Card(
        onClick = onOpen,
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.primaryContainer),
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 8.dp),
    ) {
        Row(modifier = Modifier.padding(16.dp), verticalAlignment = Alignment.CenterVertically) {
            Column(modifier = Modifier.weight(1f)) {
                val status = if (finished) R.string.workout_run_finished else R.string.workout_run_in_progress
                Text(stringResource(status), style = MaterialTheme.typography.labelLarge)
                Text(name, style = MaterialTheme.typography.titleMedium)
            }
            Button(onClick = onOpen) { Text(stringResource(if (finished) R.string.workout_review else R.string.workout_open)) }
        }
    }
}

@Composable
private fun WorkoutItem(workout: Workout, onStart: () -> Unit, onEdit: () -> Unit, actions: List<MenuAction>) {
    val context = LocalContext.current
    val startDescription = stringResource(R.string.workout_start_description, workout.name)
    ListItem(
        headlineContent = { Text(workout.name) },
        supportingContent = {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(summaryText(context, workout.structure))
                if (workout.note.isNotEmpty()) {
                    Text(workout.note, maxLines = 2)
                }
            }
        },
        trailingContent = {
            Row(verticalAlignment = Alignment.CenterVertically) {
                FilledTonalButton(onClick = onStart, modifier = Modifier.semantics { contentDescription = startDescription }) {
                    Text(stringResource(R.string.time_start))
                }
                OverflowMenu(stringResource(R.string.workout_actions_for, workout.name), actions)
            }
        },
        modifier = Modifier.clickable(onClickLabel = stringResource(R.string.common_edit), onClick = onEdit),
    )
}

@Composable
private fun LogItem(log: WorkoutLog, onOpen: () -> Unit, actions: List<MenuAction>) {
    val context = LocalContext.current
    val status = stringResource(if (log.completed) R.string.workout_status_completed else R.string.workout_status_ended_early)
    val time = formatTime(context, log.startTime)
    ListItem(
        headlineContent = { Text(log.name) },
        supportingContent = {
            Text(stringResource(R.string.workout_log_list, time, formatDuration(log.activeMs), status))
        },
        trailingContent = { OverflowMenu(stringResource(R.string.workout_log_actions, log.name, time), actions) },
        modifier = Modifier.clickable(onClickLabel = stringResource(R.string.workout_open), onClick = onOpen),
    )
}

/** A past run's steps, with what was done and the note editable (the web's WorkoutLogPanel). */
@Composable
private fun WorkoutLogDialog(log: WorkoutLog, onSave: suspend (WorkoutLog) -> Unit, onDismiss: () -> Unit) {
    val context = LocalContext.current
    var draft by remember { mutableStateOf(log) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()

    FullScreenDialog(
        title = log.name,
        actionLabel = stringResource(R.string.common_save),
        busy = saving,
        onDismiss = onDismiss,
        onAction = {
            error = null
            scope.launch {
                saving = true
                try {
                    onSave(draft)
                    onDismiss()
                } catch (e: Exception) {
                    error = errorText(context, e)
                } finally {
                    saving = false
                }
            }
        },
    ) { padding ->
        Column(
            modifier = Modifier
                .padding(padding)
                .consumeWindowInsets(padding)
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            error?.let {
                Text(it, color = MaterialTheme.colorScheme.error, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
            }
            val time = formatTime(context, log.startTime)
            val duration = formatDuration(log.activeMs)
            val status = stringResource(if (log.completed) R.string.workout_status_completed else R.string.workout_status_ended_early)
            Text(
                if (log.pausedMs > 0) {
                    stringResource(R.string.workout_log_details_paused, time, duration, status, formatDuration(log.pausedMs))
                } else {
                    stringResource(R.string.workout_log_details, time, duration, status)
                },
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            draft.steps.forEachIndexed { i, s ->
                val skipped = s.actualSeconds == 0
                Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Row(modifier = Modifier.semantics(mergeDescendants = true) {}) {
                        Text(
                            stringResource(R.string.workout_step_title, s.name, s.targetText(context)),
                            style = MaterialTheme.typography.titleSmall,
                            modifier = Modifier.weight(1f),
                        )
                        val stepStatus = if (skipped) {
                            stringResource(R.string.workout_status_skipped)
                        } else {
                            formatDuration(s.actualSeconds * 1000L)
                        }
                        Text(stepStatus, style = MaterialTheme.typography.labelLarge)
                    }
                    if (!skipped && s.kind != StepKind.TIMED) {
                        ActualInputs(
                            kind = s.kind,
                            value = Actuals(s.actualReps, s.actualWeight, s.actualDistance),
                            onChange = { a ->
                                draft = draft.copy(
                                    steps = draft.steps.toMutableList().also {
                                        it[i] = s.copy(actualReps = a.reps, actualWeight = a.weight, actualDistance = a.distance)
                                    },
                                )
                            },
                            modifier = Modifier.fillMaxWidth(),
                        )
                    }
                }
            }
            OutlinedTextField(
                value = draft.note,
                onValueChange = { draft = draft.copy(note = it) },
                label = { Text(stringResource(R.string.time_note)) },
                minLines = 2,
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
                modifier = Modifier.fillMaxWidth(),
            )
        }
    }
}
