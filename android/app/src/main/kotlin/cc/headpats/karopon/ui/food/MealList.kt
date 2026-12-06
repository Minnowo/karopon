package cc.headpats.karopon.ui.food

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.MoreVert
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedCard
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.EventLog
import cc.headpats.karopon.model.Macros
import cc.headpats.karopon.model.UserSettings
import cc.headpats.karopon.model.macros
import cc.headpats.karopon.ui.components.formatAmount
import cc.headpats.karopon.ui.components.formatCalories
import cc.headpats.karopon.ui.components.formatTime
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

/** Logged events, newest first, with today's totals on top. */
@Composable
fun MealList(
    logs: List<EventLog>,
    user: UserSettings,
    onEdit: (EventLog) -> Unit,
    onCopy: (EventLog) -> Unit,
    onDelete: (EventLog) -> Unit,
) {
    val today = LocalDate.now()
    val todayTotal = logs
        .filter { Instant.ofEpochMilli(it.userTime).atZone(ZoneId.systemDefault()).toLocalDate() == today }
        .fold(Macros.Zero) { total, log -> total + log.macros }

    LazyColumn(
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, bottom = FabListPadding.calculateBottomPadding()),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        item { DaySummary(todayTotal, user) }
        if (logs.isEmpty()) {
            item {
                Text(
                    stringResource(R.string.food_nothing_logged),
                    style = MaterialTheme.typography.bodyLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(vertical = 32.dp),
                )
            }
        }
        items(logs, key = { it.id }) { log ->
            EventCard(log, user, onEdit = { onEdit(log) }, onCopy = { onCopy(log) }, onDelete = { onDelete(log) })
        }
    }
}

@Composable
private fun DaySummary(total: Macros, user: UserSettings) {
    Column(modifier = Modifier.padding(top = 8.dp)) {
        Text(stringResource(R.string.food_today), style = MaterialTheme.typography.titleSmall, color = MaterialTheme.colorScheme.primary, modifier = Modifier.semantics { heading() })
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(vertical = 8.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            Stat(stringResource(R.string.food_calories), formatCalories(total.calories(user.calorieFormula)))
            Stat(stringResource(R.string.food_net_carbs), "${formatAmount(total.netCarbs)} g")
            Stat(stringResource(R.string.food_protein), "${formatAmount(total.protein)} g")
            Stat(stringResource(R.string.food_fat), "${formatAmount(total.fat)} g")
        }
    }
}

@Composable
private fun Stat(label: String, value: String) {
    Column(modifier = Modifier.semantics(mergeDescendants = true) {}) {
        Text(label, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Text(value, style = MaterialTheme.typography.titleMedium)
    }
}

@Composable
private fun EventCard(log: EventLog, user: UserSettings, onEdit: () -> Unit, onCopy: () -> Unit, onDelete: () -> Unit) {
    val context = LocalContext.current
    val total = log.macros
    OutlinedCard(onClick = onEdit, modifier = Modifier.fillMaxWidth()) {
        Column(modifier = Modifier.padding(start = 16.dp, bottom = 16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(modifier = Modifier.weight(1f).padding(top = 12.dp)) {
                    Text(log.event, style = MaterialTheme.typography.titleMedium, modifier = Modifier.semantics { heading() })
                    Text(formatTime(context, log.userTime), style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
                ActionsMenu(stringResource(R.string.food_actions_for, log.event), onEdit, onCopy, onDelete)
            }
            Text(
                stringResource(R.string.food_summary_net_carbs, formatCalories(total.calories(user.calorieFormula)), formatAmount(total.netCarbs)),
                style = MaterialTheme.typography.bodyMedium,
            )
            if (user.showDiabetes) {
                Text(
                    stringResource(
                        R.string.food_insulin_summary,
                        formatAmount(log.bloodGlucose),
                        formatAmount(log.insulinToCarbRatio),
                        formatAmount(log.actualInsulinTaken),
                        formatAmount(log.recommendedInsulinAmount),
                    ),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(end = 16.dp),
                )
            }
            if (log.foods.isNotEmpty()) {
                HorizontalDivider(modifier = Modifier.padding(top = 8.dp, bottom = 4.dp, end = 16.dp), color = MaterialTheme.colorScheme.outlineVariant)
                log.foods.forEach { food ->
                    Row(modifier = Modifier.fillMaxWidth().padding(end = 16.dp), horizontalArrangement = Arrangement.SpaceBetween) {
                        Text(stringResource(R.string.food_event_food, food.name, formatAmount(food.portion), food.unit), style = MaterialTheme.typography.bodyMedium, modifier = Modifier.weight(1f))
                        Text("${formatAmount(food.macros.netCarbs)} g", style = MaterialTheme.typography.bodyMedium)
                    }
                }
            }
        }
    }
}

/** Overflow menu with the same actions as the web's dropdown: copy, edit, delete. */
@Composable
fun ActionsMenu(description: String, onEdit: (() -> Unit)?, onCopy: () -> Unit, onDelete: () -> Unit) {
    var open by remember { mutableStateOf(false) }
    Box {
        IconButton(onClick = { open = true }) {
            Icon(Icons.Filled.MoreVert, contentDescription = description)
        }
        DropdownMenu(expanded = open, onDismissRequest = { open = false }) {
            DropdownMenuItem(text = { Text(stringResource(R.string.food_copy)) }, onClick = { open = false; onCopy() })
            onEdit?.let { edit ->
                DropdownMenuItem(text = { Text(stringResource(R.string.common_edit)) }, onClick = { open = false; edit() })
            }
            DropdownMenuItem(
                text = { Text(stringResource(R.string.common_delete), color = MaterialTheme.colorScheme.error) },
                onClick = { open = false; onDelete() },
            )
        }
    }
}
