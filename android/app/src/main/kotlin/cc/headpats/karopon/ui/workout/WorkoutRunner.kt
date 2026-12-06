package cc.headpats.karopon.ui.workout

import android.content.Context
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedCard
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.Actuals
import cc.headpats.karopon.model.RunState
import cc.headpats.karopon.model.StepKind
import cc.headpats.karopon.model.back
import cc.headpats.karopon.model.completeStep
import cc.headpats.karopon.model.finish
import cc.headpats.karopon.model.pause
import cc.headpats.karopon.model.resume
import cc.headpats.karopon.model.skip
import cc.headpats.karopon.model.stepElapsed
import cc.headpats.karopon.model.stepRemaining
import cc.headpats.karopon.model.targetText
import cc.headpats.karopon.ui.components.ConfirmDialog
import cc.headpats.karopon.ui.components.DecimalField
import cc.headpats.karopon.ui.components.IntField
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatDuration
import kotlin.math.ceil
import kotlinx.coroutines.launch

/** "1:05", rounding up for a countdown so it shows 0:01 until the very end. */
private fun clock(ms: Long, roundUp: Boolean): String {
    val total = (if (roundUp) ceil(ms / 1000.0).toLong() else ms / 1000).coerceAtLeast(0)
    return "${total / 60}:${(total % 60).toString().padStart(2, '0')}"
}

/** "1 minute 5 seconds", for screen readers. */
private fun spokenClock(context: Context, ms: Long, roundUp: Boolean): String {
    val total = (if (roundUp) ceil(ms / 1000.0).toLong() else ms / 1000).coerceAtLeast(0)
    val m = (total / 60).toInt()
    val s = (total % 60).toInt()
    val res = context.resources
    val minutes = if (m > 0) res.getQuantityString(R.plurals.workout_runner_clock_minutes, m, m) else ""
    val seconds = if (s > 0 || m == 0) res.getQuantityString(R.plurals.workout_runner_clock_seconds, s, s) else ""
    if (minutes.isEmpty()) {
        return seconds
    }
    if (seconds.isEmpty()) {
        return minutes
    }
    return context.getString(R.string.workout_runner_clock_minutes_seconds, minutes, seconds)
}

/** Reps, weight or distance done, for the kinds that have them (the web's ActualInputs). */
@Composable
fun ActualInputs(kind: StepKind, value: Actuals, onChange: (Actuals) -> Unit, modifier: Modifier = Modifier) {
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = modifier) {
        if (kind == StepKind.REPS || kind == StepKind.WEIGHTED) {
            IntField(
                value = value.reps,
                onValueChange = { onChange(value.copy(reps = it)) },
                label = stringResource(R.string.workout_field_reps),
                modifier = Modifier.weight(1f),
            )
        }
        if (kind == StepKind.WEIGHTED) {
            DecimalField(
                value = value.weight,
                onValueChange = { onChange(value.copy(weight = it)) },
                label = stringResource(R.string.workout_field_weight),
                modifier = Modifier.weight(1f),
            )
        }
        if (kind == StepKind.DISTANCE) {
            DecimalField(
                value = value.distance,
                onValueChange = { onChange(value.copy(distance = it)) },
                label = stringResource(R.string.workout_field_distance),
                modifier = Modifier.weight(1f),
            )
        }
    }
}

