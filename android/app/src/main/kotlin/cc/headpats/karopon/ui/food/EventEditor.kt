package cc.headpats.karopon.ui.food

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.Event
import cc.headpats.karopon.model.EventLog
import cc.headpats.karopon.model.Food
import cc.headpats.karopon.model.UserSettings
import cc.headpats.karopon.model.injectionSiteRes
import cc.headpats.karopon.ui.components.AutocompleteField
import cc.headpats.karopon.ui.components.DateTimeFields
import cc.headpats.karopon.ui.components.DecimalField
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatAmount
import cc.headpats.karopon.ui.components.formatCalories
import kotlinx.coroutines.launch

/** How the event editor was opened. */
enum class EventEditMode { NEW, COPY, EDIT }

/**
 * Log, copy or edit an event and its foods (the web's AddEventsPanel). Diabetes fields only show
 * when the user has them turned on.
 */
@Composable
fun EventEditorDialog(
    mode: EventEditMode,
    initial: EventLog?,
    user: UserSettings,
    foods: List<Food>,
    events: List<Event>,
    eventLogs: List<EventLog>,
    onSave: suspend (EventLog) -> Unit,
    onDismiss: () -> Unit,
) {
    val draft = remember { EventDraft(user, foods, initial, keepTime = mode == EventEditMode.EDIT) }
    var attempted by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val context = LocalContext.current

    val nameError = attempted && draft.event.isBlank()

    FullScreenDialog(
        title = if (mode == EventEditMode.EDIT) stringResource(R.string.event_edit) else stringResource(R.string.event_new),
        actionLabel = if (mode == EventEditMode.EDIT) stringResource(R.string.common_save) else stringResource(R.string.event_create),
        busy = saving,
        onDismiss = onDismiss,
        onAction = {
            attempted = true
            error = null
            if (draft.event.isBlank()) {
                return@FullScreenDialog
            }
            scope.launch {
                saving = true
                try {
                    onSave(draft.toEventLog(if (mode == EventEditMode.EDIT) initial?.id ?: 0 else 0))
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

            AutocompleteField(
                query = draft.event,
                onQueryChange = { draft.event = it },
                options = events,
                searchText = { it.name },
                onSelect = { draft.selectEvent(it.name, eventLogs) },
                label = stringResource(R.string.event_event),
                isError = nameError,
                supportingText = if (nameError) stringResource(R.string.event_name_error) else null,
                modifier = Modifier.fillMaxWidth(),
            )

            DateTimeFields(millis = draft.time, onChange = { draft.time = it }, label = stringResource(R.string.event_event))

            if (user.showDiabetes) {
                DecimalField(draft.bloodSugar, { draft.bloodSugar = it }, stringResource(R.string.event_blood_sugar), modifier = Modifier.fillMaxWidth())
            }

            Text(
                stringResource(R.string.event_foods),
                style = MaterialTheme.typography.titleSmall,
                color = MaterialTheme.colorScheme.primary,
                modifier = Modifier
                    .padding(top = 16.dp)
                    .semantics { heading() },
            )
            draft.rows.forEach { row ->
                key(row.key) {
                    FoodRowEditor(row, draft, foods, user)
                }
            }

            Summary(draft, user)

            if (user.showDiabetes) {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    DecimalField(
                        draft.insulinToCarbRatio,
                        { draft.insulinToCarbRatio = it },
                        stringResource(R.string.event_insulin_to_carb_ratio),
                        modifier = Modifier.weight(1f),
                    )
                    DecimalField(
                        draft.insulinTaken,
                        { draft.insulinTaken = it },
                        stringResource(R.string.event_insulin_taken),
                        suffix = "u",
                        imeAction = ImeAction.Done,
                        modifier = Modifier.weight(1f),
                    )
                }
            }
        }
    }
}

@Composable
private fun FoodRowEditor(row: FoodRow, draft: EventDraft, foods: List<Food>, user: UserSettings) {
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            AutocompleteField(
                query = row.name,
                onQueryChange = { draft.rename(row, it) },
                options = foods,
                searchText = { it.name },
                displayText = { "${it.name} (${it.unit})" },
                onSelect = { draft.select(row, it) },
                label = stringResource(R.string.event_food),
                modifier = Modifier.weight(1f),
            )
            if (!row.isBlank) {
                IconButton(onClick = { draft.remove(row) }) {
                    Icon(Icons.Filled.Delete, contentDescription = stringResource(R.string.event_remove_food, row.name))
                }
            }
        }
        if (!row.isBlank) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                DecimalField(
                    value = row.portion,
                    onValueChange = { draft.setPortion(row, it) },
                    label = stringResource(R.string.event_amount),
                    suffix = row.unit.ifBlank { null },
                    modifier = Modifier.width(150.dp),
                )
                val m = row.macros
                Text(
                    stringResource(
                        R.string.event_food_nutrition,
                        formatCalories(m.calories(user.calorieFormula)),
                        formatAmount(m.netCarbs),
                        formatAmount(m.fat),
                        formatAmount(m.carb),
                        formatAmount(m.fibre),
                        formatAmount(m.protein),
                    ),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.weight(1f),
                )
            }
        }
    }
}

@Composable
private fun Summary(draft: EventDraft, user: UserSettings) {
    val totals = draft.totals
    Card(
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerHigh),
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 8.dp),
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            SummaryStat(stringResource(R.string.event_calories), formatCalories(totals.calories(user.calorieFormula)))
            SummaryStat(stringResource(R.string.event_net_carbs), "${formatAmount(totals.netCarbs)} g")
            if (user.showDiabetes) {
                SummaryStat(stringResource(R.string.event_insulin_calc), "${formatAmount(draft.recommendedInsulin)} u")
                // Injection and finger-prick site, rotating daily.
                SummaryStat(stringResource(R.string.event_site), stringResource(injectionSiteRes(draft.time)))
            }
        }
    }
}

@Composable
private fun SummaryStat(label: String, value: String) {
    Column(modifier = Modifier.semantics(mergeDescendants = true) {}) {
        Text(label, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Text(value, style = MaterialTheme.typography.titleMedium)
    }
}
