package cc.headpats.karopon.ui.goals

import android.content.Context
import androidx.annotation.StringRes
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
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

@StringRes
fun GoalTargetColumn.labelRes(): Int = when (this) {
    GoalTargetColumn.CALORIES -> R.string.food_calories
    GoalTargetColumn.NET_CARBS -> R.string.food_net_carbs
    GoalTargetColumn.FAT -> R.string.food_fat
    GoalTargetColumn.CARBS -> R.string.food_carbs
    GoalTargetColumn.FIBRE -> R.string.food_fibre
    GoalTargetColumn.PROTEIN -> R.string.food_protein
    GoalTargetColumn.BLOOD_SUGAR -> R.string.event_blood_sugar
    GoalTargetColumn.BODY_METRIC -> R.string.goal_target_body_metric
    GoalTargetColumn.TIME -> R.string.goal_target_time
}

@StringRes
fun Aggregation.labelRes(): Int = when (this) {
    Aggregation.SUM -> R.string.goal_aggregation_sum
    Aggregation.AVG -> R.string.goal_aggregation_avg
    Aggregation.MIN -> R.string.goal_aggregation_min
    Aggregation.MAX -> R.string.goal_aggregation_max
}

@StringRes
fun GoalComparison.labelRes(): Int = when (this) {
    GoalComparison.EQUAL_TO -> R.string.goal_comparison_equal
    GoalComparison.LESS_THAN -> R.string.goal_comparison_less
    GoalComparison.GREATER_THAN -> R.string.goal_comparison_greater
    GoalComparison.LESS_THAN_OR_EQUAL_TO -> R.string.goal_comparison_at_most
    GoalComparison.GREATER_THAN_OR_EQUAL_TO -> R.string.goal_comparison_at_least
}

@StringRes
fun GoalTimeExpr.labelRes(): Int = when (this) {
    GoalTimeExpr.HOURLY -> R.string.goal_time_hourly
    GoalTimeExpr.DAILY -> R.string.goal_time_daily
    GoalTimeExpr.WEEKLY -> R.string.goal_time_weekly
    GoalTimeExpr.MONTHLY -> R.string.goal_time_monthly
    GoalTimeExpr.YEARLY -> R.string.goal_time_yearly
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
fun goalSubject(context: Context, targetCol: GoalTargetColumn, metric: String, tags: List<Tag>): String = when (targetCol) {
    GoalTargetColumn.BODY_METRIC -> metric.ifEmpty { context.getString(R.string.goal_subject_empty) }
    GoalTargetColumn.TIME -> tags.joinToString(", ").ifEmpty { context.getString(R.string.goal_subject_empty) }
    else -> context.getString(targetCol.labelRes()).lowercase()
}

/**
 * "Daily total of protein: at least 120 g". [subject] comes from [goalSubject]. The web's
 * sentence is "My Daily goal is for the Sum of my Protein to be Greater Than Or Equal To 120".
 */
fun goalSentence(
    context: Context,
    timeExpr: GoalTimeExpr,
    aggregation: Aggregation,
    subject: String,
    comparison: GoalComparison,
    target: Double,
    unit: String,
): String = context.getString(
    R.string.goal_sentence,
    context.getString(timeExpr.labelRes()),
    context.getString(aggregation.labelRes()).lowercase(),
    subject,
    context.getString(comparison.labelRes()).lowercase(),
    withUnit(target, unit),
)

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
    val context = LocalContext.current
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
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            error?.let {
                Text(it, color = MaterialTheme.colorScheme.error, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
            }
            OutlinedTextField(
                value = name,
                onValueChange = { name = it },
                label = { Text(stringResource(R.string.food_name)) },
                isError = nameError,
                supportingText = if (nameError) ({ Text(stringResource(R.string.food_name_error)) }) else null,
                singleLine = true,
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Done),
                modifier = Modifier.fillMaxWidth(),
            )
            DropdownField(
                label = stringResource(R.string.goal_tracks),
                options = GoalTargetColumn.entries,
                selected = targetCol,
                optionLabel = { context.getString(it.labelRes()) },
                onSelect = { targetCol = it },
                modifier = Modifier.fillMaxWidth(),
            )
            when (targetCol) {
                GoalTargetColumn.BODY_METRIC -> DropdownField(
                    label = stringResource(R.string.goal_target_body_metric),
                    options = bodyMetrics,
                    selected = bodyMetrics.firstOrNull { it.name == metric },
                    optionLabel = { if (it.unit.isEmpty()) it.name else "${it.name} (${it.unit})" },
                    onSelect = { metric = it.name },
                    placeholder = if (bodyMetrics.isEmpty()) stringResource(R.string.goal_no_body_metrics) else null,
                    isError = metricError,
                    supportingText = when {
                        bodyMetrics.isEmpty() -> stringResource(R.string.goal_add_body_metrics_first)
                        metricError -> stringResource(R.string.goal_choose_body_metric)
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
                        if (tagsError) stringResource(R.string.goal_tags_required) else stringResource(R.string.goal_tags_help),
                        style = MaterialTheme.typography.bodySmall,
                        color = if (tagsError) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(horizontal = 16.dp),
                    )
                }
                else -> {}
            }
            DropdownField(
                label = stringResource(R.string.goal_repeats),
                options = GoalTimeExpr.entries,
                selected = timeExpr,
                optionLabel = { context.getString(it.labelRes()) },
                onSelect = { timeExpr = it },
                modifier = Modifier.fillMaxWidth(),
            )
            DropdownField(
                label = stringResource(R.string.goal_count_as),
                options = Aggregation.entries,
                selected = aggregation,
                optionLabel = { context.getString(it.labelRes()) },
                onSelect = { aggregation = it },
                supportingText = stringResource(R.string.goal_aggregation_help),
                modifier = Modifier.fillMaxWidth(),
            )
            DropdownField(
                label = stringResource(R.string.goal_should_be),
                options = GoalComparison.entries,
                selected = comparison,
                optionLabel = { context.getString(it.labelRes()) },
                onSelect = { comparison = it },
                modifier = Modifier.fillMaxWidth(),
            )
            DecimalField(
                value = targetValue,
                onValueChange = { targetValue = it },
                label = stringResource(R.string.goal_target),
                suffix = unit.ifEmpty { null },
                imeAction = ImeAction.Done,
                modifier = Modifier.fillMaxWidth(),
            )
            Text(
                goalSentence(context, timeExpr, aggregation, goalSubject(context, targetCol, metric, tags), comparison, targetValue, unit),
                style = MaterialTheme.typography.bodyLarge,
                modifier = Modifier.padding(top = 8.dp),
            )
        }
    }
}
