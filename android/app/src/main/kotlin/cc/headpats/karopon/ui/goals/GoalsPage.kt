package cc.headpats.karopon.ui.goals

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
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
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedCard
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.Goal
import cc.headpats.karopon.model.GoalComparison
import cc.headpats.karopon.model.GoalTargetColumn
import cc.headpats.karopon.model.decodeGoalTags
import cc.headpats.karopon.model.goalPeriodEnd
import cc.headpats.karopon.model.isMet
import cc.headpats.karopon.ui.components.ConfirmDialog
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.components.PageLoadFailed
import cc.headpats.karopon.ui.components.PageStatus
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatAmount
import cc.headpats.karopon.ui.components.formatDuration
import cc.headpats.karopon.ui.components.resolveTagColor
import cc.headpats.karopon.ui.theme.LocalWebColors
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/** A goal being created or edited. */
private data class GoalEdit(val goal: Goal, val isNew: Boolean)

/** Goals and how far along each one is this period (the web's goals page). [baseUrl] is null while the server starts. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun GoalsPage(baseUrl: String?, modifier: Modifier = Modifier) {
    if (baseUrl == null) {
        PageStatus("Starting the server...", modifier)
        return
    }
    val vm: GoalsViewModel = viewModel(key = "goals:$baseUrl") { GoalsViewModel(ApiClient(baseUrl)) }
    LaunchedEffect(vm) { vm.refreshIfStale() }

    var edit by remember { mutableStateOf<GoalEdit?>(null) }
    var deleting by remember { mutableStateOf<Goal?>(null) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()

    // For the time left in each period; minutes are as fine as it's shown.
    var now by remember { mutableLongStateOf(System.currentTimeMillis()) }
    LaunchedEffect(Unit) {
        while (true) {
            now = System.currentTimeMillis()
            delay(30_000)
        }
    }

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
                vm.goals.isEmpty() -> NoGoals(onCreate = { edit = GoalEdit(NewGoal, isNew = true) })
                else -> LazyColumn(
                    contentPadding = PaddingValues(start = 16.dp, top = 8.dp, end = 16.dp, bottom = 88.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    items(vm.goals, key = { it.id }) { goal ->
                        val metricUnit = vm.bodyMetrics.firstOrNull { it.name == goal.targetMetric }?.unit
                        GoalCard(
                            goal = goal,
                            unit = goalUnit(goal.targetCol, metricUnit),
                            progress = vm.progress[goal.id] ?: GoalProgress.Loading,
                            timeLeft = goalPeriodEnd(goal.timeExpr, vm.dayOffsetSeconds, now) - now,
                            onEdit = { edit = GoalEdit(goal, isNew = false) },
                            actions = listOf(
                                MenuAction("Edit") { edit = GoalEdit(goal, isNew = false) },
                                MenuAction("Delete", destructive = true) { deleting = goal },
                            ),
                        )
                    }
                }
            }
        }

        if (vm.loaded && vm.goals.isNotEmpty()) {
            ExtendedFloatingActionButton(
                text = { Text("New goal") },
                icon = { Icon(Icons.Filled.Add, contentDescription = null) },
                onClick = { edit = GoalEdit(NewGoal, isNew = true) },
                modifier = Modifier
                    .align(Alignment.BottomEnd)
                    .padding(16.dp)
                    .semantics { contentDescription = "New goal" },
            )
        }
        SnackbarHost(snackbar, modifier = Modifier.align(Alignment.BottomCenter))
    }

    edit?.let { current ->
        GoalEditorDialog(
            title = if (current.isNew) "New goal" else "Edit goal",
            actionLabel = if (current.isNew) "Create" else "Save",
            initial = current.goal,
            bodyMetrics = vm.bodyMetrics,
            namespaces = vm.namespaces,
            onNewNamespace = vm::addNamespace,
            colors = vm.colorMap,
            searchTags = vm::searchTags,
            onSave = { if (current.isNew) vm.createGoal(it) else vm.updateGoal(it) },
            onDismiss = { edit = null },
        )
    }
    deleting?.let { goal ->
        ConfirmDialog(
            message = "Delete goal \"${goal.name}\"?",
            confirmLabel = "Delete",
            onConfirm = {
                deleting = null
                scope.launch {
                    try {
                        vm.deleteGoal(goal)
                    } catch (e: Exception) {
                        snackbar.showSnackbar(errorText(e))
                    }
                }
            },
            onDismiss = { deleting = null },
        )
    }
}

@Composable
private fun NoGoals(onCreate: () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(32.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically),
    ) {
        Text(
            "No goals yet. A goal tracks one thing over a day, week or other period, like at least 120 g of protein a day.",
            style = MaterialTheme.typography.bodyLarge,
            textAlign = TextAlign.Center,
        )
        Button(onClick = onCreate) { Text("New goal") }
    }
}

/** The web's progress bar colors per target. */
@Composable
private fun barColor(targetCol: GoalTargetColumn): Color {
    val role = when (targetCol) {
        GoalTargetColumn.CALORIES, GoalTargetColumn.NET_CARBS, GoalTargetColumn.CARBS -> "yellow"
        GoalTargetColumn.FAT -> "pink"
        GoalTargetColumn.FIBRE -> "blue"
        GoalTargetColumn.PROTEIN -> "green"
        GoalTargetColumn.TIME -> "l-blue"
        else -> "red"
    }
    return resolveTagColor("--color-c-$role", LocalWebColors.current) ?: MaterialTheme.colorScheme.primary
}

