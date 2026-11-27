package cc.headpats.karopon.ui.workout

import android.content.Context
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.Actuals
import cc.headpats.karopon.model.CueEvent
import cc.headpats.karopon.model.Exercise
import cc.headpats.karopon.model.RunState
import cc.headpats.karopon.model.StepKind
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.TagColor
import cc.headpats.karopon.model.Workout
import cc.headpats.karopon.model.WorkoutLog
import cc.headpats.karopon.model.WorkoutSet
import cc.headpats.karopon.model.WorkoutStep
import cc.headpats.karopon.model.WorkoutStructure
import cc.headpats.karopon.model.begin
import cc.headpats.karopon.model.buildWorkoutLog
import cc.headpats.karopon.model.cueEvents
import cc.headpats.karopon.model.startRun
import cc.headpats.karopon.model.tick
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

private const val STALE_AFTER_MS = 30_000L

// Often enough that countdowns and beeps land close to the second, like the web's runner.
private const val TICK_MS = 200L

private const val REST_NAME = "Rest"

/**
 * Exercises, workouts and their logs, and the workout being run. The run ticks here rather than
 * in the runner screen, so its timing and cues carry on while the screen is closed.
 */
class WorkoutViewModel(private val api: ApiClient, context: Context, baseUrl: String) : ViewModel() {

    /** Sorted by name. */
    var exercises by mutableStateOf<List<Exercise>>(emptyList())
        private set

    /** Sorted by name. */
    var workouts by mutableStateOf<List<Workout>>(emptyList())
        private set

    /** Newest first. */
    var logs by mutableStateOf<List<WorkoutLog>>(emptyList())
        private set

    var namespaces by mutableStateOf<List<String>>(emptyList())
        private set
    private var tagColors by mutableStateOf<List<TagColor>>(emptyList())
    val colorMap: Map<String, String> get() = tagColors.associate { it.namespace to it.color }

    var loaded by mutableStateOf(false)
        private set
    var loadError by mutableStateOf<Throwable?>(null)
        private set
    var refreshing by mutableStateOf(false)
        private set

    private var lastLoaded = 0L
    private var loadJob: Job? = null

    // The run

    private val store = RunStore(context, baseUrl)
    private val cues = WorkoutCues(context)

    /** The workout in progress, or its summary once finished; null when there's none. */
    var run by mutableStateOf<RunState?>(store.load())
        private set

    /** The time the run was last ticked at, for its clocks. */
    var now by mutableLongStateOf(System.currentTimeMillis())
        private set

    // What cues are worked out from: the run and time at the last change.
    private var lastRun: RunState? = run
    private var lastAt = now
    private var tickJob: Job? = null

    init {
        refresh()
        ensureTicking()
    }

    fun refresh() {
        if (loadJob?.isActive == true) {
            return
        }
        loadJob = viewModelScope.launch {
            refreshing = true
            try {
                coroutineScope {
                    val e = async { api.getExercises() }
                    val w = async { api.getWorkouts() }
                    val l = async { api.getWorkoutLogs() }
                    val ns = async { api.getNamespaces() }
                    val colors = async { api.getTagColors() }
                    exercises = sortExercises(e.await())
                    workouts = sortWorkouts(w.await())
                    logs = sortLogs(l.await())
                    namespaces = ns.await().sorted()
                    tagColors = colors.await()
                }
                loaded = true
                loadError = null
                lastLoaded = System.currentTimeMillis()
            } catch (e: Exception) {
                loadError = e
            } finally {
                refreshing = false
            }
        }
    }

    fun refreshIfStale() {
        if (System.currentTimeMillis() - lastLoaded > STALE_AFTER_MS) {
            refresh()
        }
    }

    // Exercises

    val hasRest get() = exercises.any { it.name.equals(REST_NAME, ignoreCase = true) }

    suspend fun createExercise(e: Exercise): Exercise {
        val created = api.newExercise(e.copy(id = 0))
        exercises = sortExercises(exercises + created)
        return created
    }

    suspend fun updateExercise(e: Exercise) {
        api.updateExercise(e)
        exercises = sortExercises(exercises.map { if (it.id == e.id) e else it })
    }

    suspend fun deleteExercise(e: Exercise) {
        api.deleteExercise(e.id)
        exercises = exercises.filter { it.id != e.id }
    }

    /** How many workouts use [e]. */
    fun workoutsUsing(e: Exercise) = workouts.count { w -> w.structure.sets.any { s -> s.steps.any { it.exerciseId == e.id } } }

    /** The existing exercise with the same name, or a new one. */
    private suspend fun ensureExercise(preset: Exercise): Exercise =
        exercises.firstOrNull { it.name.equals(preset.name, ignoreCase = true) } ?: createExercise(preset)

    /** The web's built-in Rest: no tags, so rest isn't recorded as time. */
    suspend fun addRest() {
        ensureExercise(Exercise(0, REST_NAME, "Has no tags, so rest is not recorded as time.", emptyList()))
    }

