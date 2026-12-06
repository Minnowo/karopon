package cc.headpats.karopon.ui.workout

import android.content.Context
import android.media.AudioManager
import android.media.ToneGenerator
import cc.headpats.karopon.model.CueEvent
import cc.headpats.karopon.R
import cc.headpats.karopon.model.CueSettings
import cc.headpats.karopon.model.RunStep
import cc.headpats.karopon.model.StepKind
import cc.headpats.karopon.model.formatNumber
import cc.headpats.karopon.web.bridge.TtsJsBridge

private const val TONE_VOLUME = 80
private const val TONE_MS = 200

/**
 * Turns run events into speech and tones, as a workout's cue settings allow (the web's cues.ts).
 * Speaks through the same TextToSpeech wrapper the web UI uses, so other audio ducks the same way.
 */
class WorkoutCues(private val context: Context) {
    private val tts = TtsJsBridge(context)
    private val tones = runCatching { ToneGenerator(AudioManager.STREAM_MUSIC, TONE_VOLUME) }.getOrNull()

    fun play(e: CueEvent, cues: CueSettings) {
        when (e) {
            is CueEvent.Next -> if (cues.sayNext) {
                tts.speak(context.getString(R.string.workout_cue_next, e.next.name), true)
            }
            is CueEvent.Countdown -> {
                if (cues.beeps) {
                    tone(ToneGenerator.TONE_PROP_BEEP)
                }
                if (cues.sayCountdown) {
                    tts.speak(e.secondsLeft.toString(), false)
                }
            }
            is CueEvent.Start, is CueEvent.Step -> {
                if (cues.beeps) {
                    tone(ToneGenerator.TONE_PROP_ACK)
                }
                val step = if (e is CueEvent.Step) e.step else (e as CueEvent.Start).step
                val next = if (e is CueEvent.Step) e.next else (e as CueEvent.Start).next
                val lines = mutableListOf<String>()
                if (e is CueEvent.Start && cues.sayStep) {
                    lines += context.getString(R.string.workout_cue_begin)
                }
                if (e is CueEvent.Step && e.setEnded != null && cues.saySetEnd) {
                    lines += context.getString(R.string.workout_cue_set_complete, e.setEnded.setTitle(context))
                }
                if (e is CueEvent.Step && e.setStarted && cues.saySetStart) {
                    lines += context.getString(R.string.workout_cue_set_starting, step.setTitle(context))
                }
                if (cues.sayStep) {
                    lines += spokenStep(context, step)
                }
                if (step.between && next != null && cues.sayNext) {
                    lines += context.getString(R.string.workout_cue_next, next.name)
                }
                if (lines.isNotEmpty()) {
                    tts.speak(lines.joinToString(". "), true)
                }
            }
            is CueEvent.Done -> {
                if (cues.beeps) {
                    tone(ToneGenerator.TONE_PROP_BEEP2)
                }
                val lines = mutableListOf<String>()
                if (cues.saySetEnd) {
                    lines += context.getString(R.string.workout_cue_set_complete, e.last.setTitle(context))
                }
                if (cues.sayDone) {
                    lines += context.getString(R.string.workout_cue_done)
                }
                if (lines.isNotEmpty()) {
                    tts.speak(lines.joinToString(". "), true)
                }
            }
        }
    }

    fun stop() = tts.stop()

    fun release() {
        tts.shutdown()
        tones?.release()
    }

    private fun tone(type: Int) {
        tones?.startTone(type, TONE_MS)
    }
}

/** "Push-ups, 12 reps" or "Squat, 8 reps, 60 kg". */
private fun spokenStep(context: Context, st: RunStep): String {
    val t = st.target
    val res = context.resources
    if (st.between) {
        return res.getQuantityString(R.plurals.workout_cue_starts_in, t.seconds, st.name, t.seconds)
    }
    return when (st.kind) {
        StepKind.TIMED -> res.getQuantityString(R.plurals.workout_cue_timed, t.seconds, st.name, t.seconds)
        StepKind.REPS -> res.getQuantityString(R.plurals.workout_cue_reps, t.reps, st.name, t.reps)
        StepKind.WEIGHTED ->
            res.getQuantityString(R.plurals.workout_cue_weighted, t.reps, st.name, t.reps, formatNumber(t.weight), t.unit).trim()
        StepKind.DISTANCE -> context.getString(R.string.workout_cue_distance, st.name, formatNumber(t.distance), t.unit).trim()
    }
}