/** Where the goal stands, worded for which way it points. */
private fun statusText(goal: Goal, current: Double): String {
    val met = goal.isMet(current)
    return when (goal.comparison) {
        GoalComparison.LESS_THAN, GoalComparison.LESS_THAN_OR_EQUAL_TO -> if (met) "Within goal" else "Over goal"
        GoalComparison.GREATER_THAN, GoalComparison.GREATER_THAN_OR_EQUAL_TO -> if (met) "Goal met" else "Not met yet"
        GoalComparison.EQUAL_TO -> when {
            met -> "Goal met"
            current < goal.targetValue -> "Below target"
            else -> "Above target"
        }
    }
}

@Composable
private fun GoalCard(
    goal: Goal,
    unit: String,
    progress: GoalProgress,
    timeLeft: Long,
    onEdit: () -> Unit,
    actions: List<MenuAction>,
) {
    val subject = goalSubject(goal.targetCol, goal.targetMetric, decodeGoalTags(goal.targetMetric).takeIf { goal.targetCol == GoalTargetColumn.TIME }.orEmpty())
    val sentence = goalSentence(goal.timeExpr, goal.aggregation, subject, goal.comparison, goal.targetValue, unit)

    OutlinedCard(onClick = onEdit, modifier = Modifier.fillMaxWidth()) {
        Column(modifier = Modifier.padding(start = 16.dp, bottom = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(goal.name, style = MaterialTheme.typography.titleMedium, modifier = Modifier.weight(1f).padding(top = 12.dp))
                OverflowMenu("Actions for ${goal.name}", actions)
            }
            Column(modifier = Modifier.padding(end = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(sentence, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                when (progress) {
                    GoalProgress.Loading -> Text("Loading progress...", style = MaterialTheme.typography.bodyMedium)
                    is GoalProgress.Failed -> Text(
                        "Couldn't load progress: ${errorText(progress.error)}",
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.error,
                    )
                    is GoalProgress.Loaded -> Progress(goal, unit, progress.current, timeLeft)
                }
            }
        }
    }
}

@Composable
private fun Progress(goal: Goal, unit: String, current: Double, timeLeft: Long) {
    val fraction = when {
        goal.targetValue > 0 -> (current / goal.targetValue).toFloat().coerceIn(0f, 1f)
        current > 0 -> 1f
        else -> 0f
    }
    val status = statusText(goal, current)
    val over = status == "Over goal" || status == "Above target"

    Row(verticalAlignment = Alignment.Bottom) {
        Text(
            "${formatAmount(current)} / ${withUnit(goal.targetValue, unit)}",
            style = MaterialTheme.typography.titleLarge,
            modifier = Modifier
                .weight(1f)
                .semantics { contentDescription = "${withUnit(current, unit)} of ${withUnit(goal.targetValue, unit)}" },
        )
        Text(
            status,
            style = MaterialTheme.typography.labelLarge,
            color = when {
                over -> MaterialTheme.colorScheme.error
                goal.isMet(current) -> MaterialTheme.colorScheme.primary
                else -> MaterialTheme.colorScheme.onSurfaceVariant
            },
        )
    }
    LinearProgressIndicator(
        progress = { fraction },
        color = barColor(goal.targetCol),
        modifier = Modifier.fillMaxWidth(),
    )
    Text(
        "Resets in ${formatTimeLeft(timeLeft.coerceAtLeast(0))}",
        style = MaterialTheme.typography.labelMedium,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
    )
}

/** Like formatDuration, but in days and hours past a day: weekly and longer periods read better. */
private fun formatTimeLeft(millis: Long): String {
    val hours = millis / 3_600_000
    return if (hours >= 24) "${hours / 24}d ${hours % 24}h" else formatDuration(millis)
}
