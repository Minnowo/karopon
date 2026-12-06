package cc.headpats.karopon.alarm

import android.app.KeyguardManager
import android.app.NotificationManager
import android.content.Context
import android.content.Intent
import android.media.AudioAttributes
import android.media.MediaPlayer
import android.media.RingtoneManager
import android.os.Build
import android.os.Bundle
import android.os.VibrationEffect
import android.os.Vibrator
import android.os.VibratorManager
import android.util.Log
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import cc.headpats.karopon.MainActivity
import cc.headpats.karopon.R
import cc.headpats.karopon.data.loadThemeColorsJson
import cc.headpats.karopon.ui.alarm.RingScreen
import cc.headpats.karopon.ui.theme.KaroponTheme
import cc.headpats.karopon.ui.theme.parseWebThemeColors

// Matches SNOOZE_MINUTES in the web's reminder_prompt_panel.tsx.
private const val SNOOZE_MINUTES = 5
private const val TAG = "AlarmRingActivity"

class AlarmRingActivity : ComponentActivity() {

    private var mediaPlayer: MediaPlayer? = null
    private var vibrator: Vibrator? = null
    private var reminderID: Int = 0
    private var title: String = ""
    private var body: String = ""
    private var sound: String = ""

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        setShowWhenLocked(true)
        setTurnScreenOn(true)

        reminderID = intent.getIntExtra(EXTRA_REMINDER_ID, 0)
        title = intent.getStringExtra(EXTRA_TITLE) ?: getString(R.string.alarm_default_title)
        body = intent.getStringExtra(EXTRA_BODY) ?: ""
        sound = intent.getStringExtra(EXTRA_SOUND) ?: ""

        startRinging()

        // Same colors as the main app, from the last theme the web UI sent.
        val webColors = parseWebThemeColors(loadThemeColorsJson(this))
        setContent {
            KaroponTheme(this, webColors) {
                RingScreen(title, body, SNOOZE_MINUTES, onSnooze = ::snooze, onSkip = ::skip, onDismiss = ::dismiss)
            }
        }
    }

    private fun startRinging() {
        val uri = RingtoneManager.getActualDefaultRingtoneUri(this, RingtoneManager.TYPE_ALARM)
            ?: RingtoneManager.getDefaultUri(RingtoneManager.TYPE_ALARM)

        mediaPlayer = MediaPlayer().apply {
            setAudioAttributes(
                AudioAttributes.Builder()
                    .setUsage(AudioAttributes.USAGE_ALARM)
                    .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION)
                    .build(),
            )
            setDataSource(this@AlarmRingActivity, uri)
            isLooping = true
            prepare()
            start()
        }

        vibrator = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            (getSystemService(Context.VIBRATOR_MANAGER_SERVICE) as VibratorManager).defaultVibrator
        } else {
            @Suppress("DEPRECATION")
            getSystemService(Context.VIBRATOR_SERVICE) as Vibrator
        }
        vibrator?.vibrate(VibrationEffect.createWaveform(longArrayOf(0, 1000, 1000), 0))
    }

    private fun dismiss() {
        stopRinging()
        (getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager).cancel(reminderID)

        val keyguardManager = getSystemService(Context.KEYGUARD_SERVICE) as KeyguardManager
        keyguardManager.requestDismissKeyguard(
            this,
            object : KeyguardManager.KeyguardDismissCallback() {
                override fun onDismissSucceeded() = launchMainActivity()
                override fun onDismissError() = launchMainActivity()
                override fun onDismissCancelled() = launchMainActivity()
            },
        )
    }

    // Rings again later; stays out of the way (no app launch) like a clock app's snooze.
    // The server's reminder is untouched, so the app still shows it as due until it's handled there.
    private fun snooze() {
        stopRinging()
        (getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager).cancel(reminderID)
        scheduleSnooze(applicationContext, reminderID, title, body, sound)
        finish()
    }

    // Like the app prompt's Skip: the reminder starts a new interval and rings again after it.
    // Falls back to a snooze if the server can't be reached, so the reminder isn't lost.
    private fun skip() {
        stopRinging()
        (getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager).cancel(reminderID)
        val app = applicationContext
        val id = reminderID
        val title = title
        val body = body
        val sound = sound
        ReminderSkip.skip(app, id) { scheduleSnooze(app, id, title, body, sound) }
        finish()
    }

    private fun launchMainActivity() {
        startActivity(Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP))
        finish()
    }

    private fun stopRinging() {
        mediaPlayer?.stop()
        mediaPlayer?.release()
        mediaPlayer = null
        vibrator?.cancel()
        vibrator = null
    }

    override fun onDestroy() {
        stopRinging()
        super.onDestroy()
    }
}

private fun scheduleSnooze(context: Context, reminderID: Int, title: String, body: String, sound: String) {
    val whenMillis = System.currentTimeMillis() + SNOOZE_MINUTES * 60_000L
    try {
        AlarmScheduler(context).schedule(reminderID, whenMillis, title, body, true, sound)
    } catch (e: Exception) {
        Log.e(TAG, "couldn't snooze reminder $reminderID", e)
    }
}
