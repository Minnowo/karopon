package cc.headpats.karopon.ui.tags

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Checkbox
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.isValidTagColor
import cc.headpats.karopon.ui.components.AutocompleteField
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.resolveTagColor
import cc.headpats.karopon.ui.theme.LocalWebColors
import kotlinx.coroutines.launch

/**
 * Creates a tag, or renames one ([original] not null). Renaming onto a tag that exists fails
 * unless merge is on, which moves everything to the existing tag (the web's AddTagPanel).
 */
@Composable
fun TagEditorDialog(
    original: Tag?,
    namespaces: List<String>,
    onSave: suspend (tag: Tag, merge: Boolean) -> Unit,
    onDismiss: () -> Unit,
) {
    var namespace by remember { mutableStateOf(original?.namespace.orEmpty()) }
    var name by remember { mutableStateOf(original?.name.orEmpty()) }
    var merge by remember { mutableStateOf(false) }
    var attempted by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()

    val nsError = attempted && namespace.isBlank()
    val nameError = attempted && name.isBlank()

    AlertDialog(
        onDismissRequest = { if (!saving) onDismiss() },
        title = { Text(if (original == null) "New tag" else "Edit tag") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                error?.let {
                    Text(it, color = MaterialTheme.colorScheme.error, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
                }
                AutocompleteField(
                    query = namespace,
                    onQueryChange = { namespace = it.replace(":", "") },
                    options = namespaces,
                    searchText = { it },
                    onSelect = { namespace = it },
                    label = "Namespace",
                    isError = nsError,
                    supportingText = if (nsError) "Enter a namespace" else null,
                )
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text("Name") },
                    isError = nameError,
                    supportingText = if (nameError) ({ Text("Enter a name") }) else null,
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, imeAction = ImeAction.Done),
                    modifier = Modifier.fillMaxWidth(),
                )
                if (original != null) {
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        modifier = Modifier
                            .fillMaxWidth()
                            .toggleable(value = merge, role = Role.Checkbox, onValueChange = { merge = it }),
                    ) {
                        Checkbox(checked = merge, onCheckedChange = null)
                        Text("Merge if a tag with this name exists", modifier = Modifier.padding(start = 12.dp))
                    }
                }
            }
        },
        confirmButton = {
            TextButton(
                enabled = !saving,
                onClick = {
                    attempted = true
                    error = null
                    val tag = Tag(namespace.trim(), name.trim())
                    if (tag.namespace.isEmpty() || tag.name.isEmpty()) {
                        return@TextButton
                    }
                    scope.launch {
                        saving = true
                        try {
                            onSave(tag, merge)
                            onDismiss()
                        } catch (e: Exception) {
                            error = errorText(e)
                        } finally {
                            saving = false
                        }
                    }
                },
            ) { Text(if (original == null) "Create" else "Save") }
        },
        dismissButton = {
            TextButton(onClick = onDismiss, enabled = !saving) { Text("Cancel") }
        },
    )
}

/** Theme colors a tag namespace can use, as the web offers them. */
private val paletteColors = listOf("pink", "red", "yellow", "green", "blue").flatMap { c ->
    listOf("--color-c-$c" to c, "--color-c-l-$c" to "light $c", "--color-c-d-$c" to "dark $c")
}

/** Color swatch: filled with [color], or an outlined empty circle when there's none. */
@Composable
private fun Swatch(color: Color?, modifier: Modifier = Modifier, size: Int = 24) {
    val outline = MaterialTheme.colorScheme.outline
    Box(
        modifier = modifier
            .size(size.dp)
            .then(if (color != null) Modifier.background(color, CircleShape) else Modifier)
            .border(BorderStroke(1.dp, outline), CircleShape),
    )
}

/** Sets a color for each tag namespace (the web's tag colors panel). [colors] maps namespace to setting. */
@Composable
fun TagColorsDialog(
    namespaces: List<String>,
    colors: Map<String, String>,
    onSave: suspend (Map<String, String>) -> Unit,
    onDismiss: () -> Unit,
) {
    val draft = remember { mutableStateMapOf<String, String>().apply { namespaces.forEach { put(it, colors[it].orEmpty()) } } }
    var picking by remember { mutableStateOf<String?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val web = LocalWebColors.current

    FullScreenDialog(
        title = "Tag colors",
        actionLabel = "Save",
        busy = saving,
        onDismiss = onDismiss,
        onAction = {
            scope.launch {
                saving = true
                error = null
                try {
                    onSave(draft.toMap())
                    onDismiss()
                } catch (e: Exception) {
                    error = errorText(e)
                } finally {
                    saving = false
                }
            }
        },
    ) { padding ->
        LazyColumn(modifier = Modifier.padding(padding).consumeWindowInsets(padding)) {
            item {
                Column(modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp)) {
                    error?.let {
                        Text(it, color = MaterialTheme.colorScheme.error, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
                    }
                    Text(
                        "Each namespace's tags show in its color. Theme colors change with the color theme.",
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
            if (namespaces.isEmpty()) {
                item { Text("No namespaces yet.", modifier = Modifier.padding(16.dp)) }
            }
            items(namespaces) { ns ->
                val value = draft[ns].orEmpty()
                ListItem(
                    leadingContent = { Swatch(resolveTagColor(value, web)) },
                    headlineContent = { Text(ns) },
                    supportingContent = { Text(paletteColors.firstOrNull { it.first == value }?.second ?: value.ifEmpty { "Default" }) },
                    modifier = Modifier.clickable(onClickLabel = "Change color") { picking = ns },
                )
            }
        }
    }

    picking?.let { ns ->
        ColorPickerDialog(
            namespace = ns,
            initial = draft[ns].orEmpty(),
            onPick = {
                draft[ns] = it
                picking = null
            },
            onDismiss = { picking = null },
        )
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun ColorPickerDialog(namespace: String, initial: String, onPick: (String) -> Unit, onDismiss: () -> Unit) {
    var value by remember { mutableStateOf(initial) }
    val web = LocalWebColors.current
    val invalid = value.isNotBlank() && !isValidTagColor(value.trim())

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Color for $namespace") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    paletteColors.forEach { (setting, label) ->
                        val selected = value.trim() == setting
                        Swatch(
                            color = resolveTagColor(setting, web),
                            size = 40,
                            modifier = Modifier
                                .then(if (selected) Modifier.border(3.dp, MaterialTheme.colorScheme.primary, CircleShape) else Modifier)
                                .selectable(selected = selected, role = Role.RadioButton, onClick = { value = setting })
                                .semantics { contentDescription = label },
                        )
                    }
                }
                OutlinedTextField(
                    value = value,
                    onValueChange = { value = it },
                    label = { Text("Custom color") },
                    placeholder = { Text("#rrggbb") },
                    isError = invalid,
                    supportingText = { Text(if (invalid) "Must be #rgb, #rrggbb or --name" else "A hex color, or a theme color above") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(autoCorrectEnabled = false),
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        },
        confirmButton = {
            TextButton(onClick = { onPick(value.trim()) }, enabled = !invalid) { Text("OK") }
        },
        dismissButton = {
            Row {
                // No color: tags in this namespace use the default.
                TextButton(onClick = { onPick("") }) { Text("Clear") }
                TextButton(onClick = onDismiss) { Text("Cancel") }
            }
        },
    )
}
