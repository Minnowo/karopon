package cc.headpats.karopon.ui.activity

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.selection.toggleable
import androidx.compose.material3.ListItem
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.data.SampleData
import cc.headpats.karopon.model.Reminder
import cc.headpats.karopon.ui.components.SegmentedSwitch
import cc.headpats.karopon.ui.components.formatDuration
import cc.headpats.karopon.ui.workout.WorkoutsView

/**
 * Movement reminders and their activities (the web's activity page), and workouts (its workout
 * page). [onOpenExercises] and [onOpenRunner] open those workout screens over the tabs.
 */
@Composable
fun ActivityPage(baseUrl: String?, onOpenExercises: () -> Unit, onOpenRunner: () -> Unit, modifier: Modifier = Modifier) {
    var view by rememberSaveable { mutableIntStateOf(0) }

    Column(modifier = modifier.fillMaxSize()) {
        SegmentedSwitch(
            listOf(stringResource(R.string.activity_view_reminders), stringResource(R.string.activity_view_workouts)),
            view,
            onSelect = { view = it },
        )
        when (view) {
            0 -> ReminderList()
            else -> WorkoutsView(baseUrl, onOpenExercises, onOpenRunner)
        }
    }
}

@Composable
private fun ReminderList() {
    LazyColumn(contentPadding = PaddingValues(bottom = 16.dp)) {
        items(SampleData.reminders, key = { it.id }) { reminder ->
            ReminderRow(reminder)
        }
    }
}

@Composable
private fun ReminderRow(reminder: Reminder) {
    // Local only until this talks to the server.
    var enabled by remember { mutableStateOf(reminder.enabled) }
    val every = formatDuration(reminder.intervalMinutes * 60_000L)
    val kind = if (reminder.isAlarm) {
        stringResource(R.string.activity_kind_alarm)
    } else {
        stringResource(R.string.activity_kind_notification)
    }
    val noActivities = stringResource(R.string.activity_no_activities)
    val activities = reminder.activities.joinToString { it.name }.ifEmpty { noActivities }

    ListItem(
        headlineContent = { Text(reminder.name) },
        supportingContent = { Text("${stringResource(R.string.activity_reminder_every, kind, every)}\n$activities") },
        // The whole row toggles; the Switch is just the indicator.
        trailingContent = { Switch(checked = enabled, onCheckedChange = null) },
        modifier = Modifier.toggleable(value = enabled, role = Role.Switch, onValueChange = { enabled = it }),
    )
}
