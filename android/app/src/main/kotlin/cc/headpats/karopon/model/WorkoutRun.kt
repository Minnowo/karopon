package cc.headpats.karopon.model

import kotlin.math.max
import kotlin.math.min
import kotlin.math.roundToInt

// A workout being run, ported from the web (src/ui/src/pages/workoutpage/run_state.ts).
// Every function takes the time as an argument, so the state is a plain value.

private const val LEAD_IN_SECONDS = 10

/** One step of a run, with its set and round. set, round and step count from 0. */
data class RunStep(
    val exerciseId: Long,
    val name: String,
    val kind: StepKind,
    val set: Int,
    val setName: String,
    val round: Int,
    val rounds: Int,
    val step: Int,
    // Tags for the timespan, empty when the step shouldn't make one.
    val tags: List<Tag>,
    val target: WorkoutStep,
    // A wait before a set or round, not part of the workout and not logged. Before a set, round is -1.
    val between: Boolean,
) {
    val title get() = "$name - ${target.targetText()}"
    val setTitle get() = setName.ifEmpty { "Set ${set + 1}" }
}

data class StepProgress(
    val segments: List<TimeSegment> = emptyList(),
    val actualReps: Int = 0,
    val actualWeight: Double = 0.0,
    val actualDistance: Double = 0.0,
) {
    val millis get() = segments.sumOf { it.millis }
    val actuals get() = Actuals(actualReps, actualWeight, actualDistance)

    fun with(a: Actuals) = copy(actualReps = a.reps, actualWeight = a.weight, actualDistance = a.distance)
}

data class RunState(
    val workoutId: Long,
    val name: String,
    val steps: List<RunStep>,
    val index: Int,
    val startedAt: Long,
    val pausedAt: Long?,
    val pausedMs: Long,
    val furthest: Int,
    // Closed segments of the step in progress.
    val current: List<TimeSegment>,
    // Start of the open segment, null while paused.
    val segmentStart: Long?,
    val progress: List<StepProgress>,
    // Set when the run is over and the summary is showing.
    val finishedAt: Long?,
    val completed: Boolean,
    // Opened but not started yet.
    val waiting: Boolean,
    val cues: CueSettings,
) {
    val step get() = steps[index]
    val next get() = steps.getOrNull(index + 1)
    val running get() = finishedAt == null
    val paused get() = pausedAt != null
}

sealed interface CueEvent {
    data class Start(val step: RunStep, val next: RunStep?) : CueEvent
    data class Next(val step: RunStep, val next: RunStep) : CueEvent
    data class Countdown(val step: RunStep, val secondsLeft: Int) : CueEvent
    data class Step(val step: RunStep, val next: RunStep?, val setEnded: RunStep?, val setStarted: Boolean) : CueEvent
    data class Done(val last: RunStep) : CueEvent
}

