package cc.headpats.karopon.model

import kotlin.math.roundToLong

// Workouts, ported from the web (src/ui/src/pages/workoutpage/structure.ts).

/** How a step is done and measured. Serialized lowercase, as the server stores it. */
enum class StepKind(val json: String, val label: String) {
    TIMED("timed", "Timed"),
    REPS("reps", "Reps"),
    WEIGHTED("weighted", "Weighted reps"),
    DISTANCE("distance", "Distance"),
    ;

    companion object {
        fun from(json: String) = entries.firstOrNull { it.json == json } ?: TIMED
    }
}

/** Server: ExerciseWithTags. */
data class Exercise(val id: Long, val name: String, val note: String, val tags: List<Tag>)

/** One exercise with a target. Only the fields for its kind are used. */
data class WorkoutStep(
    val exerciseId: Long,
    val kind: StepKind = StepKind.TIMED,
    val seconds: Int = 30,
    val reps: Int = 10,
    val weight: Double = 0.0,
    val distance: Double = 0.0,
    val unit: String = "",
)

/** Steps that repeat for [rounds]. */
data class WorkoutSet(
    val name: String = "",
    val tags: List<Tag> = emptyList(),
    val rounds: Int = 1,
    val betweenRoundsSeconds: Int = 0,
    val steps: List<WorkoutStep> = emptyList(),
)

/** What the runner plays for a workout. */
data class CueSettings(
    val beeps: Boolean = true,
    val sayStep: Boolean = true,
    val sayNext: Boolean = true,
    val nextSeconds: Int = 5,
    val sayCountdown: Boolean = true,
    val saySetStart: Boolean = false,
    val saySetEnd: Boolean = false,
    val sayDone: Boolean = false,
    // Wait between sets, 0 for none.
    val betweenSetsSeconds: Int = 0,
)

/** The JSON blob in a workout's structure column (version 1). */
data class WorkoutStructure(val sets: List<WorkoutSet> = emptyList(), val cues: CueSettings = CueSettings())

/** Server: WorkoutWithTags, with the structure parsed. */
data class Workout(
    val id: Long,
    val name: String,
    val note: String,
    val tags: List<Tag>,
    val structure: WorkoutStructure,
)

/** A start and stop in epoch millis. Server: TimeSegment. */
data class TimeSegment(val startTime: Long, val stopTime: Long) {
    val millis get() = stopTime - startTime
}

/** Server: TblUserWorkoutStepLog. set, round and step count from 1. actualSeconds 0 means skipped. */
data class WorkoutStepLog(
    val id: Long,
    val exerciseId: Long?,
    val name: String,
    val kind: StepKind,
    val set: Int,
    val round: Int,
    val step: Int,
    val targetSeconds: Int,
    val targetReps: Int,
    val targetWeight: Double,
    val targetDistance: Double,
    val actualReps: Int,
    val actualWeight: Double,
    val actualDistance: Double,
    val unit: String,
    val actualSeconds: Int,
)

/** A step to save with its segments; the server makes one timespan per segment with [tags]. Server: NewWorkoutLogStep. */
data class NewWorkoutStepLog(val step: WorkoutStepLog, val segments: List<TimeSegment>, val tags: List<Tag>)

/** A finished run. Server: WorkoutLogWithSteps (and NewWorkoutLog, with [newSteps], when creating). */
data class WorkoutLog(
    val id: Long,
    val workoutId: Long?,
    val name: String,
    val startTime: Long,
    val stopTime: Long,
    val pausedMs: Long,
    val completed: Boolean,
    val note: String,
    val steps: List<WorkoutStepLog>,
) {
    /** Time spent, not counting pauses. */
    val activeMs get() = stopTime - startTime - pausedMs
}

/** Reps, weight and distance actually done, for steps that aren't timed. */
data class Actuals(val reps: Int, val weight: Double, val distance: Double)

/** Workout, set, then exercise tags, without duplicates. */
fun stepTags(workoutTags: List<Tag>, setTags: List<Tag>, exerciseTags: List<Tag>): List<Tag> =
    (workoutTags + setTags + exerciseTags).distinct()

/** A number as typed: 60.0 -> "60", 2.5 -> "2.5". */
fun formatNumber(value: Double): String =
    if (value % 1.0 == 0.0) value.roundToLong().toString() else value.toString()

/** Short text for a target: "20s", "10 reps", "8 x 60 kg", "5 km". */
fun targetText(kind: StepKind, seconds: Int, reps: Int, weight: Double, distance: Double, unit: String): String = when (kind) {
    StepKind.TIMED -> "${seconds}s"
    StepKind.REPS -> "$reps reps"
    StepKind.WEIGHTED -> "$reps x ${formatNumber(weight)} $unit".trim()
    StepKind.DISTANCE -> "${formatNumber(distance)} $unit".trim()
}

fun WorkoutStep.targetText() = targetText(kind, seconds, reps, weight, distance, unit)

fun WorkoutStepLog.targetText() = targetText(kind, targetSeconds, targetReps, targetWeight, targetDistance, unit)

/** What was done, for steps that aren't timed: "12 reps". Empty for timed steps. */
fun WorkoutStepLog.actualText() =
    if (kind == StepKind.TIMED) "" else targetText(kind, 0, actualReps, actualWeight, actualDistance, unit)

/** Step count with rounds, and the time of the timed steps and waits, in millis. */
fun WorkoutStructure.totals(): Pair<Int, Long> {
    var ms = 0L
    var steps = 0
    for (set in sets) {
        if (steps > 0 && set.steps.isNotEmpty()) {
            ms += cues.betweenSetsSeconds * 1000L
        }
        steps += set.rounds * set.steps.size
        if (set.steps.isNotEmpty()) {
            ms += (set.rounds - 1) * set.betweenRoundsSeconds * 1000L
        }
        for (step in set.steps) {
            if (step.kind == StepKind.TIMED) {
                ms += set.rounds * step.seconds * 1000L
            }
        }
    }
    return steps to ms
}

private fun tagsLine(tags: List<Tag>) = if (tags.isEmpty()) null else "Tags: ${tags.joinToString(", ")}"

/** For sharing, like the web's "Copy as Text". */
fun Exercise.asText(): String =
    listOfNotNull(name, tagsLine(tags), note.ifEmpty { null }?.let { "Note: $it" }).joinToString("\n")

/** For sharing, like the web's "Copy as Text". */
fun Workout.asText(exercises: List<Exercise>): String {
    val byId = exercises.associateBy { it.id }
    val lines = listOfNotNull(name, tagsLine(tags), note.ifEmpty { null }?.let { "Note: $it" }).toMutableList()
    structure.sets.forEachIndexed { i, set ->
        lines += ""
        lines += set.name.ifEmpty { "Set ${i + 1}" } + if (set.rounds > 1) " (x${set.rounds})" else ""
        tagsLine(set.tags)?.let { lines += it }
        for (step in set.steps) {
            lines += "  ${byId[step.exerciseId]?.name ?: "(deleted exercise)"} - ${step.targetText()}"
        }
    }
    return lines.joinToString("\n")
}
