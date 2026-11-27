package cc.headpats.karopon.ui.workout

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.ListItem
import androidx.compose.material3.ListItemDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedCard
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.model.CueSettings
import cc.headpats.karopon.model.Exercise
import cc.headpats.karopon.model.StepKind
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.Workout
import cc.headpats.karopon.model.WorkoutSet
import cc.headpats.karopon.model.WorkoutStep
import cc.headpats.karopon.model.WorkoutStructure
import cc.headpats.karopon.model.totals
import cc.headpats.karopon.ui.components.AutocompleteField
import cc.headpats.karopon.ui.components.DecimalField
import cc.headpats.karopon.ui.components.DropdownField
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.IntField
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.components.TagChip
import cc.headpats.karopon.ui.components.TagField
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatDuration
import kotlinx.coroutines.launch

/** A new workout starts with one empty set, like the web's builder. */
val NewWorkout = Workout(0, "", "", emptyList(), WorkoutStructure(sets = listOf(WorkoutSet())))

/** "16 steps, 4m 00s timed". */
fun summaryText(s: WorkoutStructure): String {
    val (steps, ms) = s.totals()
    return "${if (steps == 1) "1 step" else "$steps steps"}, ${formatDuration(ms)} timed"
}

/** Fields left empty while typing read as 0; the web's inputs don't go below these. */
private fun WorkoutStructure.clamped() = copy(
    sets = sets.map { set ->
        set.copy(
            rounds = set.rounds.coerceAtLeast(1),
            steps = set.steps.map {
                when (it.kind) {
                    StepKind.TIMED -> it.copy(seconds = it.seconds.coerceAtLeast(1))
                    StepKind.REPS, StepKind.WEIGHTED -> it.copy(reps = it.reps.coerceAtLeast(1))
                    StepKind.DISTANCE -> it
                }
            },
        )
    },
    cues = cues.copy(nextSeconds = cues.nextSeconds.coerceAtLeast(1)),
)

private fun <T> List<T>.moved(i: Int, by: Int): List<T> {
    val j = i + by
    if (j !in indices) {
        return this
    }
    return toMutableList().also { it[i] = this[j]; it[j] = this[i] }
}

private fun <T> List<T>.replaced(i: Int, value: T) = toMutableList().also { it[i] = value }

private fun <T> List<T>.removed(i: Int) = filterIndexed { j, _ -> j != i }

private fun <T> List<T>.duplicated(i: Int) = toMutableList().also { it.add(i + 1, this[i]) }

// The web's CUE_OPTIONS.
private val CUE_SWITCHES: List<Triple<String, (CueSettings) -> Boolean, (CueSettings, Boolean) -> CueSettings>> = listOf(
    Triple("Beeps", { it.beeps }, { c, v -> c.copy(beeps = v) }),
    Triple("Say each exercise as it starts", { it.sayStep }, { c, v -> c.copy(sayStep = v) }),
    Triple("Say the next exercise before it starts", { it.sayNext }, { c, v -> c.copy(sayNext = v) }),
    Triple("Count down 3, 2, 1", { it.sayCountdown }, { c, v -> c.copy(sayCountdown = v) }),
    Triple("Say when a set starts", { it.saySetStart }, { c, v -> c.copy(saySetStart = v) }),
    Triple("Say when a set completes", { it.saySetEnd }, { c, v -> c.copy(saySetEnd = v) }),
    Triple("Say when the workout is complete", { it.sayDone }, { c, v -> c.copy(sayDone = v) }),
)

/** Tag field plumbing shared by the workout and set tag fields. */
class TagSupport(
    val namespaces: List<String>,
    val onNewNamespace: (String) -> Unit,
    val colors: Map<String, String>,
    val search: suspend (namespace: String, query: String) -> List<Tag>,
)

/**
 * Creates or edits a workout (the web's WorkoutBuilderPanel): name, tags and note, the sets with
 * their steps, and the sounds the runner plays. [onCreateExercise] makes an exercise that doesn't
 * exist yet, from the add-exercise field.
 */