/** A run of [workout], waiting to start. Null when it has no runnable steps. */
fun startRun(workout: Workout, exercises: List<Exercise>, now: Long): RunState? {
    val byId = exercises.associateBy { it.id }
    val steps = mutableListOf<RunStep>()
    val structure = workout.structure

    fun gap(set: WorkoutSet, setIdx: Int, round: Int, seconds: Int) = RunStep(
        exerciseId = 0,
        name = if (round < 0) set.name.ifEmpty { "Set ${setIdx + 1}" } else "Round ${round + 1} of ${set.rounds}",
        kind = StepKind.TIMED,
        set = setIdx,
        setName = set.name,
        round = round,
        rounds = set.rounds,
        step = -1,
        tags = emptyList(),
        target = WorkoutStep(exerciseId = 0, seconds = seconds),
        between = true,
    )

    structure.sets.forEachIndexed { setIdx, set ->
        val setStart = steps.size
        for (round in 0 until set.rounds) {
            if (round > 0 && set.betweenRoundsSeconds > 0 && steps.size > setStart) {
                steps += gap(set, setIdx, round, set.betweenRoundsSeconds)
            }
            set.steps.forEachIndexed { stepIdx, st ->
                val ex = byId[st.exerciseId] ?: return@forEachIndexed
                val recordTime = st.kind == StepKind.TIMED && ex.tags.isNotEmpty()
                steps += RunStep(
                    exerciseId = ex.id,
                    name = ex.name,
                    kind = st.kind,
                    set = setIdx,
                    setName = set.name,
                    round = round,
                    rounds = set.rounds,
                    step = stepIdx,
                    tags = if (recordTime) stepTags(workout.tags, set.tags, ex.tags) else emptyList(),
                    target = st,
                    between = false,
                )
            }
        }
        if (steps.size == setStart) {
            return@forEachIndexed
        }
        if (setStart == 0) {
            steps.add(0, gap(set, setIdx, -1, LEAD_IN_SECONDS))
        } else if (structure.cues.betweenSetsSeconds > 0) {
            steps.add(setStart, gap(set, setIdx, -1, structure.cues.betweenSetsSeconds))
        }
    }

    if (steps.isEmpty()) {
        return null
    }
    return RunState(
        workoutId = workout.id,
        name = workout.name,
        steps = steps,
        index = 0,
        startedAt = now,
        pausedAt = now,
        pausedMs = 0,
        furthest = 0,
        current = emptyList(),
        segmentStart = null,
        progress = steps.map { StepProgress() },
        finishedAt = null,
        completed = false,
        waiting = true,
        cues = structure.cues,
    )
}

fun RunState.stepElapsed(now: Long): Long = current.sumOf { it.millis } + (segmentStart?.let { now - it } ?: 0)

/** Remaining millis of a timed step, or null for other kinds. */
fun RunState.stepRemaining(now: Long): Long? =
    if (step.kind == StepKind.TIMED) step.target.seconds * 1000L - stepElapsed(now) else null

private fun RunState.closeSegment(at: Long): List<TimeSegment> {
    val start = segmentStart
    return if (start != null && at > start) current + TimeSegment(start, at) else current
}

private fun RunState.enterStep(i: Int, now: Long): RunState =
    if (i >= steps.size) {
        copy(current = emptyList(), segmentStart = null, finishedAt = now, completed = true)
    } else {
        copy(index = i, furthest = max(furthest, i), current = emptyList(), segmentStart = if (pausedAt == null) now else null)
    }

fun RunState.begin(now: Long) = copy(waiting = false, startedAt = now, pausedAt = null, pausedMs = 0, segmentStart = now)

fun RunState.pause(now: Long) = if (pausedAt != null) this else copy(current = closeSegment(now), segmentStart = null, pausedAt = now)

fun RunState.resume(now: Long) =
    if (pausedAt == null) this else copy(pausedMs = pausedMs + (now - pausedAt), pausedAt = null, segmentStart = now)

/** Keeps the step's time and moves on. Replaces any earlier attempt at the step. */
fun RunState.completeStep(now: Long, actuals: Actuals? = null): RunState {
    val p = progress[index]
    val done = (actuals?.let { p.with(it) } ?: p).copy(segments = closeSegment(now))
    return copy(progress = progress.toMutableList().also { it[index] = done }).enterStep(index + 1, now)
}

/** Skip and back throw away the time of the step in progress. */
fun RunState.skip(now: Long) = enterStep(index + 1, now)

fun RunState.back(now: Long) = enterStep(max(0, index - 1), now)

/**
 * Ends the run early, keeping the time done so far on the current step. That replaces an
 * earlier attempt at the step, unless no time was spent on this one.
 */
fun RunState.finish(now: Long): RunState {
    val p = progress[index]
    val cur = closeSegment(now)
    val updated = progress.toMutableList().also { it[index] = p.copy(segments = cur.ifEmpty { p.segments }) }
    return copy(
        progress = updated,
        pausedMs = if (pausedAt != null) pausedMs + (now - pausedAt) else pausedMs,
        pausedAt = null,
        current = emptyList(),
        segmentStart = null,
        finishedAt = now,
        completed = false,
    )
}