    /** The web's Sample Tabata: 8 rounds of 20s jumping jacks and 10s rest. */
    suspend fun addSample() {
        val rest = ensureExercise(Exercise(0, REST_NAME, "Has no tags, so rest is not recorded as time.", emptyList()))
        val jacks = ensureExercise(Exercise(0, "Jumping Jacks", "", listOf(Tag("cardio", "jumping_jack"))))
        createWorkout(
            Workout(
                id = 0,
                name = "Sample Tabata",
                note = "8 rounds of 20s work and 10s rest.",
                tags = listOf(Tag("workout", "sample_tabata")),
                structure = WorkoutStructure(
                    sets = listOf(
                        WorkoutSet(
                            name = "Tabata",
                            tags = listOf(Tag("sample_tabata", "cardio")),
                            rounds = 8,
                            steps = listOf(
                                WorkoutStep(jacks.id, StepKind.TIMED, seconds = 20, reps = 0),
                                WorkoutStep(rest.id, StepKind.TIMED, seconds = 10, reps = 0),
                            ),
                        ),
                    ),
                ),
            ),
        )
    }

    // Workouts

    suspend fun createWorkout(w: Workout) {
        val created = api.newWorkout(w.copy(id = 0))
        workouts = sortWorkouts(workouts + created)
    }

    suspend fun updateWorkout(w: Workout) {
        api.updateWorkout(w)
        workouts = sortWorkouts(workouts.map { if (it.id == w.id) w else it })
    }

    suspend fun deleteWorkout(w: Workout) {
        api.deleteWorkout(w.id)
        workouts = workouts.filter { it.id != w.id }
    }

    // Logs

    suspend fun updateLog(log: WorkoutLog) {
        val saved = api.updateWorkoutLog(log)
        logs = logs.map { if (it.id == saved.id) saved else it }
    }

    suspend fun deleteLog(log: WorkoutLog) {
        api.deleteWorkoutLog(log.id)
        logs = logs.filter { it.id != log.id }
    }

    // Tags

    fun addNamespace(namespace: String) {
        if (namespace !in namespaces) {
            namespaces = (namespaces + namespace).sorted()
        }
    }

    suspend fun searchTags(namespace: String, query: String): List<Tag> = api.searchTags(namespace, query)

    // Running

    /** Opens a run of [w], waiting for Start. False when it has no steps to run. */
    fun start(w: Workout): Boolean {
        val s = startRun(w, exercises, System.currentTimeMillis()) ?: return false
        lastRun = s
        lastAt = System.currentTimeMillis()
        storeRun(s)
        ensureTicking()
        return true
    }

    /** Applies a runner action (begin, pause, skip, ...) to the run as of now. */
    fun act(action: RunState.(Long) -> RunState) {
        val s = run ?: return
        val at = System.currentTimeMillis()
        apply(s.tick(at).action(at), at)
        ensureTicking()
    }

    /** Starts the run, with the first step's cue. */
    fun begin() {
        val s = run ?: return
        act { this.begin(it) }
        cues.play(CueEvent.Start(s.steps[0], s.steps.getOrNull(1)), s.cues)
    }

    /** Edits what was done on a step, in the summary. */
    fun setActuals(index: Int, a: Actuals) {
        val s = run ?: return
        storeRun(s.copy(progress = s.progress.toMutableList().also { it[index] = it[index].with(a) }))
    }

    fun discard() {
        cues.stop()
        storeRun(null)
    }

    suspend fun saveRun(note: String) {
        val s = run ?: return
        val (log, steps) = buildWorkoutLog(s, note)
        val created = api.newWorkoutLog(log, steps)
        logs = sortLogs(logs + created)
        storeRun(null)
    }

    private fun storeRun(s: RunState?) {
        run = s
        store.save(s)
    }

    private fun apply(next: RunState, at: Long) {
        val prev = lastRun
        if (prev != null) {
            cueEvents(prev, next, lastAt, at, next.cues.nextSeconds * 1000L).forEach { cues.play(it, next.cues) }
        }
        lastRun = next
        lastAt = at
        now = at
        if (next != run) {
            storeRun(next)
        }
    }

    private fun ensureTicking() {
        if (tickJob?.isActive == true || run?.running != true) {
            return
        }
        tickJob = viewModelScope.launch {
            while (isActive) {
                val s = run ?: break
                if (!s.running) {
                    break
                }
                val at = System.currentTimeMillis()
                apply(s.tick(at), at)
                delay(TICK_MS)
            }
        }
    }

    override fun onCleared() {
        cues.release()
    }
}

private fun sortExercises(e: List<Exercise>) = e.sortedWith(compareBy(String.CASE_INSENSITIVE_ORDER) { it.name })

private fun sortWorkouts(w: List<Workout>) = w.sortedWith(compareBy(String.CASE_INSENSITIVE_ORDER) { it.name })

private fun sortLogs(l: List<WorkoutLog>) = l.sortedByDescending { it.startTime }
