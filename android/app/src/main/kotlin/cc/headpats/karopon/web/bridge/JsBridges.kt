package cc.headpats.karopon.web.bridge

import android.webkit.WebView

// The JS bridges the web UI uses.
class JsBridges(
    private val alarms: AlarmJsBridge,
    private val tts: TtsJsBridge,
    private val theme: ThemeJsBridge,
) {

    /**
     * Adds every bridge to [webView] under its window name. The names must match
     * src/ui/src/platform/android.ts. Bridge methods are called on a WebView thread.
     */
    fun addTo(webView: WebView) {
        webView.addJavascriptInterface(alarms, "AndroidAlarms")
        webView.addJavascriptInterface(tts, "AndroidTts")
        webView.addJavascriptInterface(theme, "AndroidTheme")
    }
}