@Composable
fun WorkoutBuilderDialog(
    title: String,
    actionLabel: String,
    initial: Workout,
    exercises: List<Exercise>,
    tagSupport: TagSupport,
    onCreateExercise: suspend (name: String) -> Exercise,
    onSave: suspend (Workout) -> Unit,
    onDismiss: () -> Unit,
) {
    var name by remember { mutableStateOf(initial.name) }
    var note by remember { mutableStateOf(initial.note) }
    var tags by remember { mutableStateOf(initial.tags) }
    var structure by remember { mutableStateOf(initial.structure) }
    var showHelp by remember { mutableStateOf(false) }
    var attempted by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val nameError = attempted && name.isBlank()

    fun updateSets(fn: (List<WorkoutSet>) -> List<WorkoutSet>) {
        structure = structure.copy(sets = fn(structure.sets))
    }

    fun updateSet(i: Int, fn: (WorkoutSet) -> WorkoutSet) = updateSets { it.replaced(i, fn(it[i])) }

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
                    onSave(initial.copy(name = name.trim(), note = note.trim(), tags = tags, structure = structure.clamped()))
                    onDismiss()
                } catch (e: Exception) {
                    error = errorText(e)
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
                label = { Text("Name") },
                placeholder = { Text("Leg day") },
                isError = nameError,
                supportingText = if (nameError) ({ Text("Enter a name") }) else null,
                singleLine = true,
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Next),
                modifier = Modifier.fillMaxWidth(),
            )
            TagField(
                tags = tags,
                onChange = { tags = it },
                namespaces = tagSupport.namespaces,
                onNewNamespace = tagSupport.onNewNamespace,
                colors = tagSupport.colors,
                search = tagSupport.search,
                label = "Add workout tag",
                modifier = Modifier.fillMaxWidth(),
            )
            OutlinedTextField(
                value = note,
                onValueChange = { note = it },
                label = { Text("Note (optional)") },
                minLines = 2,
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
                modifier = Modifier.fillMaxWidth(),
            )
            TextButton(onClick = { showHelp = !showHelp }) {
                Text(if (showHelp) "Hide how workouts work" else "How workouts work")
            }
            if (showHelp) {
                Help()
            }

            structure.sets.forEachIndexed { setIdx, set ->
                SetCard(
                    index = setIdx,
                    set = set,
                    exercises = exercises,
                    tagSupport = tagSupport,
                    onChange = { fn -> updateSet(setIdx, fn) },
                    onCreateExercise = onCreateExercise,
                    actions = listOfNotNull(
                        MenuAction("Duplicate set") { updateSets { it.duplicated(setIdx) } },
                        if (setIdx > 0) MenuAction("Move up") { updateSets { it.moved(setIdx, -1) } } else null,
                        if (setIdx < structure.sets.lastIndex) MenuAction("Move down") { updateSets { it.moved(setIdx, 1) } } else null,
                        MenuAction("Delete set", destructive = true) { updateSets { it.removed(setIdx) } },
                    ),
                )
            }
            OutlinedButton(onClick = { updateSets { it + WorkoutSet() } }) {
                Icon(Icons.Filled.Add, contentDescription = null, modifier = Modifier.padding(end = 8.dp))
                Text("Add set")
            }

            Sounds(structure.cues, onChange = { structure = structure.copy(cues = it) })

            Text(summaryText(structure), style = MaterialTheme.typography.bodyLarge, modifier = Modifier.padding(top = 8.dp))
        }
    }
}

