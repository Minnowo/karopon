package cc.headpats.karopon.ui.goals

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.model.Aggregation
import cc.headpats.karopon.model.BodyMetric
import cc.headpats.karopon.model.Goal
import cc.headpats.karopon.model.GoalComparison
import cc.headpats.karopon.model.GoalTargetColumn
import cc.headpats.karopon.model.GoalTimeExpr
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.decodeGoalTags
import cc.headpats.karopon.model.encodeGoalTags
import cc.headpats.karopon.ui.components.DecimalField
import cc.headpats.karopon.ui.components.DropdownField
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.TagField
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatAmount
import kotlinx.coroutines.launch

/** A new goal's starting point: the web starts at 1500, which fits calories. */
val NewGoal = Goal(
    id = 0,
    name = "",
    targetValue = 1500.0,
    targetCol = GoalTargetColumn.CALORIES,
    targetMetric = "",
    aggregation = Aggregation.SUM,
    comparison = GoalComparison.LESS_THAN_OR_EQUAL_TO,
    timeExpr = GoalTimeExpr.DAILY,
)

fun GoalTargetColumn.label() = when (this) {
    GoalTargetColumn.CALORIES -> "Calories"
    GoalTargetColumn.NET_CARBS -> "Net carbs"
    GoalTargetColumn.FAT -> "Fat"
    GoalTargetColumn.CARBS -> "Carbs"
    GoalTargetColumn.FIBRE -> "Fibre"
    GoalTargetColumn.PROTEIN -> "Protein"
    GoalTargetColumn.BLOOD_SUGAR -> "Blood sugar"
    GoalTargetColumn.BODY_METRIC -> "Body metric"
    GoalTargetColumn.TIME -> "Time on tags"
}

fun Aggregation.label() = when (this) {
    Aggregation.SUM -> "Total"
    Aggregation.AVG -> "Average"
    Aggregation.MIN -> "Lowest"
    Aggregation.MAX -> "Highest"
}

fun GoalComparison.label() = when (this) {
    GoalComparison.EQUAL_TO -> "Exactly"
    GoalComparison.LESS_THAN -> "Less than"
    GoalComparison.GREATER_THAN -> "More than"
    GoalComparison.LESS_THAN_OR_EQUAL_TO -> "At most"
    GoalComparison.GREATER_THAN_OR_EQUAL_TO -> "At least"
}

fun GoalTimeExpr.label() = when (this) {
    GoalTimeExpr.HOURLY -> "Hourly"
    GoalTimeExpr.DAILY -> "Daily"
    GoalTimeExpr.WEEKLY -> "Weekly"
    GoalTimeExpr.MONTHLY -> "Monthly"
    GoalTimeExpr.YEARLY -> "Yearly"
}

/** The unit a goal's values are in; empty when there isn't one (blood sugar, unitless metrics). */
fun goalUnit(targetCol: GoalTargetColumn, metricUnit: String?): String = when (targetCol) {
    GoalTargetColumn.CALORIES -> "kcal"
    GoalTargetColumn.TIME -> "h"
    GoalTargetColumn.BLOOD_SUGAR -> ""
    GoalTargetColumn.BODY_METRIC -> metricUnit.orEmpty()
    else -> "g"
}

/** "120 g", or just "120" without a unit. */
fun withUnit(value: Double, unit: String) = if (unit.isEmpty()) formatAmount(value) else "${formatAmount(value)} $unit"

/** What the goal tracks: "protein", "Weight", "work:deep, work:email". */
fun goalSubject(targetCol: GoalTargetColumn, metric: String, tags: List<Tag>): String = when (targetCol) {
    GoalTargetColumn.BODY_METRIC -> metric.ifEmpty { "..." }
    GoalTargetColumn.TIME -> tags.joinToString(", ").ifEmpty { "..." }
    else -> targetCol.label().lowercase()
}

/**
 * "Daily total of protein: at least 120 g". [subject] comes from [goalSubject]. The web's
 * sentence is "My Daily goal is for the Sum of my Protein to be Greater Than Or Equal To 120".
 */
fun goalSentence(
    timeExpr: GoalTimeExpr,
    aggregation: Aggregation,
    subject: String,
    comparison: GoalComparison,
    target: Double,
    unit: String,
): String = "${timeExpr.label()} ${aggregation.label().lowercase()} of $subject: " +
    "${comparison.label().lowercase()} ${withUnit(target, unit)}"

