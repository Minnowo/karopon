package cc.headpats.karopon.web.bridge

import android.webkit.JavascriptInterface

// Exposed to the web UI as window.AndroidTheme. Receives its theme colors so the native UI can match them.
class ThemeJsBridge(private val onColors: (json: String) -> Unit) {

    @JavascriptInterface
    fun setColors(json: String) {
        onColors(json)
    }
}
