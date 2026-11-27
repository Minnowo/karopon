package cc.headpats.karopon.api

import cc.headpats.karopon.model.CueSettings
import cc.headpats.karopon.model.Exercise
import cc.headpats.karopon.model.NewWorkoutStepLog
import cc.headpats.karopon.model.StepKind
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.TimeSegment
import cc.headpats.karopon.model.Workout
import cc.headpats.karopon.model.WorkoutLog
import cc.headpats.karopon.model.WorkoutSet
import cc.headpats.karopon.model.WorkoutStep
import cc.headpats.karopon.model.WorkoutStepLog
import cc.headpats.karopon.model.WorkoutStructure
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

// Exercises, workouts and workout logs. Field names follow the Go structs' json tags; the
// structure blob follows the web's WorkoutStructure (src/ui/src/pages/workoutpage/structure.ts).

internal fun parseTags(a: JSONArray?): List<Tag> = a.objects().map(::parseTag)

internal fun tagsJson(tags: List<Tag>) = JSONArray(tags.map(::tagJson))

/** A nullable id: Go encodes a nil *int as null. */
private fun JSONObject.optId(key: String): Long? = if (isNull(key)) null else optLong(key)

internal fun parseExercise(o: JSONObject): Exercise {
    val e = o.getJSONObject("exercise")
    return Exercise(e.getLong("id"), e.optString("name"), e.optString("note"), parseTags(o.optJSONArray("tags")))
}

internal fun exerciseJson(e: Exercise): JSONObject = JSONObject()
    .put("exercise", JSONObject().put("id", e.id).put("name", e.name).put("note", e.note))
    .put("tags", tagsJson(e.tags))

internal fun parseWorkout(o: JSONObject): Workout {
    val w = o.getJSONObject("workout")
    return Workout(
        id = w.getLong("id"),
        name = w.optString("name"),
        note = w.optString("note"),
        tags = parseTags(o.optJSONArray("tags")),
        structure = parseStructure(w.optString("structure")),
    )
}

internal fun workoutJson(w: Workout): JSONObject = JSONObject()
    .put(
        "workout",
        JSONObject().put("id", w.id).put("name", w.name).put("note", w.note).put("structure", structureJson(w.structure).toString()),
    )
    .put("tags", tagsJson(w.tags))

/** Like the web's ParseStructure: anything unreadable is an empty workout, and missing fields get defaults. */
internal fun parseStructure(s: String): WorkoutStructure {
    val o = try {
        JSONObject(s)
    } catch (_: JSONException) {
        return WorkoutStructure()
    }
    val sets = o.optJSONArray("sets") ?: return WorkoutStructure()
    return WorkoutStructure(
        sets = sets.objects().map { set ->
            WorkoutSet(
                name = set.optString("name"),
                tags = parseTags(set.optJSONArray("tags")),
                rounds = set.optInt("rounds", 1),
                betweenRoundsSeconds = set.optInt("betweenRoundsSeconds", 0),
                steps = set.optJSONArray("steps").objects().map(::parseStep),
            )
        },
        cues = parseCues(o.optJSONObject("cues") ?: JSONObject()),
    )
}

internal fun stepJson(st: WorkoutStep): JSONObject = JSONObject()
    .put("exercise_id", st.exerciseId)
    .put("kind", st.kind.json)
    .put("seconds", st.seconds)
    .put("reps", st.reps)
    .put("weight", st.weight)
    .put("distance", st.distance)
    .put("unit", st.unit)

/** Missing settings get the web's defaults. */
internal fun parseCues(c: JSONObject): CueSettings {
    val d = CueSettings()
    return CueSettings(
        beeps = c.optBoolean("beeps", d.beeps),
        sayStep = c.optBoolean("sayStep", d.sayStep),
        sayNext = c.optBoolean("sayNext", d.sayNext),
        nextSeconds = c.optInt("nextSeconds", d.nextSeconds),
        sayCountdown = c.optBoolean("sayCountdown", d.sayCountdown),
        saySetStart = c.optBoolean("saySetStart", d.saySetStart),
        saySetEnd = c.optBoolean("saySetEnd", d.saySetEnd),
        sayDone = c.optBoolean("sayDone", d.sayDone),
        betweenSetsSeconds = c.optInt("betweenSetsSeconds", d.betweenSetsSeconds),
    )
}

internal fun parseStep(st: JSONObject) = WorkoutStep(
    exerciseId = st.optLong("exercise_id"),
    kind = StepKind.from(st.optString("kind")),
    seconds = st.optInt("seconds", 0),
    reps = st.optInt("reps", 0),
    weight = st.optDouble("weight", 0.0),
    distance = st.optDouble("distance", 0.0),
    unit = st.optString("unit"),
)