/** Creates or edits a goal (the web's GoalCreationPanel). */
@Composable
fun GoalEditorDialog(
    title: String,
    actionLabel: String,
    initial: Goal,
    bodyMetrics: List<BodyMetric>,
    namespaces: List<String>,
    onNewNamespace: (String) -> Unit,
    colors: Map<String, String>,
    searchTags: suspend (namespace: String, query: String) -> List<Tag>,
    onSave: suspend (Goal) -> Unit,
    onDismiss: () -> Unit,
) {
    var name by remember { mutableStateOf(initial.name) }
    var targetCol by remember { mutableStateOf(initial.targetCol) }
    var aggregation by remember { mutableStateOf(initial.aggregation) }
    var comparison by remember { mutableStateOf(initial.comparison) }
    var timeExpr by remember { mutableStateOf(initial.timeExpr) }
    var targetValue by remember { mutableStateOf(initial.targetValue) }
    // Kept apart so switching the target back and forth doesn't mix a metric name with tags.
    var metric by remember {
        mutableStateOf(if (initial.targetCol == GoalTargetColumn.BODY_METRIC) initial.targetMetric else "")
    }
    var tags by remember {
        mutableStateOf(if (initial.targetCol == GoalTargetColumn.TIME) decodeGoalTags(initial.targetMetric) else emptyList())
    }
    var attempted by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()

    val nameError = attempted && name.isBlank()
    val metricError = attempted && targetCol == GoalTargetColumn.BODY_METRIC && metric.isEmpty()
    val tagsError = attempted && targetCol == GoalTargetColumn.TIME && tags.isEmpty()
    val unit = goalUnit(targetCol, bodyMetrics.firstOrNull { it.name == metric }?.unit)

    FullScreenDialog(
        title = title,
        actionLabel = actionLabel,
        busy = saving,
        onDismiss = onDismiss,
        onAction = {
            attempted = true
            error = null
            val invalid = name.isBlank() ||
                (targetCol == GoalTargetColumn.BODY_METRIC && metric.isEmpty()) ||
                (targetCol == GoalTargetColumn.TIME && tags.isEmpty())
            if (invalid) {
                return@FullScreenDialog
            }
            val goal = initial.copy(
                name = name.trim(),
                targetValue = targetValue,
                targetCol = targetCol,
                targetMetric = when (targetCol) {
                    GoalTargetColumn.BODY_METRIC -> metric
                    GoalTargetColumn.TIME -> encodeGoalTags(tags)
                    else -> ""
                },
                aggregation = aggregation,
                comparison = comparison,
                timeExpr = timeExpr,
            )
            scope.launch {
                saving = true
                try {
                    onSave(goal)
                    onDismiss()
                } catch (e: Exception) {
                    error = errorText(e)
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
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            error?.let {
                Text(it, color = MaterialTheme.colorScheme.error, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
            }
            OutlinedTextField(
                value = name,
                onValueChange = { name = it },
                label = { Text("Name") },
                isError = nameError,
                supportingText = if (nameError) ({ Text("Enter a name") }) else null,
                singleLine = true,
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
                modifier = Modifier.fillMaxWidth(),
            )
            DropdownField(
                label = "Tracks",
                options = GoalTargetColumn.entries,
                selected = targetCol,
                optionLabel = { it.label() },
                onSelect = { targetCol = it },
                modifier = Modifier.fillMaxWidth(),
            )
            when (targetCol) {
                GoalTargetColumn.BODY_METRIC -> DropdownField(
                    label = "Body metric",
                    options = bodyMetrics,
                    selected = bodyMetrics.firstOrNull { it.name == metric },
                    optionLabel = { if (it.unit.isEmpty()) it.name else "${it.name} (${it.unit})" },
                    onSelect = { metric = it.name },
                    placeholder = if (bodyMetrics.isEmpty()) "No body metrics yet" else null,
                    isError = metricError,
                    supportingText = when {
                        bodyMetrics.isEmpty() -> "Add body metrics from the Body page first"
                        metricError -> "Choose a body metric"
                        else -> null
                    },
                    modifier = Modifier.fillMaxWidth(),
                )
                GoalTargetColumn.TIME -> {
                    TagField(
                        tags = tags,
                        onChange = { tags = it },
                        namespaces = namespaces,
                        onNewNamespace = onNewNamespace,
                        colors = colors,
                        search = searchTags,
                        modifier = Modifier.fillMaxWidth(),
                    )
                    Text(
                        if (tagsError) "Add at least one tag" else "Time on these tags is added together.",
                        style = MaterialTheme.typography.bodySmall,
                        color = if (tagsError) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(horizontal = 16.dp),
                    )
                }
                else -> {}
            }
            DropdownField(
                label = "Repeats",
                options = GoalTimeExpr.entries,
                selected = timeExpr,
                optionLabel = { it.label() },
                onSelect = { timeExpr = it },
                modifier = Modifier.fillMaxWidth(),
            )
            DropdownField(
                label = "Count as",
                options = Aggregation.entries,
                selected = aggregation,
                optionLabel = { it.label() },
                onSelect = { aggregation = it },
                supportingText = "How the values in each period are combined",
                modifier = Modifier.fillMaxWidth(),
            )
            DropdownField(
                label = "Should be",
                options = GoalComparison.entries,
                selected = comparison,
                optionLabel = { it.label() },
                onSelect = { comparison = it },
                modifier = Modifier.fillMaxWidth(),
            )
            DecimalField(
                value = targetValue,
                onValueChange = { targetValue = it },
                label = "Target",
                suffix = unit.ifEmpty { null },
                imeAction = ImeAction.Done,
                modifier = Modifier.fillMaxWidth(),
            )
            Text(
                goalSentence(timeExpr, aggregation, goalSubject(targetCol, metric, tags), comparison, targetValue, unit),
                style = MaterialTheme.typography.bodyLarge,
                modifier = Modifier.padding(top = 8.dp),
            )
        }
    }
}
