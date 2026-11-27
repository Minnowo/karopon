package cc.headpats.karopon.web

import android.webkit.JsResult
import android.webkit.WebChromeClient
import android.webkit.WebView

/** An alert() or confirm() from the page, waiting for the user. Exactly one of confirm/cancel must be called. */
class JsDialog(val message: String, val isConfirm: Boolean, private val result: JsResult) {
    fun confirm() = result.confirm()

    fun cancel() = result.cancel()
}

/** Hands the page's alert() and confirm() to [onDialog] to show natively; WebView drops them otherwise. */
class KaroponWebChromeClient(private val onDialog: (JsDialog) -> Unit) : WebChromeClient() {

    override fun onJsAlert(view: WebView?, url: String?, message: String?, result: JsResult): Boolean {
        onDialog(JsDialog(message ?: "", isConfirm = false, result))
        return true
    }

    override fun onJsConfirm(view: WebView?, url: String?, message: String?, result: JsResult): Boolean {
        onDialog(JsDialog(message ?: "", isConfirm = true, result))
        return true
    }
}
