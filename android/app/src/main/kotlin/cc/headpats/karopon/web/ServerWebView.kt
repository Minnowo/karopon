package cc.headpats.karopon.web

import android.annotation.SuppressLint
import android.graphics.Bitmap
import android.view.ViewGroup
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.activity.compose.BackHandler
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.view.ViewCompat
import androidx.core.view.children
import cc.headpats.karopon.R
import cc.headpats.karopon.web.bridge.JsBridges
import cc.headpats.karopon.web.bridge.RefreshJsBridge

// The web UI's logout endpoint; it redirects to the login page.
private const val LOGOUT_PATH = "/api/logout"

/** WebView state the callbacks share. Only touched on the UI thread. */
private class WebHistory {
    var webView: WebView? = null

    // Drop all history before the next page that finishes loading.
    var clearOnFinish = false
}

/**
 * The web UI, wrapped in pull-to-refresh.
 *
 * @param url page to show; null keeps the WebView blank (e.g. while the local server starts).
 * @param jsBridges objects exposed to the page, keyed by their window.* name. Only read on first composition.
 * @param refreshTriggerDp pull distance that triggers a reload, 0 disables pull-to-refresh.
 * @param backEnabled whether Back may go back in the page's history. False while something drawn
 *   over the page (drawer, native screen) should get Back instead.
 * @param onOpenMenu opens the app drawer; called on a swipe in from the left edge, or from the
 *   "Open app menu" accessibility action.
 */
@SuppressLint("SetJavaScriptEnabled")
@Composable
fun ServerWebView(
    url: String?,
    jsBridges: JsBridges,
    refreshTriggerDp: Int,
    backEnabled: Boolean,
    onOpenMenu: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val openMenu by rememberUpdatedState(onOpenMenu)
    val history = remember { WebHistory() }
    var canGoBack by remember { mutableStateOf(false) }
    var jsDialog by remember { mutableStateOf<JsDialog?>(null) }

    // The web UI routes with #hash links, so each page visited is a history entry.
    // With nothing to go back to, Back falls through to the system and leaves the app.
    BackHandler(enabled = backEnabled && canGoBack) {
        history.webView?.goBack()
    }

    AndroidView(
        modifier = modifier,
        factory = { context ->
            val swipeRefresh = VerticalSwipeRefreshLayout(context)
            val webView = WebView(context).apply {
                settings.javaScriptEnabled = true
                settings.domStorageEnabled = true
                jsBridges.addTo(this)
                // Name must match src/ui/src/platform/android.ts.
                addJavascriptInterface(RefreshJsBridge { swipeRefresh.pageAllowsRefresh = it }, "AndroidRefresh")
                webViewClient = object : WebViewClient() {
                    // onPageStarted only sees where the logout redirects to, so catch it here.
                    override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                        // Pages from before a logout belong to the old session.
                        if (request.url.path == LOGOUT_PATH) {
                            history.clearOnFinish = true
                        }
                        return false
                    }

                    // A page that never reports (e.g. an error page) can still be refreshed.
                    override fun onPageStarted(view: WebView, url: String?, favicon: Bitmap?) {
                        swipeRefresh.pageAllowsRefresh = true
                    }

                    override fun onPageFinished(view: WebView, url: String?) {
                        swipeRefresh.isRefreshing = false
                        if (history.clearOnFinish) {
                            history.clearOnFinish = false
                            view.clearHistory()
                        }
                        canGoBack = view.canGoBack()
                    }

                    // Also called for #hash changes, which don't start a page load.
                    override fun doUpdateVisitedHistory(view: WebView, url: String?, isReload: Boolean) {
                        canGoBack = view.canGoBack()
                    }
                }
                webChromeClient = KaroponWebChromeClient { jsDialog = it }
            }
            history.webView = webView
            swipeRefresh.addView(
                webView,
                ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT),
            )
            swipeRefresh.setOnRefreshListener { webView.reload() }
            // There is no menu button, so screen reader users need another way to the drawer.
            ViewCompat.addAccessibilityAction(webView, context.getString(R.string.app_open_menu)) { _, _ ->
                openMenu()
                true
            }
            val edgeSwipe = EdgeSwipeLayout(context)
            edgeSwipe.onEdgeSwipe = { openMenu() }
            edgeSwipe.addView(
                swipeRefresh,
                ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT),
            )
            edgeSwipe
        },
        update = { edgeSwipe ->
            val swipeRefresh = edgeSwipe.getChildAt(0) as VerticalSwipeRefreshLayout
            // SwipeRefreshLayout adds its own spinner view as the first child.
            val webView = swipeRefresh.children.first { it is WebView } as WebView

            swipeRefresh.isEnabled = refreshTriggerDp > 0
            val density = swipeRefresh.resources.displayMetrics.density
            swipeRefresh.setDistanceToTriggerSync((refreshTriggerDp * density).toInt())

            // update can rerun on unrelated recompositions; only navigate when the URL changes.
            if (url != null && webView.tag != url) {
                webView.tag = url
                // A different server: Back shouldn't lead to the old one's pages.
                history.clearOnFinish = true
                webView.loadUrl(url)
            }
        },
        onRelease = { history.webView = null },
    )

    jsDialog?.let { dialog ->
        JsDialogHost(dialog, onDone = { jsDialog = null })
    }
}
