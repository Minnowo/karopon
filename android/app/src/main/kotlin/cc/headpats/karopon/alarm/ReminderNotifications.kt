package cc.headpats.karopon.alarm

import android.app.NotificationManager
import android.content.Context

internal const val CHANNEL_REMINDERS = "reminders"
internal const val CHANNEL_ALARMS = "alarms"

/**
 * While the app is open the web UI shows due reminders itself (its reminder prompt), so the
 * phone shouldn't notify for them too.
 */
object ReminderNotifications {

    /** True while MainActivity is resumed. Read from AlarmReceiver, so volatile. */
    @Volatile
    var appVisible = false

    /** Removes posted reminder and alarm notifications; other notifications are kept. */
    fun clear(context: Context) {
        val notificationManager = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        for (posted in notificationManager.activeNotifications) {
            val channel = posted.notification.channelId
            if (channel == CHANNEL_REMINDERS || channel == CHANNEL_ALARMS) {
                notificationManager.cancel(posted.tag, posted.id)
            }
        }
    }
}