@Composable
private fun Help() {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.padding(horizontal = 4.dp)) {
        val body = MaterialTheme.typography.bodyMedium
        Text(
            "A workout is a list of sets. A set is a list of steps that repeats for its number of rounds. Each step is one " +
                "exercise with a kind and a target, like 20 seconds or 10 reps.",
            style = body,
        )
        Text("Rest is just an exercise: add the Rest exercise as a timed step wherever you want a break.", style = body)
        Text(
            "The workout, each set and each exercise can have tags. A finished timed step is recorded as time with all " +
                "three levels of tags, but only if the exercise itself has a tag. Other kinds of steps are never recorded as time.",
            style = body,
        )
        Text(
            "For example, a workout tagged workout:legs, a set tagged legs:cardio and an exercise tagged " +
                "cardio:jumping_jack record each jumping jack step as all three.",
            style = body,
        )
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun SetCard(
    index: Int,
    set: WorkoutSet,
    exercises: List<Exercise>,
    tagSupport: TagSupport,
    onChange: ((WorkoutSet) -> WorkoutSet) -> Unit,
    onCreateExercise: suspend (name: String) -> Exercise,
    actions: List<MenuAction>,
) {
    val label = set.name.ifEmpty { "Set ${index + 1}" }
    val byId = remember(exercises) { exercises.associateBy { it.id } }
    var query by remember { mutableStateOf("") }
    var creating by remember { mutableStateOf(false) }
    var createError by remember { mutableStateOf<String?>(null) }
    val scope = rememberCoroutineScope()

    fun addStep(exerciseId: Long) = onChange { it.copy(steps = it.steps + WorkoutStep(exerciseId)) }

    OutlinedCard(modifier = Modifier.fillMaxWidth().padding(top = 8.dp)) {
        Column(modifier = Modifier.padding(start = 16.dp, bottom = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    "Set ${index + 1}",
                    style = MaterialTheme.typography.titleMedium,
                    modifier = Modifier.weight(1f).semantics { heading() },
                )
                OverflowMenu("Actions for $label", actions)
            }
            Column(modifier = Modifier.padding(end = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(
                    value = set.name,
                    onValueChange = { v -> onChange { it.copy(name = v) } },
                    label = { Text("Set name (optional)") },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Next),
                    modifier = Modifier.fillMaxWidth(),
                )
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    IntField(
                        value = set.rounds,
                        onValueChange = { v -> onChange { it.copy(rounds = v) } },
                        label = "Rounds",
                        modifier = Modifier.weight(1f),
                    )
                    IntField(
                        value = set.betweenRoundsSeconds,
                        onValueChange = { v -> onChange { it.copy(betweenRoundsSeconds = v) } },
                        label = "Between rounds",
                        suffix = "s",
                        enabled = set.rounds > 1,
                        modifier = Modifier.weight(1f),
                    )
                }
                TagField(
                    tags = set.tags,
                    onChange = { v -> onChange { it.copy(tags = v) } },
                    namespaces = tagSupport.namespaces,
                    onNewNamespace = tagSupport.onNewNamespace,
                    colors = tagSupport.colors,
                    search = tagSupport.search,
                    label = "Add set tag",
                    modifier = Modifier.fillMaxWidth(),
                )

                set.steps.forEachIndexed { stepIdx, step ->
                    val exercise = byId[step.exerciseId]
                    val stepName = exercise?.name ?: "(deleted exercise)"
                    StepCard(
                        step = step,
                        exercise = exercise,
                        colors = tagSupport.colors,
                        onChange = { v -> onChange { it.copy(steps = it.steps.replaced(stepIdx, v)) } },
                        actions = listOfNotNull(
                            MenuAction("Duplicate") { onChange { it.copy(steps = it.steps.duplicated(stepIdx)) } },
                            if (stepIdx > 0) MenuAction("Move up") { onChange { it.copy(steps = it.steps.moved(stepIdx, -1)) } } else null,
                            if (stepIdx < set.steps.lastIndex) {
                                MenuAction("Move down") { onChange { it.copy(steps = it.steps.moved(stepIdx, 1)) } }
                            } else {
                                null
                            },
                            MenuAction("Remove", destructive = true) { onChange { it.copy(steps = it.steps.removed(stepIdx)) } },
                        ),
                        menuDescription = "Actions for $stepName, step ${stepIdx + 1} of $label",
                    )
                }

                AutocompleteField(
                    query = query,
                    onQueryChange = {
                        query = it
                        createError = null
                    },
                    options = exercises,
                    searchText = { it.name },
                    onSelect = {
                        addStep(it.id)
                        query = ""
                    },
                    label = "Add exercise",
                    isError = createError != null,
                    supportingText = createError,
                    modifier = Modifier.fillMaxWidth(),
                )
                // A name that isn't an exercise yet can be made one on the spot.
                val typed = query.trim()
                if (typed.isNotEmpty() && exercises.none { it.name.equals(typed, ignoreCase = true) }) {
                    TextButton(
                        enabled = !creating,
                        onClick = {
                            scope.launch {
                                creating = true
                                try {
                                    addStep(onCreateExercise(typed).id)
                                    query = ""
                                } catch (e: Exception) {
                                    createError = errorText(e)
                                } finally {
                                    creating = false
                                }
                            }
                        },
                    ) {
                        Icon(Icons.Filled.Add, contentDescription = null, modifier = Modifier.padding(end = 8.dp))
                        Text("Create exercise \"$typed\"")
                    }
                }
            }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun StepCard(
    step: WorkoutStep,
    exercise: Exercise?,
    colors: Map<String, String>,
    onChange: (WorkoutStep) -> Unit,
    actions: List<MenuAction>,
    menuDescription: String,
) {
    Card(
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerHigh),
        modifier = Modifier.fillMaxWidth(),
    ) {
        Column(modifier = Modifier.padding(start = 12.dp, bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(modifier = Modifier.weight(1f).padding(top = 8.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text(exercise?.name ?: "(deleted exercise)", style = MaterialTheme.typography.titleSmall)
                    if (exercise != null && exercise.tags.isNotEmpty()) {
                        FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                            exercise.tags.forEach { TagChip(it, colors) }
                        }
                    }
                }
                OverflowMenu(menuDescription, actions)
            }
            Column(modifier = Modifier.padding(end = 12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                DropdownField(
                    label = "Kind",
                    options = StepKind.entries,
                    selected = step.kind,
                    optionLabel = { it.label },
                    onSelect = { onChange(step.copy(kind = it)) },
                    modifier = Modifier.fillMaxWidth(),
                )
                when (step.kind) {
                    StepKind.TIMED -> IntField(
                        value = step.seconds,
                        onValueChange = { onChange(step.copy(seconds = it)) },
                        label = "Time",
                        suffix = "s",
                        modifier = Modifier.fillMaxWidth(),
                    )
                    StepKind.REPS -> IntField(
                        value = step.reps,
                        onValueChange = { onChange(step.copy(reps = it)) },
                        label = "Reps",
                        modifier = Modifier.fillMaxWidth(),
                    )
                    StepKind.WEIGHTED -> Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        IntField(
                            value = step.reps,
                            onValueChange = { onChange(step.copy(reps = it)) },
                            label = "Reps",
                            modifier = Modifier.weight(1f),
                        )
                        DecimalField(
                            value = step.weight,
                            onValueChange = { onChange(step.copy(weight = it)) },
                            label = "Weight",
                            modifier = Modifier.weight(1f),
                        )
                        UnitField(step.unit, "kg", onChange = { onChange(step.copy(unit = it)) }, Modifier.weight(0.8f))
                    }
                    StepKind.DISTANCE -> Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        DecimalField(
                            value = step.distance,
                            onValueChange = { onChange(step.copy(distance = it)) },
                            label = "Distance",
                            modifier = Modifier.weight(1f),
                        )
                        UnitField(step.unit, "km", onChange = { onChange(step.copy(unit = it)) }, Modifier.weight(0.8f))
                    }
                }
            }
        }
    }
}

