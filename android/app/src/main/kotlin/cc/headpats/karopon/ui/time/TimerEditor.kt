package cc.headpats.karopon.ui.time

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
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
import androidx.compose.runtime.mutableLongStateOf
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
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.Timespan
import cc.headpats.karopon.ui.components.DateTimeFields
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.TagField
import cc.headpats.karopon.ui.components.errorText
import kotlinx.coroutines.launch

/**
 * Starts a new timer with tags and a note, or edits one ([original] not null): its tags, note,
 * start, and stop if it has stopped. The web splits these across its timer panel; here they're
 * one form.
 */
@Composable
fun TimerEditorDialog(
    original: Timespan?,
    namespaces: List<String>,
    colors: Map<String, String>,
    searchTags: suspend (String, String) -> List<Tag>,
    onNewNamespace: (String) -> Unit,
    onSave: suspend (Timespan) -> Unit,
    onDismiss: () -> Unit,
) {
    val isNew = original == null
    val running = original?.isRunning ?: true
    var tags by remember { mutableStateOf(original?.tags.orEmpty()) }
    var note by remember { mutableStateOf(original?.note.orEmpty()) }
    var start by remember { mutableLongStateOf(original?.startTime ?: 0L) }
    var stop by remember { mutableLongStateOf(original?.stopTime ?: 0L) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val context = LocalContext.current

    val timesInvalid = !isNew && !running && stop < start

    FullScreenDialog(
        title = if (isNew) stringResource(R.string.time_timer_new) else stringResource(R.string.time_timer_edit),
        actionLabel = if (isNew) stringResource(R.string.time_start) else stringResource(R.string.common_save),
        busy = saving,
        onDismiss = onDismiss,
        onAction = {
            if (timesInvalid) {
                return@FullScreenDialog
            }
            // Like the web: an empty note is no note.
            val span = Timespan(original?.id ?: 0, start, if (running) 0 else stop, note.trim().ifEmpty { null }, tags)
            scope.launch {
                saving = true
                error = null
                try {
                    onSave(span)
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
            if (isNew) {
                Text(
                    stringResource(R.string.time_timer_help),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            } else {
                Text(stringResource(R.string.time_start_time), style = MaterialTheme.typography.labelLarge)
                DateTimeFields(millis = start, onChange = { start = it }, label = stringResource(R.string.time_start_time))
                if (!running) {
                    Text(stringResource(R.string.time_stop_time), style = MaterialTheme.typography.labelLarge)
                    DateTimeFields(millis = stop, onChange = { stop = it }, label = stringResource(R.string.time_stop_time))
                    if (timesInvalid) {
                        Text(
                            stringResource(R.string.time_stop_before_start),
                            color = MaterialTheme.colorScheme.error,
                            style = MaterialTheme.typography.bodySmall,
                            modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite },
                        )
                    }
                }
            }

            TagField(
                tags = tags,
                onChange = { tags = it },
                namespaces = namespaces,
                onNewNamespace = onNewNamespace,
                colors = colors,
                search = searchTags,
                modifier = Modifier.fillMaxWidth(),
            )

            OutlinedTextField(
                value = note,
                onValueChange = { note = it },
                label = { Text(stringResource(R.string.time_note)) },
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
                modifier = Modifier
                    .fillMaxWidth()
                    .heightIn(min = 120.dp),
            )
        }
    }
}
