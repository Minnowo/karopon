package cc.headpats.karopon.alarm

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import android.util.Log
import cc.headpats.karopon.MainActivity
import java.util.concurrent.ConcurrentHashMap

const val EXTRA_REMINDER_ID = "reminder_id"
const val EXTRA_TITLE = "title"
const val EXTRA_BODY = "body"
const val EXTRA_IS_ALARM = "is_alarm"
const val EXTRA_SOUND = "sound"

private const val TAG = "AlarmScheduler"

/**
 * Schedules reminders with AlarmManager. Exact alarms need the "Alarms & reminders" permission,
 * which a fresh install on Android 14+ doesn't have; until it's granted, reminders are scheduled
 * inexactly (they may fire a little late) and [upgradeToExact] reschedules them once it is.
 */
class AlarmScheduler(private val context: Context) {

    private data class Request(val whenMillis: Long, val title: String, val body: String, val isAlarm: Boolean, val sound: String)

    private val alarmManager = context.getSystemService(Context.ALARM_SERVICE) as AlarmManager

    // Reminders scheduled inexactly for lack of the permission, by id. Called from WebView threads.
    private val inexact = ConcurrentHashMap<Int, Request>()

    private fun canScheduleExact() = Build.VERSION.SDK_INT < Build.VERSION_CODES.S || alarmManager.canScheduleExactAlarms()

    fun schedule(id: Int, whenMillis: Long, title: String, body: String, isAlarm: Boolean, sound: String) {
        val request = Request(whenMillis, title, body, isAlarm, sound)
        if (canScheduleExact()) {
            try {
                scheduleExact(id, request)
                inexact.remove(id)
                return
            } catch (e: SecurityException) {
                // Revoked between the check and the call.
                Log.w(TAG, "exact alarm refused, scheduling inexactly", e)
            }
        }
        alarmManager.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, whenMillis, broadcastIntent(id, request))
        inexact[id] = request
    }

    /** Reschedules reminders that were scheduled inexactly, if exact alarms are allowed now. */
    fun upgradeToExact() {
        if (inexact.isEmpty() || !canScheduleExact()) {
            return
        }
        for ((id, request) in inexact.toMap()) {
            schedule(id, request.whenMillis, request.title, request.body, request.isAlarm, request.sound)
        }
    }

    private fun broadcastIntent(id: Int, r: Request): PendingIntent {
        val intent = Intent(context, AlarmReceiver::class.java).apply {
            putExtra(EXTRA_REMINDER_ID, id)
            putExtra(EXTRA_TITLE, r.title)
            putExtra(EXTRA_BODY, r.body)
            putExtra(EXTRA_IS_ALARM, r.isAlarm)
            putExtra(EXTRA_SOUND, r.sound)
        }
        return PendingIntent.getBroadcast(
            context,
            id,
            intent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
    }

    private fun scheduleExact(id: Int, r: Request) {
        val pendingIntent = broadcastIntent(id, r)
        if (r.isAlarm) {
            // Exempt from Doze, shows the alarm-clock status bar icon.
            val showIntent = PendingIntent.getActivity(
                context,
                id,
                Intent(context, MainActivity::class.java),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
            )
            alarmManager.setAlarmClock(AlarmManager.AlarmClockInfo(r.whenMillis, showIntent), pendingIntent)
        } else {
            alarmManager.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, r.whenMillis, pendingIntent)
        }
    }

    fun cancel(id: Int) {
        inexact.remove(id)
        val intent = Intent(context, AlarmReceiver::class.java)
        val pendingIntent = PendingIntent.getBroadcast(
            context,
            id,
            intent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        alarmManager.cancel(pendingIntent)
        pendingIntent.cancel()
    }
}
