package cc.headpats.karopon.web.bridge

import android.util.Log
import android.webkit.JavascriptInterface
import cc.headpats.karopon.alarm.AlarmScheduler

private const val TAG = "AlarmJsBridge"

// Exposed to the web UI as window.AndroidAlarms. Called on a WebView binder thread.
// An exception here reaches the page as "Java exception was raised during method invocation"
// and breaks the web app's reminder sync, so failures are logged instead of thrown.
class AlarmJsBridge(
    private val scheduler: AlarmScheduler,
    private val ensurePermissions: () -> Unit,
) {

    @JavascriptInterface
    fun schedule(id: Int, whenMillis: Double, title: String, body: String, isAlarm: Boolean, sound: String) {
        ensurePermissions()
        try {
            scheduler.schedule(id, whenMillis.toLong(), title, body, isAlarm, sound)
        } catch (e: Exception) {
            Log.e(TAG, "couldn't schedule reminder $id", e)
        }
    }

    @JavascriptInterface
    fun cancel(id: Int) {
        try {
            scheduler.cancel(id)
        } catch (e: Exception) {
            Log.e(TAG, "couldn't cancel reminder $id", e)
        }
    }
}
