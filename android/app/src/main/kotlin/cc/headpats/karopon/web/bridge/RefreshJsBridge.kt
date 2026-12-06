package cc.headpats.karopon.web.bridge

import android.webkit.JavascriptInterface

/**
 * Exposed to the web UI as window.AndroidRefresh. The page says when pull-to-refresh may reload it,
 * e.g. not while a dialog with unsaved input is open.
 */
class RefreshJsBridge(private val onAllowed: (allowed: Boolean) -> Unit) {

    /** Called on a WebView thread. */
    @JavascriptInterface
    fun setAllowed(allowed: Boolean) {
        onAllowed(allowed)
    }
}