/**
 * The workout in progress, then its summary to save (the web's Runner). Closing it with Back
 * leaves the run going; Discard and Finish are in the menu.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WorkoutRunnerScreen(baseUrl: String, onClose: () -> Unit) {
    val vm = workoutViewModel(baseUrl)
    val run = vm.run
    LaunchedEffect(run == null) {
        if (run == null) {
            onClose()
        }
    }
    if (run == null) {
        return
    }

    var confirm by remember { mutableStateOf<String?>(null) }
    val snackbar = remember { SnackbarHostState() }

    // The web holds a wake lock while running; this keeps the screen on while the runner shows.
    val view = LocalView.current
    DisposableEffect(run.running) {
        view.keepScreenOn = run.running
        onDispose { view.keepScreenOn = false }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(run.name) },
                navigationIcon = {
                    IconButton(onClick = onClose) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = stringResource(R.string.common_back))
                    }
                },
                actions = {
                    if (run.running) {
                        OverflowMenu(
                            stringResource(R.string.workout_runner_options),
                            listOf(
                                MenuAction(stringResource(R.string.workout_runner_finish_now)) { confirm = "finish" },
                                MenuAction(stringResource(R.string.workout_runner_discard), destructive = true) { confirm = "discard" },
                            ),
                        )
                    }
                },
            )
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        val modifier = Modifier
            .padding(padding)
            .consumeWindowInsets(padding)
            .fillMaxSize()
        if (run.running) {
            Running(vm, run, modifier)
        } else {
            Summary(vm, run, snackbar, onDiscard = { confirm = "discard" }, modifier = modifier)
        }
    }

    when (confirm) {
        "finish" -> ConfirmDialog(
            message = stringResource(R.string.workout_runner_finish_message),
            confirmLabel = stringResource(R.string.workout_runner_finish),
            onConfirm = {
                confirm = null
                vm.act { finish(it) }
            },
            onDismiss = { confirm = null },
        )
        "discard" -> ConfirmDialog(
            message = stringResource(R.string.workout_runner_discard_message),
            confirmLabel = stringResource(R.string.workout_runner_discard),
            onConfirm = {
                confirm = null
                vm.discard()
            },
            onDismiss = { confirm = null },
        )
    }
}

@Composable
private fun Running(vm: WorkoutViewModel, run: RunState, modifier: Modifier) {
    val context = LocalContext.current
    val now = vm.now
    val st = run.step
    val next = run.next
    val remaining = run.stepRemaining(now)
    var doneInput by remember(run.index) { mutableStateOf<Actuals?>(null) }
    val stepNumber = run.steps.take(run.index).count { !it.between } + 1
    val stepCount = run.steps.count { !it.between }
    val subtitle = when {
        !st.between -> stringResource(R.string.workout_runner_set_round, st.setTitle(context), st.round + 1, st.rounds)
        run.index == 0 -> stringResource(R.string.workout_runner_get_ready)
        st.round < 0 -> stringResource(R.string.workout_runner_next_set)
        else -> st.setTitle(context)
    }

    Column(
        modifier = modifier
            .imePadding()
            .verticalScroll(rememberScrollState())
            .padding(16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(
            stringResource(R.string.workout_runner_step_count, minOf(stepNumber, stepCount), stepCount),
            style = MaterialTheme.typography.labelLarge,
        )
        Text(subtitle, style = MaterialTheme.typography.titleMedium, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center)
        Text(
            st.name,
            style = MaterialTheme.typography.headlineMedium,
            textAlign = TextAlign.Center,
            modifier = Modifier.semantics { heading() },
        )

        if (remaining != null) {
            Text(
                clock(remaining, roundUp = true),
                style = MaterialTheme.typography.displayLarge,
                modifier = Modifier.semantics {
                    contentDescription = context.getString(R.string.workout_runner_left, spokenClock(context, remaining, roundUp = true))
                },
            )
        } else {
            Text(st.target.targetText(context), style = MaterialTheme.typography.headlineSmall)
            val elapsed = run.stepElapsed(now)
            Text(
                clock(elapsed, roundUp = false),
                style = MaterialTheme.typography.titleLarge,
                modifier = Modifier.semantics {
                    contentDescription = context.getString(R.string.workout_runner_so_far, spokenClock(context, elapsed, roundUp = false))
                },
            )
        }

        if (run.paused && !run.waiting) {
            Text(stringResource(R.string.workout_runner_paused), style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold, color = MaterialTheme.colorScheme.primary)
        }

        val input = doneInput
        if (input != null) {
            ActualInputs(st.kind, input, onChange = { doneInput = it }, modifier = Modifier.fillMaxWidth())
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                TextButton(onClick = { doneInput = null }) { Text(stringResource(R.string.common_cancel)) }
                Button(onClick = { vm.act { completeStep(it, input) } }) { Text(stringResource(R.string.workout_runner_confirm)) }
            }
        } else if (remaining == null && !run.waiting) {
            Button(onClick = { doneInput = Actuals(st.target.reps, st.target.weight, st.target.distance) }) {
                Text(stringResource(R.string.workout_runner_done), style = MaterialTheme.typography.titleMedium, modifier = Modifier.padding(horizontal = 24.dp))
            }
        }

        Text(
            next?.let { stringResource(R.string.workout_runner_next, it.title(context)) } ?: stringResource(R.string.workout_runner_last_step),
            style = MaterialTheme.typography.bodyMedium, textAlign = TextAlign.Center)

        if (run.waiting) {
            Button(onClick = vm::begin) {
                Text(stringResource(R.string.time_start), style = MaterialTheme.typography.titleMedium, modifier = Modifier.padding(horizontal = 32.dp, vertical = 4.dp))
            }
        } else {
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                OutlinedButton(onClick = { vm.act { back(it) } }, enabled = run.index > 0) {
                    Text(stringResource(R.string.workout_runner_previous))
                }
                Button(onClick = { vm.act { if (paused) resume(it) else pause(it) } }) {
                    val label = if (run.paused) R.string.workout_runner_resume else R.string.workout_runner_pause
                    Text(stringResource(label), modifier = Modifier.padding(horizontal = 16.dp))
                }
                OutlinedButton(onClick = { vm.act { skip(it) } }) { Text(stringResource(R.string.workout_runner_skip)) }
            }
        }

        StepList(run)
    }
}

/** Each set once, at the round it's on: done sets at their last round, upcoming sets at their first. */
@Composable
private fun StepList(run: RunState) {
    val context = LocalContext.current
    val st = run.step
    fun shownRound(set: Int) = when {
        set < st.set -> run.steps.first { it.set == set }.rounds - 1
        set == st.set -> maxOf(0, st.round)
        else -> 0
    }

    OutlinedCard(modifier = Modifier.fillMaxWidth().padding(top = 8.dp)) {
        Column(modifier = Modifier.padding(8.dp)) {
            run.steps.forEachIndexed { i, x ->
                if (x.between || x.round != shownRound(x.set)) {
                    return@forEachIndexed
                }
                val prev = run.steps.getOrNull(i - 1)
                if (prev == null || prev.between || prev.set != x.set || prev.round != x.round) {
                    Text(
                        if (x.rounds > 1) {
                            stringResource(R.string.workout_runner_set_title_rounds, x.setTitle(context), x.round + 1, x.rounds)
                        } else {
                            x.setTitle(context)
                        },
                        style = MaterialTheme.typography.titleSmall,
                        modifier = Modifier.padding(start = 8.dp, top = 8.dp, bottom = 4.dp).semantics { heading() },
                    )
                }
                val p = run.progress[i]
                val current = i == run.index
                val status = when {
                    current -> stringResource(R.string.workout_runner_now)
                    p.segments.isNotEmpty() -> formatDuration(p.millis)
                    i <= run.furthest -> stringResource(R.string.workout_status_skipped)
                    else -> ""
                }
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .then(
                            if (current) {
                                Modifier.background(MaterialTheme.colorScheme.secondaryContainer, RoundedCornerShape(8.dp))
                            } else {
                                Modifier
                            },
                        )
                        .padding(horizontal = 8.dp, vertical = 6.dp)
                        .semantics(mergeDescendants = true) {},
                ) {
                    Text(
                        x.title(context),
                        style = MaterialTheme.typography.bodyMedium,
                        fontWeight = if (current) FontWeight.Bold else null,
                        modifier = Modifier.weight(1f),
                    )
                    Text(status, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
        }
    }
}

@Composable
private fun Summary(vm: WorkoutViewModel, run: RunState, snackbar: SnackbarHostState, onDiscard: () -> Unit, modifier: Modifier) {
    val context = LocalContext.current
    var note by remember { mutableStateOf("") }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()

    val shown = run.steps.take(run.furthest + 1)
    val done = shown.indices.count { !shown[it].between && run.progress[it].segments.isNotEmpty() }
    val total = shown.count { !it.between }
    val activeMs = (run.finishedAt ?: run.startedAt) - run.startedAt - run.pausedMs
    val stepsDone = pluralStringResource(R.plurals.workout_summary_steps_done, total, done, total)
    val summaryLine = if (run.pausedMs > 0) {
        stringResource(R.string.workout_summary_paused, formatDuration(activeMs), stepsDone, formatDuration(run.pausedMs))
    } else {
        stringResource(R.string.workout_summary_plain, formatDuration(activeMs), stepsDone)
    }

    Column(
        modifier = modifier
            .imePadding()
            .verticalScroll(rememberScrollState())
            .padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(
            stringResource(if (run.completed) R.string.workout_summary_complete else R.string.workout_summary_ended_early),
            style = MaterialTheme.typography.headlineSmall,
            modifier = Modifier.semantics { heading() },
        )
        Text(
            summaryLine,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )

        shown.forEachIndexed { i, st ->
            if (st.between) {
                return@forEachIndexed
            }
            val p = run.progress[i]
            val skipped = p.segments.isEmpty()
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Row(modifier = Modifier.semantics(mergeDescendants = true) {}) {
                    Text(st.title(context), style = MaterialTheme.typography.titleSmall, modifier = Modifier.weight(1f))
                    val status = if (skipped) stringResource(R.string.workout_status_skipped) else formatDuration(p.millis)
                    Text(status, style = MaterialTheme.typography.labelLarge)
                }
                if (!skipped && st.kind != StepKind.TIMED) {
                    ActualInputs(st.kind, p.actuals, onChange = { vm.setActuals(i, it) }, modifier = Modifier.fillMaxWidth())
                }
            }
        }

        OutlinedTextField(
            value = note,
            onValueChange = { note = it },
            label = { Text(stringResource(R.string.workout_note_optional)) },
            minLines = 2,
            keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
            modifier = Modifier.fillMaxWidth(),
        )
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.End), modifier = Modifier.fillMaxWidth()) {
            OutlinedButton(onClick = onDiscard, enabled = !saving) { Text(stringResource(R.string.workout_runner_discard)) }
            Button(
                enabled = !saving,
                onClick = {
                    scope.launch {
                        saving = true
                        try {
                            vm.saveRun(note.trim())
                        } catch (e: Exception) {
                            snackbar.showSnackbar(errorText(context, e))
                        } finally {
                            saving = false
                        }
                    }
                },
            ) { Text(stringResource(R.string.common_save)) }
        }
    }
}