@Composable
private fun UnitField(value: String, placeholder: String, onChange: (String) -> Unit, modifier: Modifier) {
    OutlinedTextField(
        value = value,
        onValueChange = onChange,
        label = { Text("Unit") },
        placeholder = { Text(placeholder) },
        singleLine = true,
        keyboardOptions = KeyboardOptions(autoCorrectEnabled = false, imeAction = ImeAction.Next),
        modifier = modifier,
    )
}

@Composable
private fun Sounds(cues: CueSettings, onChange: (CueSettings) -> Unit) {
    Column(modifier = Modifier.padding(top = 16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text("Sounds", style = MaterialTheme.typography.titleMedium, modifier = Modifier.semantics { heading() })
        CUE_SWITCHES.forEach { (label, get, set) ->
            val checked = get(cues)
            // The whole row toggles; the Switch is just the indicator.
            ListItem(
                headlineContent = { Text(label) },
                trailingContent = { Switch(checked = checked, onCheckedChange = null) },
                colors = ListItemDefaults.colors(containerColor = MaterialTheme.colorScheme.surface),
                modifier = Modifier.toggleable(value = checked, role = Role.Switch, onValueChange = { onChange(set(cues, it)) }),
            )
        }
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.padding(top = 8.dp)) {
            IntField(
                value = cues.nextSeconds,
                onValueChange = { onChange(cues.copy(nextSeconds = it)) },
                label = "Say next",
                suffix = "s before",
                enabled = cues.sayNext,
                modifier = Modifier.weight(1f),
            )
            IntField(
                value = cues.betweenSetsSeconds,
                onValueChange = { onChange(cues.copy(betweenSetsSeconds = it)) },
                label = "Between sets",
                suffix = "s",
                modifier = Modifier.weight(1f),
            )
        }
    }
}
