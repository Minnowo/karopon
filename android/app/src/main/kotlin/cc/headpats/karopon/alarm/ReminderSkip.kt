package cc.headpats.karopon.alarm

import android.content.Context
import android.util.Log
import android.widget.Toast
import cc.headpats.karopon.R
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.data.AppSettings
import cc.headpats.karopon.data.ServerMode
import cc.headpats.karopon.data.sessionSecret
import cc.headpats.karopon.model.ReminderRow
import cc.headpats.karopon.model.nextFireTime
import cc.headpats.karopon.model.parseCronSchedule
import cc.headpats.karopon.server.LOCAL_SERVER_PORT
import cc.headpats.karopon.server.LOCAL_SERVER_URL
import cc.headpats.karopon.server.LocalServer
import java.io.IOException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import org.json.JSONException
import org.json.JSONObject

private const val TAG = "ReminderSkip"

// The local server may still be starting when the alarm rings with the app closed.
private const val CONNECT_ATTEMPTS = 10
private const val CONNECT_RETRY_MS = 1000L

// How far back the timespan list goes when looking for the reminder's running timers.
private const val TIMESPAN_LOOKUP_LIMIT = 200

/**
 * The ring screen's Skip: does what the web reminder prompt's Skip does (stop the reminder's
 * running timers, restart its interval from now) and schedules the next alarm, without the app.
 * The ring screen closes right away, so this runs in its own scope rather than the activity's.
 */
object ReminderSkip {

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main)

    /** [fallback] runs when the server can't be reached or refuses, so the reminder isn't lost. */
    fun skip(context: Context, reminderID: Int, fallback: () -> Unit) {
        val app = context.applicationContext
        scope.launch {
            try {
                val next = skipOnServer(app, reminderID)
                if (next != null) {
                    val (r, fireAt) = next
                    // Title and body as the web's alarm sync sends them.
                    AlarmScheduler(app).schedule(reminderID, fireAt, r.name, r.name, r.isAlarm, r.sound)
                }
            } catch (e: Exception) {
                Log.e(TAG, "couldn't skip reminder $reminderID", e)
                fallback()
                Toast.makeText(app, app.getString(R.string.alarm_skip_failed), Toast.LENGTH_LONG).show()
            }
        }
    }

    /** Returns the updated reminder and when it fires next, or null if it shouldn't fire again. */
    private suspend fun skipOnServer(context: Context, reminderID: Int): Pair<ReminderRow, Long>? {
        val settings = AppSettings.load(context)
        val api = when (settings.serverMode) {
            ServerMode.LOCAL -> {
                // A no-op when the app already started it.
                LocalServer.start(context.filesDir.absolutePath, LOCAL_SERVER_PORT, sessionSecret(context), null)
                ApiClient(LOCAL_SERVER_URL)
            }

            ServerMode.REMOTE -> ApiClient(settings.remoteUrl)
        }

        val reminder = withRetry { api.getReminders() }.find { it.id == reminderID.toLong() }
        if (reminder == null) {
            // Deleted since the alarm was set.
            return null
        }

        val now = System.currentTimeMillis()
        stopRunningTimers(api, reminder, now)

        val skipped = reminder.copy(lastActivityAt = now, activeTimers = "{}")
        api.updateReminder(skipped)

        if (!skipped.enabled) {
            return null
        }
        val dueAt = now + skipped.intervalMinutes * 60_000L
        val fireAt = nextFireTime(dueAt, parseCronSchedule(skipped.cron), now) ?: return null
        return Pair(skipped, fireAt)
    }

    // Matches stopAllRunningTimers in the web's reminder_prompt_panel.tsx.
    private suspend fun stopRunningTimers(api: ApiClient, reminder: ReminderRow, now: Long) {
        val timespanIDs = activeTimerIDs(reminder.activeTimers)
        if (timespanIDs.isEmpty()) {
            return
        }
        for (span in api.getTimespans(TIMESPAN_LOOKUP_LIMIT)) {
            if (span.id !in timespanIDs || !span.isRunning) {
                continue
            }
            // A timer started on a device whose clock is ahead would otherwise stop before it started.
            api.updateTimespan(span.copy(stopTime = maxOf(now, span.startTime)))
        }
    }

    private fun activeTimerIDs(raw: String): Set<Long> {
        if (raw.isEmpty()) {
            return emptySet()
        }
        val ids = mutableSetOf<Long>()
        try {
            val o = JSONObject(raw)
            for (key in o.keys()) {
                val id = o.optLong(key, 0L)
                if (id > 0L) {
                    ids.add(id)
                }
            }
        } catch (e: JSONException) {
            Log.w(TAG, "bad active_timers: $raw", e)
        }
        return ids
    }

    private suspend fun <T> withRetry(call: suspend () -> T): T {
        var attempt = 1
        while (true) {
            try {
                return call()
            } catch (e: IOException) {
                if (attempt >= CONNECT_ATTEMPTS) {
                    throw e
                }
                attempt++
                delay(CONNECT_RETRY_MS)
            }
        }
    }
}