internal fun cuesJson(c: CueSettings): JSONObject = JSONObject()
    .put("beeps", c.beeps)
    .put("sayStep", c.sayStep)
    .put("sayNext", c.sayNext)
    .put("nextSeconds", c.nextSeconds)
    .put("sayCountdown", c.sayCountdown)
    .put("saySetStart", c.saySetStart)
    .put("saySetEnd", c.saySetEnd)
    .put("sayDone", c.sayDone)
    .put("betweenSetsSeconds", c.betweenSetsSeconds)

internal fun structureJson(s: WorkoutStructure): JSONObject = JSONObject()
    .put("v", 1)
    .put(
        "sets",
        JSONArray(
            s.sets.map { set ->
                JSONObject()
                    .put("name", set.name)
                    .put("tags", tagsJson(set.tags))
                    .put("rounds", set.rounds)
                    .put("betweenRoundsSeconds", set.betweenRoundsSeconds)
                    .put("steps", JSONArray(set.steps.map(::stepJson)))
            },
        ),
    )
    .put("cues", cuesJson(s.cues))

internal fun parseSegment(o: JSONObject) = TimeSegment(o.optLong("start_time"), o.optLong("stop_time"))

internal fun segmentJson(s: TimeSegment): JSONObject = JSONObject().put("start_time", s.startTime).put("stop_time", s.stopTime)

private fun parseStepLog(o: JSONObject) = WorkoutStepLog(
    id = o.optLong("id"),
    exerciseId = o.optId("exercise_id"),
    name = o.optString("name"),
    kind = StepKind.from(o.optString("kind")),
    set = o.optInt("set", 1),
    round = o.optInt("round", 1),
    step = o.optInt("step", 1),
    targetSeconds = o.optInt("target_seconds"),
    targetReps = o.optInt("target_reps"),
    targetWeight = o.optDouble("target_weight", 0.0),
    targetDistance = o.optDouble("target_distance", 0.0),
    actualReps = o.optInt("actual_reps"),
    actualWeight = o.optDouble("actual_weight", 0.0),
    actualDistance = o.optDouble("actual_distance", 0.0),
    unit = o.optString("unit"),
    actualSeconds = o.optInt("actual_seconds"),
)

private fun stepLogJson(s: WorkoutStepLog, logId: Long): JSONObject = JSONObject()
    .put("id", s.id)
    .put("workoutlog_id", logId)
    .put("exercise_id", s.exerciseId ?: JSONObject.NULL)
    .put("name", s.name)
    .put("kind", s.kind.json)
    .put("set", s.set)
    .put("round", s.round)
    .put("step", s.step)
    .put("target_seconds", s.targetSeconds)
    .put("target_reps", s.targetReps)
    .put("target_weight", s.targetWeight)
    .put("target_distance", s.targetDistance)
    .put("actual_reps", s.actualReps)
    .put("actual_weight", s.actualWeight)
    .put("actual_distance", s.actualDistance)
    .put("unit", s.unit)
    .put("actual_seconds", s.actualSeconds)

/** Parses a WorkoutLogWithSteps. */
internal fun parseWorkoutLog(o: JSONObject): WorkoutLog {
    val l = o.getJSONObject("workoutlog")
    return WorkoutLog(
        id = l.getLong("id"),
        workoutId = l.optId("workout_id"),
        name = l.optString("name"),
        startTime = l.optLong("start_time"),
        stopTime = l.optLong("stop_time"),
        pausedMs = l.optLong("paused_ms"),
        completed = l.optBoolean("completed"),
        note = l.optString("note"),
        steps = o.optJSONArray("steps").objects().map(::parseStepLog),
    )
}

private fun workoutLogRowJson(l: WorkoutLog): JSONObject = JSONObject()
    .put("id", l.id)
    .put("workout_id", l.workoutId ?: JSONObject.NULL)
    .put("name", l.name)
    .put("start_time", l.startTime)
    .put("stop_time", l.stopTime)
    .put("paused_ms", l.pausedMs)
    .put("completed", l.completed)
    .put("note", l.note)

/** A WorkoutLogWithSteps, for updates. */
internal fun workoutLogJson(l: WorkoutLog): JSONObject = JSONObject()
    .put("workoutlog", workoutLogRowJson(l))
    .put("steps", JSONArray(l.steps.map { stepLogJson(it, l.id) }))

/** A NewWorkoutLog. */
internal fun newWorkoutLogJson(l: WorkoutLog, steps: List<NewWorkoutStepLog>): JSONObject = JSONObject()
    .put("workoutlog", workoutLogRowJson(l))
    .put(
        "steps",
        JSONArray(
            steps.map {
                JSONObject()
                    .put("step", stepLogJson(it.step, 0))
                    .put("segments", JSONArray(it.segments.map(::segmentJson)))
                    .put("tags", tagsJson(it.tags))
            },
        ),
    )