/** Completes any timed steps that ran out, at their exact end time. Returns this unchanged if none did. */
fun RunState.tick(now: Long): RunState {
    var cur = this
    while (cur.finishedAt == null && cur.segmentStart != null) {
        val remaining = cur.stepRemaining(now)
        if (remaining == null || remaining > 0) {
            break
        }
        cur = cur.completeStep(now + remaining)
    }
    return cur
}

/** Sound cues for going from [prev] at [prevNow] to [next] at [now]. */
fun cueEvents(prev: RunState, next: RunState, prevNow: Long, now: Long, nextCueMs: Long): List<CueEvent> {
    if (next.finishedAt != null) {
        return if (prev.finishedAt == null && next.completed) listOf(CueEvent.Done(next.steps.last())) else emptyList()
    }
    if (next.index != prev.index) {
        val step = next.step
        val before = if (next.index > prev.index) next.steps[next.index - 1] else null
        fun setGap(x: RunStep) = x.between && x.round < 0
        val crossed = before != null && (before.set != step.set || setGap(before) || setGap(step))
        return listOf(
            CueEvent.Step(
                step = step,
                next = next.next,
                setEnded = if (crossed && !before!!.between) before else null,
                setStarted = crossed && !step.between,
            ),
        )
    }
    val before = prev.stepRemaining(prevNow) ?: return emptyList()
    val after = next.stepRemaining(now) ?: return emptyList()
    val events = mutableListOf<CueEvent>()
    val upcoming = next.next
    val step = next.step
    // Steps shorter than the cue time get it at their midpoint.
    val cueAt = min(nextCueMs, step.target.seconds * 1000L / 2)
    if (upcoming != null && !step.between && before > cueAt && after <= cueAt) {
        events += CueEvent.Next(step, upcoming)
    }
    for (n in 3 downTo 1) {
        if (before > n * 1000L && after <= n * 1000L) {
            events += CueEvent.Countdown(step, n)
            break
        }
    }
    return events
}

/** The log to save for a finished run. */
fun buildWorkoutLog(s: RunState, note: String): Pair<WorkoutLog, List<NewWorkoutStepLog>> {
    val log = WorkoutLog(
        id = 0,
        workoutId = s.workoutId,
        name = s.name,
        startTime = s.startedAt,
        stopTime = s.finishedAt ?: s.startedAt,
        pausedMs = s.pausedMs,
        completed = s.completed,
        note = note,
        steps = emptyList(),
    )
    val steps = s.steps.take(s.furthest + 1).mapIndexedNotNull { i, st ->
        if (st.between) {
            return@mapIndexedNotNull null
        }
        val p = s.progress[i]
        val t = st.target
        NewWorkoutStepLog(
            step = WorkoutStepLog(
                id = 0,
                exerciseId = st.exerciseId,
                name = st.name,
                kind = st.kind,
                set = st.set + 1,
                round = st.round + 1,
                step = st.step + 1,
                targetSeconds = if (st.kind == StepKind.TIMED) t.seconds else 0,
                targetReps = if (st.kind == StepKind.REPS || st.kind == StepKind.WEIGHTED) t.reps else 0,
                targetWeight = if (st.kind == StepKind.WEIGHTED) t.weight else 0.0,
                targetDistance = if (st.kind == StepKind.DISTANCE) t.distance else 0.0,
                actualReps = p.actualReps,
                actualWeight = p.actualWeight,
                actualDistance = p.actualDistance,
                unit = if (st.kind == StepKind.WEIGHTED || st.kind == StepKind.DISTANCE) t.unit else "",
                actualSeconds = (p.millis / 1000.0).roundToInt(),
            ),
            segments = p.segments,
            tags = if (p.segments.isNotEmpty()) st.tags else emptyList(),
        )
    }
    return log to steps
}
