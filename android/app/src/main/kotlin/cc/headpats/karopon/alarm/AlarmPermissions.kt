package cc.headpats.karopon.alarm

import android.Manifest
import android.app.AlarmManager
import android.app.NotificationManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.provider.Settings
import androidx.activity.ComponentActivity
import androidx.activity.result.contract.ActivityResultContracts

/** Asks for everything reminders need to fire. Must be created before the activity is started. */
class AlarmPermissions(private val activity: ComponentActivity) {

    private val requestNotificationPermission =
        activity.registerForActivityResult(ActivityResultContracts.RequestPermission()) {}

    // The web schedules every reminder in turn, so only ask on the first one.
    private var asked = false

    /** Asks once per activity, for whatever is missing. Call on the UI thread. */
    fun ensure() {
        if (asked) {
            return
        }
        asked = true

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            requestNotificationPermission.launch(Manifest.permission.POST_NOTIFICATIONS)
        }

        val alarmManager = activity.getSystemService(Context.ALARM_SERVICE) as AlarmManager
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S && !alarmManager.canScheduleExactAlarms()) {
            openSettings(Settings.ACTION_REQUEST_SCHEDULE_EXACT_ALARM)
        }

        // Android 14+ no longer grants USE_FULL_SCREEN_INTENT automatically for apps
        // targeting API 34 - without this, alarm-mode reminders silently fall back to
        // a plain heads-up notification instead of ringing over the lock screen.
        val notificationManager = activity.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE && !notificationManager.canUseFullScreenIntent()) {
            openSettings(Settings.ACTION_MANAGE_APP_USE_FULL_SCREEN_INTENT)
        }
    }

    private fun openSettings(action: String) {
        activity.startActivity(Intent(action, Uri.parse("package:${activity.packageName}")))
    }
}
