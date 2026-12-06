package cc.headpats.karopon.ui.food

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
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
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import cc.headpats.karopon.R
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.EventLog
import cc.headpats.karopon.model.Food
import cc.headpats.karopon.ui.components.ConfirmDialog
import cc.headpats.karopon.ui.components.PageLoadFailed
import cc.headpats.karopon.ui.components.PageStatus
import cc.headpats.karopon.ui.components.SegmentedSwitch
import cc.headpats.karopon.ui.components.errorText
import kotlinx.coroutines.launch

private data class FoodEdit(val initial: Food, val isNew: Boolean)

private data class EventEdit(val mode: EventEditMode, val initial: EventLog?)

/**
 * Logged events (the web's events page) and the food library (its foods page), backed by the
 * server at [baseUrl]. Null while the local server is still starting.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun FoodPage(baseUrl: String?, modifier: Modifier = Modifier) {
    if (baseUrl == null) {
        PageStatus(stringResource(R.string.food_starting_server), modifier)
        return
    }
    val vm: FoodViewModel = viewModel(key = "food:$baseUrl") { FoodViewModel(ApiClient(baseUrl)) }
    LaunchedEffect(vm) { vm.refreshIfStale() }

    var view by rememberSaveable { mutableIntStateOf(0) }
    var foodEdit by remember { mutableStateOf<FoodEdit?>(null) }
    var eventEdit by remember { mutableStateOf<EventEdit?>(null) }
    var deleteFood by remember { mutableStateOf<Food?>(null) }
    var deleteLog by remember { mutableStateOf<EventLog?>(null) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()
    val user = vm.user
    val context = LocalContext.current

    // Failures after the first load keep showing the old data, with a message.
    LaunchedEffect(vm.loadError) {
        val error = vm.loadError
        if (error != null && user != null) {
            snackbar.showSnackbar(errorText(context, error))
        }
    }

    fun runAction(action: suspend () -> Unit) {
        scope.launch {
            try {
                action()
            } catch (e: Exception) {
                snackbar.showSnackbar(errorText(context, e))
            }
        }
    }

    Box(modifier = modifier.fillMaxSize()) {
        Column {
            SegmentedSwitch(listOf(stringResource(R.string.food_view_meals), stringResource(R.string.food_view_foods)), view, onSelect = { view = it })
            PullToRefreshBox(isRefreshing = vm.refreshing && user != null, onRefresh = vm::refresh, modifier = Modifier.weight(1f)) {
                when {
                    user == null && vm.loadError != null -> PageLoadFailed(errorText(context, vm.loadError!!), onRetry = vm::refresh)
                    user == null -> PageStatus(stringResource(R.string.food_loading), showProgress = true)
                    view == 0 -> MealList(
                        logs = vm.eventLogs,
                        user = user,
                        onEdit = { eventEdit = EventEdit(EventEditMode.EDIT, it) },
                        onCopy = { eventEdit = EventEdit(EventEditMode.COPY, it) },
                        onDelete = { deleteLog = it },
                    )
                    else -> FoodList(
                        foods = vm.foods,
                        user = user,
                        onEdit = { foodEdit = FoodEdit(it.scaledTo(displayPortion(it.unit)), isNew = false) },
                        onCopy = { foodEdit = FoodEdit(it.scaledTo(displayPortion(it.unit)).copy(id = 0), isNew = true) },
                        onDelete = { deleteFood = it },
                    )
                }
            }
        }

        if (user != null) {
            val fabLabel = if (view == 0) stringResource(R.string.food_new_event) else stringResource(R.string.food_new_food)
            ExtendedFloatingActionButton(
                text = { Text(fabLabel) },
                icon = { Icon(Icons.Filled.Add, contentDescription = null) },
                onClick = {
                    if (view == 0) {
                        eventEdit = EventEdit(EventEditMode.NEW, null)
                    } else {
                        foodEdit = FoodEdit(NewFood, isNew = true)
                    }
                },
                // The label doesn't reach the accessibility tree on its own, so name the button.
                modifier = Modifier
                    .align(Alignment.BottomEnd)
                    .padding(16.dp)
                    .semantics { contentDescription = fabLabel },
            )
        }
        SnackbarHost(snackbar, modifier = Modifier.align(Alignment.BottomCenter))
    }

    if (user != null) {
        foodEdit?.let { edit ->
            FoodEditorDialog(
                initial = edit.initial,
                title = if (edit.isNew) stringResource(R.string.food_new_food) else stringResource(R.string.food_edit_food),
                actionLabel = if (edit.isNew) stringResource(R.string.food_create) else stringResource(R.string.common_save),
                calorieFormula = user.calorieFormula,
                dataSources = vm.dataSources,
                onSearch = vm::searchDataSource,
                onSave = vm::saveFood,
                onDismiss = { foodEdit = null },
            )
        }
        eventEdit?.let { edit ->
            EventEditorDialog(
                mode = edit.mode,
                initial = edit.initial,
                user = user,
                foods = vm.foods,
                events = vm.events,
                eventLogs = vm.eventLogs,
                onSave = vm::saveEventLog,
                onDismiss = { eventEdit = null },
            )
        }
    }

    deleteLog?.let { log ->
        ConfirmDialog(
            message = stringResource(R.string.food_delete_event_message),
            confirmLabel = stringResource(R.string.common_delete),
            onConfirm = {
                deleteLog = null
                runAction { vm.deleteEventLog(log) }
            },
            onDismiss = { deleteLog = null },
        )
    }
    deleteFood?.let { food ->
        ConfirmDialog(
            message = stringResource(R.string.food_delete_food_message, food.name),
            confirmLabel = stringResource(R.string.common_delete),
            onConfirm = {
                deleteFood = null
                runAction { vm.deleteFood(food) }
            },
            onDismiss = { deleteFood = null },
        )
    }
}
