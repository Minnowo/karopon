package cc.headpats.karopon

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.graphics.Color
import cc.headpats.karopon.alarm.AlarmPermissions
import cc.headpats.karopon.alarm.AlarmScheduler
import cc.headpats.karopon.alarm.ReminderNotifications
import cc.headpats.karopon.data.AppSettings
import cc.headpats.karopon.data.ServerMode
import cc.headpats.karopon.data.loadThemeColorsJson
import cc.headpats.karopon.data.saveThemeColorsJson
import cc.headpats.karopon.data.sessionSecret
import cc.headpats.karopon.server.LOCAL_SERVER_PORT
import cc.headpats.karopon.server.LOCAL_SERVER_URL
import cc.headpats.karopon.server.LocalServer
import cc.headpats.karopon.ui.KaroponApp
import cc.headpats.karopon.ui.theme.KaroponTheme
import cc.headpats.karopon.ui.theme.parseWebThemeColors
import cc.headpats.karopon.web.bridge.AlarmJsBridge
import cc.headpats.karopon.web.bridge.ThemeJsBridge
import cc.headpats.karopon.web.bridge.TtsJsBridge
import java.util.concurrent.atomic.AtomicInteger

class MainActivity : ComponentActivity() {

    private companion object {
        // MainActivity instances between onCreate and onDestroy.
        // Used to track when the local server should be shutdown.
        val liveInstances = AtomicInteger(0)
    }

    // Holds the webview URL.
    private val urlState = mutableStateOf<String?>(null)

    private val settingsState = mutableStateOf(AppSettings(ServerMode.LOCAL, ""))

    private val themeColorsState = mutableStateOf<Map<String, Color>>(emptyMap())

    private val alarmPermissions = AlarmPermissions(this)

    private lateinit var alarmScheduler: AlarmScheduler

    private lateinit var tts: TtsJsBridge

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        liveInstances.incrementAndGet()

        settingsState.value = AppSettings.load(this)
        themeColorsState.value = parseWebThemeColors(loadThemeColorsJson(this))
        tts = TtsJsBridge(this)
        alarmScheduler = AlarmScheduler(this)

        // Names must match src/ui/src/platform/android.ts. Bridge methods are called on a WebView thread.
        val jsBridges = mapOf(
            "AndroidAlarms" to AlarmJsBridge(alarmScheduler) { runOnUiThread { alarmPermissions.ensure() } },
            "AndroidTts" to tts,
            "AndroidTheme" to ThemeJsBridge { json -> runOnUiThread { setWebThemeColors(json) } },
        )

        setContent {
            val colors by themeColorsState
            KaroponTheme(this, colors) {
                KaroponApp(urlState.value, jsBridges, settingsState.value, ::saveSettings)
            }
        }

        applyServerMode()
    }

    override fun onResume() {
        super.onResume()
        // Back from granting "Alarms & reminders" in Settings, reminders can be made exact.
        alarmScheduler.upgradeToExact()
        // The web UI shows due reminders while the app is open; drop the copies in the shade.
        ReminderNotifications.appVisible = true
        ReminderNotifications.clear(this)
    }

    override fun onPause() {
        ReminderNotifications.appVisible = false
        super.onPause()
    }

    override fun onDestroy() {
        val remaining = liveInstances.decrementAndGet()
        if (remaining == 0 && !isChangingConfigurations) {
            LocalServer.stop()
        }
        tts.shutdown()
        super.onDestroy()
    }

    private fun saveSettings(settings: AppSettings) {
        settings.save(this)
        settingsState.value = settings
        applyServerMode()
    }

    private fun applyServerMode() {
        val settings = settingsState.value
        when (settings.serverMode) {
            ServerMode.LOCAL -> LocalServer.start(filesDir.absolutePath, LOCAL_SERVER_PORT, sessionSecret(this)) {
                runOnUiThread {
                    if (settingsState.value.serverMode == ServerMode.LOCAL) {
                        urlState.value = LOCAL_SERVER_URL
                    }
                }
            }

            ServerMode.REMOTE -> {
                LocalServer.stop()
                urlState.value = settings.remoteUrl
            }
        }
    }

    private fun setWebThemeColors(json: String) {
        val colors = parseWebThemeColors(json)
        if (colors.isEmpty()) {
            return
        }

        themeColorsState.value = colors
        saveThemeColorsJson(this, json)
    }
}
