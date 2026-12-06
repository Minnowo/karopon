package cc.headpats.karopon.ui.components

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExposedDropdownMenuBox
import androidx.compose.material3.ExposedDropdownMenuDefaults
import androidx.compose.material3.MenuAnchorType
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.hasNamespace
import cc.headpats.karopon.model.isValidTag
import cc.headpats.karopon.model.splitTag
import kotlinx.coroutines.delay

private const val SEARCH_DELAY_MS = 300L

private sealed interface Suggestion {
    @Composable
    fun label(): String

    data class PickNamespace(val namespace: String) : Suggestion {
        @Composable override fun label() = "$namespace:"
    }

    data class NewNamespace(val namespace: String) : Suggestion {
        @Composable override fun label() = stringResource(R.string.component_tag_new_namespace, namespace)
    }

    data class Existing(val tag: Tag) : Suggestion {
        @Composable override fun label() = tag.toString()
    }

    data class NewTag(val tag: Tag) : Suggestion {
        @Composable override fun label() = stringResource(R.string.component_tag_add_new, tag)
    }
}

/**
 * Edits a list of namespace:name tags, like the web's TagInput. Type a namespace (suggested from
 * [namespaces]), then ':' and a name (searched on the server with [search]). Adding a tag that's
 * already in the list removes it instead.
 *
 * @param colors namespace to tag color setting, for the chips.
 * @param onNewNamespace called when a tag adds a namespace that wasn't in [namespaces].
 */
@OptIn(ExperimentalMaterial3Api::class, ExperimentalLayoutApi::class)
@Composable
fun TagField(
    tags: List<Tag>,
    onChange: (List<Tag>) -> Unit,
    namespaces: List<String>,
    onNewNamespace: (String) -> Unit,
    colors: Map<String, String>,
    search: suspend (namespace: String, query: String) -> List<Tag>,
    modifier: Modifier = Modifier,
    label: String = stringResource(R.string.component_tag_add),
) {
    var input by remember { mutableStateOf(TextFieldValue("")) }
    var expanded by remember { mutableStateOf(false) }
    var found by remember { mutableStateOf<List<Tag>>(emptyList()) }
    val text = input.text.trim()
    val typingName = hasNamespace(text)

    // Tag names come from the server, debounced while typing.
    LaunchedEffect(text) {
        found = emptyList()
        if (typingName) {
            delay(SEARCH_DELAY_MS)
            val partial = splitTag(text)
            found = runCatching { search(partial.namespace, partial.name) }.getOrDefault(emptyList())
        }
    }

    val suggestions = buildList {
        if (!typingName) {
            namespaces.filter { it.startsWith(text) }.forEach { add(Suggestion.PickNamespace(it)) }
            if (text.isNotEmpty() && !text.startsWith(":") && text !in namespaces) {
                add(Suggestion.NewNamespace(text.removeSuffix(":")))
            }
        } else {
            found.forEach { add(Suggestion.Existing(it)) }
            val typed = splitTag(text)
            if (isValidTag(text) && found.none { it == typed }) {
                add(Suggestion.NewTag(typed))
            }
        }
    }

    fun setInput(value: String) {
        input = TextFieldValue(value, selection = TextRange(value.length))
    }

    fun addTag(tag: Tag) {
        if (tag in tags) {
            onChange(tags - tag)
        } else {
            if (tag.namespace !in namespaces) {
                onNewNamespace(tag.namespace)
            }
            onChange(tags + tag)
        }
        setInput("")
    }

    fun choose(suggestion: Suggestion) {
        when (suggestion) {
            is Suggestion.PickNamespace -> setInput("${suggestion.namespace}:")
            is Suggestion.NewNamespace -> setInput("${suggestion.namespace}:")
            is Suggestion.Existing -> addTag(suggestion.tag)
            is Suggestion.NewTag -> addTag(suggestion.tag)
        }
    }

    Column(modifier = modifier, verticalArrangement = Arrangement.spacedBy(4.dp)) {
        if (tags.isNotEmpty()) {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                tags.forEach { tag ->
                    RemovableTagChip(tag, colors, onRemove = { onChange(tags - tag) })
                }
            }
        }
        val showMenu = expanded && suggestions.isNotEmpty()
        ExposedDropdownMenuBox(expanded = showMenu, onExpandedChange = { expanded = it }) {
            OutlinedTextField(
                value = input,
                onValueChange = {
                    input = it
                    expanded = true
                },
                label = { Text(label) },
                placeholder = { Text("namespace:name") },
                singleLine = true,
                keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, imeAction = ImeAction.Done),
                keyboardActions = KeyboardActions(onDone = {
                    when {
                        isValidTag(text) -> addTag(splitTag(text))
                        text.isNotEmpty() && !typingName -> setInput("${text.removeSuffix(":")}:")
                    }
                }),
                modifier = Modifier
                    .menuAnchor(MenuAnchorType.PrimaryEditable)
                    .fillMaxWidth(),
            )
            ExposedDropdownMenu(expanded = showMenu, onDismissRequest = { expanded = false }) {
                suggestions.forEach { suggestion ->
                    DropdownMenuItem(
                        text = { Text(suggestion.label()) },
                        onClick = { choose(suggestion) },
                        contentPadding = ExposedDropdownMenuDefaults.ItemContentPadding,
                    )
                }
            }
        }
    }
}
