package cc.headpats.karopon.web

import android.content.Context
import android.view.MotionEvent
import android.view.ViewConfiguration
import androidx.swiperefreshlayout.widget.SwipeRefreshLayout
import kotlin.math.abs

/**
 * Only starts a refresh on a mostly-vertical downward pull that begins near the top, while the page
 * allows it. The page's dialogs scroll inside it, so the WebView reports being at the top while the
 * user scrolls one; without these checks scrolling back up would reload the page.
 */
class VerticalSwipeRefreshLayout(context: Context) : SwipeRefreshLayout(context) {

    private companion object {
        // A pull must move at least this many times further down than sideways (about 63 degrees).
        const val MIN_VERTICAL_RATIO = 2f

        // A pull must start this close to the top of the view.
        const val TOP_BAND_DP = 96
    }

    /** Set by the page through RefreshJsBridge; written on a WebView thread, read on the UI thread. */
    @Volatile
    var pageAllowsRefresh = true

    private val topBandPx = TOP_BAND_DP * resources.displayMetrics.density

    private val touchSlop = ViewConfiguration.get(context).scaledTouchSlop
    private var startX = 0f
    private var startY = 0f
    private var decided = false
    private var declined = false

    override fun onInterceptTouchEvent(ev: MotionEvent): Boolean {
        when (ev.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                startX = ev.x
                startY = ev.y
                declined = !pageAllowsRefresh || ev.y > topBandPx
                decided = declined
            }

            MotionEvent.ACTION_MOVE -> if (!decided) {
                val dx = abs(ev.x - startX)
                val dy = ev.y - startY

                // Wait until the finger has clearly moved before judging the direction.
                if (dx < touchSlop && abs(dy) < touchSlop) {
                    return false
                }
                decided = true
                declined = dy <= 0 || dy < dx * MIN_VERTICAL_RATIO
            }
        }

        if (declined) {
            return false
        }
        return super.onInterceptTouchEvent(ev)
    }
}
