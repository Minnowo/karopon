package cc.headpats.karopon.model

import android.content.Context
import androidx.annotation.StringRes
import cc.headpats.karopon.R
import kotlin.math.roundToLong

// Workouts, ported from the web (src/ui/src/pages/workoutpage/structure.ts).

/** How a step is done and measured. Serialized lowercase, as the server stores it. */
enum class StepKind(val json: String, @StringRes val labelRes: Int) {
    TIMED("timed", R.string.workout_kind_timed),
    REPS("reps", R.string.workout_kind_reps),
    WEIGHTED("weighted", R.string.workout_kind_weighted),
    DISTANCE("distance", R.string.workout_kind_distance),
    ;

    companion object {
        fun from(json: String) = entries.firstOrNull { it.json == json } ?: TIMED
    }
}

/** Server: TblUserExercise. */
data class Exercise(val id: Long, val name: String, val note: String)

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

/** Server: TblUserWorkout, with the structure parsed. */
data class Workout(
    val id: Long,
    val name: String,
    val note: String,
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

/** A step to save with its segments, which set its actual seconds. Server: NewWorkoutLogStep. */
data class NewWorkoutStepLog(val step: WorkoutStepLog, val segments: List<TimeSegment>)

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

/** A number as typed: 60.0 -> "60", 2.5 -> "2.5". */
fun formatNumber(value: Double): String =
    if (value % 1.0 == 0.0) value.roundToLong().toString() else value.toString()

/** Short text for a target: "20s", "10 reps", "8 x 60 kg", "5 km". */
fun targetText(
    context: Context,
    kind: StepKind,
    seconds: Int,
    reps: Int,
    weight: Double,
    distance: Double,
    unit: String,
): String = when (kind) {
    StepKind.TIMED -> "${seconds}s"
    StepKind.REPS -> context.resources.getQuantityString(R.plurals.workout_target_reps, reps, reps)
    StepKind.WEIGHTED -> context.getString(R.string.workout_target_weighted, reps, formatNumber(weight), unit).trim()
    StepKind.DISTANCE -> "${formatNumber(distance)} $unit".trim()
}

fun WorkoutStep.targetText(context: Context) = targetText(context, kind, seconds, reps, weight, distance, unit)

fun WorkoutStepLog.targetText(context: Context) = targetText(context, kind, targetSeconds, targetReps, targetWeight, targetDistance, unit)

/** What was done, for steps that aren't timed: "12 reps". Empty for timed steps. */
fun WorkoutStepLog.actualText(context: Context) =
    if (kind == StepKind.TIMED) "" else targetText(context, kind, 0, actualReps, actualWeight, actualDistance, unit)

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

/** For sharing, like the web's "Copy as Text". */
fun Exercise.asText(context: Context): String =
    listOfNotNull(name, note.ifEmpty { null }?.let { context.getString(R.string.workout_share_note, it) }).joinToString("\n")

/** For sharing, like the web's "Copy as Text". */
fun Workout.asText(context: Context, exercises: List<Exercise>): String {
    val byId = exercises.associateBy { it.id }
    val lines = listOfNotNull(name, note.ifEmpty { null }?.let { context.getString(R.string.workout_share_note, it) }).toMutableList()
    structure.sets.forEachIndexed { i, set ->
        lines += ""
        val setName = set.name.ifEmpty { context.getString(R.string.workout_set_number, i + 1) }
        lines += setName + if (set.rounds > 1) " " + context.getString(R.string.workout_share_rounds, set.rounds) else ""
        for (step in set.steps) {
            val exerciseName = byId[step.exerciseId]?.name ?: context.getString(R.string.workout_deleted_exercise)
            lines += "  " + context.getString(R.string.workout_step_title, exerciseName, step.targetText(context))
        }
    }
    return lines.joinToString("\n")
}
