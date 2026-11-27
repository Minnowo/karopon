package cc.headpats.karopon.ui.workout

import android.content.Context
import androidx.core.content.edit
import cc.headpats.karopon.api.cuesJson
import cc.headpats.karopon.api.objects
import cc.headpats.karopon.api.parseCues
import cc.headpats.karopon.api.parseSegment
import cc.headpats.karopon.api.parseStep
import cc.headpats.karopon.api.parseTags
import cc.headpats.karopon.api.segmentJson
import cc.headpats.karopon.api.stepJson
import cc.headpats.karopon.api.tagsJson
import cc.headpats.karopon.data.appPrefs
import cc.headpats.karopon.model.RunState
import cc.headpats.karopon.model.RunStep
import cc.headpats.karopon.model.StepKind
import cc.headpats.karopon.model.StepProgress
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject

/**
 * Keeps the workout in progress in SharedPreferences, so it survives the app being closed
 * (the web keeps its run in localStorage). One per server, since the run refers to its workout.
 */
class RunStore(context: Context, baseUrl: String) {
    private val prefs = context.applicationContext.appPrefs()
    private val key = "workout_run:$baseUrl"

    fun load(): RunState? {
        val text = prefs.getString(key, null) ?: return null
        return try {
            parseRun(JSONObject(text))
        } catch (_: JSONException) {
            null
        }
    }

    fun save(run: RunState?) {
        prefs.edit {
            if (run == null) remove(key) else putString(key, runJson(run).toString())
        }
    }
}

private fun JSONObject.putNullable(key: String, value: Long?) = put(key, value ?: JSONObject.NULL)

private fun JSONObject.optNullableLong(key: String): Long? = if (isNull(key)) null else getLong(key)

private fun runJson(s: RunState): JSONObject = JSONObject()
    .put("workout_id", s.workoutId)
    .put("name", s.name)
    .put(
        "steps",
        JSONArray(
            s.steps.map {
                JSONObject()
                    .put("exercise_id", it.exerciseId)
                    .put("name", it.name)
                    .put("kind", it.kind.json)
                    .put("set", it.set)
                    .put("set_name", it.setName)
                    .put("round", it.round)
                    .put("rounds", it.rounds)
                    .put("step", it.step)
                    .put("tags", tagsJson(it.tags))
                    .put("target", stepJson(it.target))
                    .put("between", it.between)
            },
        ),
    )
    .put("index", s.index)
    .put("started_at", s.startedAt)
    .putNullable("paused_at", s.pausedAt)
    .put("paused_ms", s.pausedMs)
    .put("furthest", s.furthest)
    .put("current", JSONArray(s.current.map(::segmentJson)))
    .putNullable("segment_start", s.segmentStart)
    .put(
        "progress",
        JSONArray(
            s.progress.map {
                JSONObject()
                    .put("segments", JSONArray(it.segments.map(::segmentJson)))
                    .put("actual_reps", it.actualReps)
                    .put("actual_weight", it.actualWeight)
                    .put("actual_distance", it.actualDistance)
            },
        ),
    )
    .putNullable("finished_at", s.finishedAt)
    .put("completed", s.completed)
    .put("waiting", s.waiting)
    .put("cues", cuesJson(s.cues))

private fun parseRun(o: JSONObject): RunState {
    val steps = o.getJSONArray("steps").objects().map {
        RunStep(
            exerciseId = it.optLong("exercise_id"),
            name = it.optString("name"),
            kind = StepKind.from(it.optString("kind")),
            set = it.optInt("set"),
            setName = it.optString("set_name"),
            round = it.optInt("round"),
            rounds = it.optInt("rounds", 1),
            step = it.optInt("step"),
            tags = parseTags(it.optJSONArray("tags")),
            target = parseStep(it.getJSONObject("target")),
            between = it.optBoolean("between"),
        )
    }
    val progress = o.getJSONArray("progress").objects().map {
        StepProgress(
            segments = it.optJSONArray("segments").objects().map(::parseSegment),
            actualReps = it.optInt("actual_reps"),
            actualWeight = it.optDouble("actual_weight", 0.0),
            actualDistance = it.optDouble("actual_distance", 0.0),
        )
    }
    if (steps.isEmpty() || progress.size != steps.size) {
        throw JSONException("run has no steps")
    }
    return RunState(
        workoutId = o.optLong("workout_id"),
        name = o.optString("name"),
        steps = steps,
        index = o.optInt("index").coerceIn(0, steps.lastIndex),
        startedAt = o.optLong("started_at"),
        pausedAt = o.optNullableLong("paused_at"),
        pausedMs = o.optLong("paused_ms"),
        furthest = o.optInt("furthest"),
        current = o.optJSONArray("current").objects().map(::parseSegment),
        segmentStart = o.optNullableLong("segment_start"),
        progress = progress,
        finishedAt = o.optNullableLong("finished_at"),
        completed = o.optBoolean("completed"),
        waiting = o.optBoolean("waiting"),
        cues = parseCues(o.optJSONObject("cues") ?: JSONObject()),
    )
}
