package cc.headpats.karopon.ui.workout

import android.content.Context
import android.media.AudioManager
import android.media.ToneGenerator
import cc.headpats.karopon.model.CueEvent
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
class WorkoutCues(context: Context) {
    private val tts = TtsJsBridge(context)
    private val tones = runCatching { ToneGenerator(AudioManager.STREAM_MUSIC, TONE_VOLUME) }.getOrNull()

    fun play(e: CueEvent, cues: CueSettings) {
        when (e) {
            is CueEvent.Next -> if (cues.sayNext) {
                tts.speak("Next, ${e.next.name}", true)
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
                    lines += "Workout begin"
                }
                if (e is CueEvent.Step && e.setEnded != null && cues.saySetEnd) {
                    lines += "${e.setEnded.setTitle} complete"
                }
                if (e is CueEvent.Step && e.setStarted && cues.saySetStart) {
                    lines += "Starting ${step.setTitle}"
                }
                if (cues.sayStep) {
                    lines += spokenStep(step)
                }
                if (step.between && next != null && cues.sayNext) {
                    lines += "Next, ${next.name}"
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
                    lines += "${e.last.setTitle} complete"
                }
                if (cues.sayDone) {
                    lines += "Workout complete"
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
private fun spokenStep(st: RunStep): String {
    val t = st.target
    if (st.between) {
        return "${st.name} starts in ${t.seconds} seconds"
    }
    return when (st.kind) {
        StepKind.TIMED -> "${st.name}, ${t.seconds} seconds"
        StepKind.REPS -> "${st.name}, ${t.reps} reps"
        StepKind.WEIGHTED -> "${st.name}, ${t.reps} reps, ${formatNumber(t.weight)} ${t.unit}".trim()
        StepKind.DISTANCE -> "${st.name}, ${formatNumber(t.distance)} ${t.unit}".trim()
    }
}
