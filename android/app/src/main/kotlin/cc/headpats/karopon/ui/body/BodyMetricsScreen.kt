package cc.headpats.karopon.ui.body

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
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
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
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
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.BodyMetric
import cc.headpats.karopon.ui.components.ConfirmDialog
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.components.errorText
import kotlinx.coroutines.launch

/** The things a user measures, like weight or waist (the web's body metrics page). */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun BodyMetricsScreen(baseUrl: String, onBack: () -> Unit) {
    val context = LocalContext.current
    val vm = bodyViewModel(baseUrl)
    LaunchedEffect(vm) { vm.refreshIfStale() }

    var creating by remember { mutableStateOf(false) }
    var deleting by remember { mutableStateOf<BodyMetric?>(null) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()
    val newMetricLabel = stringResource(R.string.body_new_metric)
    val deleteLabel = stringResource(R.string.common_delete)

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.home_menu_body_metrics)) },
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = stringResource(R.string.common_back))
                    }
                },
            )
        },
        floatingActionButton = {
            if (vm.loaded) {
                ExtendedFloatingActionButton(
                    text = { Text(newMetricLabel) },
                    icon = { Icon(Icons.Filled.Add, contentDescription = null) },
                    onClick = { creating = true },
                    modifier = Modifier.semantics { contentDescription = newMetricLabel },
                )
            }
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        val modifier = Modifier.padding(padding).consumeWindowInsets(padding)
        when {
            !vm.loaded && vm.loadError != null -> Column(
                modifier = modifier.fillMaxSize().padding(32.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically),
            ) {
                Text(errorText(context, vm.loadError!!), style = MaterialTheme.typography.bodyLarge)
                Button(onClick = vm::refresh) { Text(stringResource(R.string.component_try_again)) }
            }
            !vm.loaded -> Box(modifier = modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator()
            }
            else -> LazyColumn(modifier = modifier, contentPadding = PaddingValues(bottom = 88.dp)) {
                item {
                    Text(
                        stringResource(R.string.body_metrics_help),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp),
                    )
                }
                if (vm.metrics.isEmpty()) {
                    item {
                        Text(
                            stringResource(R.string.body_metrics_none),
                            style = MaterialTheme.typography.bodyLarge,
                            modifier = Modifier.padding(16.dp),
                        )
                    }
                }
                items(vm.metrics, key = { it.id }) { metric ->
                    ListItem(
                        headlineContent = { Text(metric.name) },
                        supportingContent = if (metric.unit.isNotEmpty()) ({ Text(metric.unit) }) else null,
                        trailingContent = {
                            OverflowMenu(
                                stringResource(R.string.food_actions_for, metric.name),
                                listOf(MenuAction(deleteLabel, destructive = true) { deleting = metric }),
                            )
                        },
                    )
                }
            }
        }
    }

    if (creating) {
        NewMetricDialog(onCreate = vm::createMetric, onDismiss = { creating = false })
    }
    deleting?.let { metric ->
        ConfirmDialog(
            message = stringResource(R.string.body_delete_metric_message, metric.name),
            confirmLabel = deleteLabel,
            onConfirm = {
                deleting = null
                scope.launch {
                    try {
                        vm.deleteMetric(metric)
                    } catch (e: Exception) {
                        snackbar.showSnackbar(errorText(context, e))
                    }
                }
            },
            onDismiss = { deleting = null },
        )
    }
}

/** Name and unit for a new metric (the web's AddBodyMetricPanel). */
@Composable
private fun NewMetricDialog(onCreate: suspend (name: String, unit: String) -> Unit, onDismiss: () -> Unit) {
    val context = LocalContext.current
    var name by remember { mutableStateOf("") }
    var unit by remember { mutableStateOf("") }
    var attempted by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val nameError = attempted && name.isBlank()

    fun save() {
        attempted = true
        error = null
        if (name.isBlank()) {
            return
        }
        scope.launch {
            saving = true
            try {
                onCreate(name.trim(), unit.trim())
                onDismiss()
            } catch (e: Exception) {
                error = errorText(context, e)
            } finally {
                saving = false
            }
        }
    }

    AlertDialog(
        onDismissRequest = { if (!saving) onDismiss() },
        title = { Text(stringResource(R.string.body_new_metric_title)) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                error?.let {
                    Text(it, color = MaterialTheme.colorScheme.error, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
                }
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text(stringResource(R.string.food_name)) },
                    placeholder = { Text(stringResource(R.string.body_name_placeholder)) },
                    isError = nameError,
                    supportingText = if (nameError) ({ Text(stringResource(R.string.food_name_error)) }) else null,
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Next),
                    modifier = Modifier.fillMaxWidth(),
                )
                OutlinedTextField(
                    value = unit,
                    onValueChange = { unit = it },
                    label = { Text(stringResource(R.string.body_unit_optional)) },
                    placeholder = { Text("cm") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, imeAction = ImeAction.Done),
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        },
        confirmButton = {
            TextButton(onClick = ::save, enabled = !saving) { Text(stringResource(R.string.food_create)) }
        },
        dismissButton = {
            TextButton(onClick = onDismiss, enabled = !saving) { Text(stringResource(R.string.common_cancel)) }
        },
    )
}
