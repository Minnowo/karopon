package cc.headpats.karopon.ui.tags

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.ui.components.ConfirmDialog
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.components.TagChip
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.time.timeViewModel
import kotlinx.coroutines.launch

/** A tag being created (null) or edited. */
private data class TagEdit(val original: Tag?)

/** Every tag, with create, rename or merge, delete, and namespace colors (the web's tags page). */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TagsScreen(baseUrl: String, onBack: () -> Unit) {
    val context = LocalContext.current
    val vm = timeViewModel(baseUrl)
    LaunchedEffect(vm) { vm.loadTags() }

    var search by rememberSaveable { mutableStateOf("") }
    var edit by remember { mutableStateOf<TagEdit?>(null) }
    var deleting by remember { mutableStateOf<Tag?>(null) }
    var editingColors by remember { mutableStateOf(false) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()
    val colors = vm.colorMap
    val newTag = stringResource(R.string.tags_new_tag)

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.tags_title)) },
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = stringResource(R.string.common_back))
                    }
                },
                actions = {
                    TextButton(onClick = { editingColors = true }) { Text(stringResource(R.string.tags_colors)) }
                },
            )
        },
        floatingActionButton = {
            ExtendedFloatingActionButton(
                text = { Text(newTag) },
                icon = { Icon(Icons.Filled.Add, contentDescription = null) },
                onClick = { edit = TagEdit(null) },
                modifier = Modifier.semantics { contentDescription = newTag },
            )
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        val all = vm.tags
        if (all == null) {
            Box(modifier = Modifier.fillMaxSize().padding(padding), contentAlignment = Alignment.Center) {
                CircularProgressIndicator()
            }
            return@Scaffold
        }
        val q = search.trim().lowercase()
        val shown = if (q.isEmpty()) all else all.filter { q in it.namespace.lowercase() || q in it.name.lowercase() }

        LazyColumn(
            modifier = Modifier.padding(padding).consumeWindowInsets(padding),
            contentPadding = PaddingValues(bottom = 88.dp),
        ) {
            item {
                OutlinedTextField(
                    value = search,
                    onValueChange = { search = it },
                    label = { Text(stringResource(R.string.tags_search)) },
                    leadingIcon = { Icon(Icons.Filled.Search, contentDescription = null) },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
                    modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp),
                )
            }
            if (shown.isEmpty()) {
                item {
                    Text(
                        if (all.isEmpty()) {
                            stringResource(R.string.tags_empty)
                        } else {
                            stringResource(R.string.tags_no_match, search.trim())
                        },
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(16.dp),
                    )
                }
            }
            items(shown, key = { it.toString() }) { tag ->
                ListItem(
                    headlineContent = { TagChip(tag, colors) },
                    trailingContent = {
                        OverflowMenu(
                            stringResource(R.string.tags_actions, tag),
                            listOf(
                                MenuAction(stringResource(R.string.common_edit)) { edit = TagEdit(tag) },
                                MenuAction(stringResource(R.string.common_delete), destructive = true) { deleting = tag },
                            ),
                        )
                    },
                )
            }
        }
    }

    edit?.let { current ->
        TagEditorDialog(
            original = current.original,
            namespaces = vm.namespaces,
            onSave = { tag, merge ->
                val original = current.original
                if (original == null) vm.createTag(tag) else vm.renameTag(original, tag, merge)
            },
            onDismiss = { edit = null },
        )
    }
    deleting?.let { tag ->
        ConfirmDialog(
            message = stringResource(R.string.tags_delete_message, tag),
            confirmLabel = stringResource(R.string.common_delete),
            onConfirm = {
                deleting = null
                scope.launch {
                    try {
                        vm.deleteTag(tag)
                    } catch (e: Exception) {
                        snackbar.showSnackbar(errorText(context, e))
                    }
                }
            },
            onDismiss = { deleting = null },
        )
    }
    if (editingColors) {
        TagColorsDialog(
            namespaces = vm.namespaces,
            colors = colors,
            onSave = vm::saveTagColors,
            onDismiss = { editingColors = false },
        )
    }
}

