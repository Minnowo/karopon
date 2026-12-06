package cc.headpats.karopon.ui.workout

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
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
import cc.headpats.karopon.model.Exercise
import cc.headpats.karopon.model.asText
import cc.headpats.karopon.ui.components.ConfirmDialog
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.components.PageLoadFailed
import cc.headpats.karopon.ui.components.errorText
import kotlinx.coroutines.launch

/** An exercise being created or edited. */
private data class ExerciseEdit(val exercise: Exercise, val isNew: Boolean)

/** The exercises workouts are built from (the web's Exercises tab). */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ExercisesScreen(baseUrl: String, onBack: () -> Unit) {
    val vm = workoutViewModel(baseUrl)
    LaunchedEffect(vm) { vm.refreshIfStale() }
    val context = LocalContext.current
    val newExercise = stringResource(R.string.exercise_new)

    var edit by remember { mutableStateOf<ExerciseEdit?>(null) }
    var deleting by remember { mutableStateOf<Exercise?>(null) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()

    fun run(action: suspend () -> Unit) {
        scope.launch {
            try {
                action()
            } catch (e: Exception) {
                snackbar.showSnackbar(errorText(context, e))
            }
        }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.exercise_title)) },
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
                    text = { Text(newExercise) },
                    icon = { Icon(Icons.Filled.Add, contentDescription = null) },
                    onClick = { edit = ExerciseEdit(Exercise(0, "", ""), isNew = true) },
                    modifier = Modifier.semantics { contentDescription = newExercise },
                )
            }
        },
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        val modifier = Modifier.padding(padding).consumeWindowInsets(padding)
        when {
            !vm.loaded && vm.loadError != null -> PageLoadFailed(errorText(context, vm.loadError!!), onRetry = vm::refresh, modifier = modifier)
            !vm.loaded -> Box(modifier = modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator()
            }
            else -> LazyColumn(modifier = modifier, contentPadding = PaddingValues(bottom = 88.dp)) {
                item {
                    Text(
                        stringResource(R.string.exercise_steps_help),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp),
                    )
                }
                if (!vm.hasRest) {
                    item {
                        OutlinedButton(onClick = { run { vm.addRest() } }, modifier = Modifier.padding(horizontal = 16.dp)) {
                            Text(stringResource(R.string.exercise_add_rest))
                        }
                    }
                }
                if (vm.exercises.isEmpty()) {
                    item {
                        Text(stringResource(R.string.exercise_none_yet), style = MaterialTheme.typography.bodyLarge, modifier = Modifier.padding(16.dp))
                    }
                }
                items(vm.exercises, key = { it.id }) { exercise ->
                    ExerciseItem(
                        exercise = exercise,
                        onEdit = { edit = ExerciseEdit(exercise, isNew = false) },
                        actions = listOf(
                            MenuAction(stringResource(R.string.common_edit)) { edit = ExerciseEdit(exercise, isNew = false) },
                            MenuAction(stringResource(R.string.exercise_share_as_text)) {
                                shareText(context, exercise.name, exercise.asText(context))
                            },
                            MenuAction(stringResource(R.string.common_delete), destructive = true) { deleting = exercise },
                        ),
                    )
                }
            }
        }
    }

    edit?.let { current ->
        ExerciseEditorDialog(
            title = if (current.isNew) newExercise else stringResource(R.string.exercise_edit_title),
            actionLabel = stringResource(if (current.isNew) R.string.food_create else R.string.common_save),
            initial = current.exercise,
            onSave = { if (current.isNew) vm.createExercise(it) else vm.updateExercise(it) },
            onDismiss = { edit = null },
        )
    }
    deleting?.let { exercise ->
        val used = vm.workoutsUsing(exercise)
        val message = if (used == 0) {
            context.getString(R.string.exercise_delete_unused, exercise.name)
        } else {
            context.resources.getQuantityString(R.plurals.exercise_delete_used, used, exercise.name, used)
        }
        ConfirmDialog(
            message = message,
            confirmLabel = stringResource(R.string.common_delete),
            onConfirm = {
                deleting = null
                run { vm.deleteExercise(exercise) }
            },
            onDismiss = { deleting = null },
        )
    }
}

@Composable
private fun ExerciseItem(exercise: Exercise, onEdit: () -> Unit, actions: List<MenuAction>) {
    ListItem(
        headlineContent = { Text(exercise.name) },
        supportingContent = if (exercise.note.isEmpty()) null else ({ Text(exercise.note, maxLines = 2) }),
        trailingContent = { OverflowMenu(stringResource(R.string.exercise_actions_for, exercise.name), actions) },
        modifier = Modifier.clickable(onClickLabel = stringResource(R.string.common_edit), onClick = onEdit),
    )
}

/** Name and note for an exercise (the web's AddExercisePanel). */
@Composable
fun ExerciseEditorDialog(
    title: String,
    actionLabel: String,
    initial: Exercise,
    onSave: suspend (Exercise) -> Unit,
    onDismiss: () -> Unit,
) {
    val context = LocalContext.current
    var name by remember { mutableStateOf(initial.name) }
    var note by remember { mutableStateOf(initial.note) }
    var attempted by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val nameError = attempted && name.isBlank()

    FullScreenDialog(
        title = title,
        actionLabel = actionLabel,
        busy = saving,
        onDismiss = onDismiss,
        onAction = {
            attempted = true
            error = null
            if (name.isBlank()) {
                return@FullScreenDialog
            }
            scope.launch {
                saving = true
                try {
                    onSave(initial.copy(name = name.trim(), note = note.trim()))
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
                placeholder = { Text(stringResource(R.string.exercise_name_placeholder)) },
                isError = nameError,
                supportingText = if (nameError) ({ Text(stringResource(R.string.food_name_error)) }) else null,
                singleLine = true,
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Words, imeAction = ImeAction.Next),
                modifier = Modifier.fillMaxWidth(),
            )
            OutlinedTextField(
                value = note,
                onValueChange = { note = it },
                label = { Text(stringResource(R.string.workout_note_optional)) },
                minLines = 2,
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
                modifier = Modifier.fillMaxWidth(),
            )
        }
    }
}
