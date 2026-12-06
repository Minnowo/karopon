package cc.headpats.karopon.web

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Rect
import android.view.MotionEvent
import android.view.ViewConfiguration
import android.widget.FrameLayout
import androidx.core.view.ViewCompat
import kotlin.math.abs
import kotlin.math.min

/**
 * Calls [onEdgeSwipe] on a rightward swipe that starts at the left edge, the way to open the app
 * drawer now that there is no top bar. Taps and other gestures there still reach the child.
 */
class EdgeSwipeLayout(context: Context) : FrameLayout(context) {

    private companion object {
        const val EDGE_DP = 24

        // Android allows apps to take at most 200dp per edge back from the system Back gesture.
        const val GESTURE_EXCLUSION_DP = 200

        // A swipe must move at least this many times further sideways than vertically.
        const val MIN_HORIZONTAL_RATIO = 2f
    }

    /** Called on the UI thread when an edge swipe is recognised. */
    var onEdgeSwipe: () -> Unit = {}

    private val density = resources.displayMetrics.density
    private val edgePx = EDGE_DP * density
    private val touchSlop = ViewConfiguration.get(context).scaledTouchSlop
    private var tracking = false
    private var swiped = false
    private var startX = 0f
    private var startY = 0f

    override fun onInterceptTouchEvent(ev: MotionEvent): Boolean {
        when (ev.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                tracking = ev.x <= edgePx
                swiped = false
                startX = ev.x
                startY = ev.y
            }

            MotionEvent.ACTION_MOVE -> if (tracking) {
                val dx = ev.x - startX
                val dy = abs(ev.y - startY)
                if (dx < touchSlop && dy < touchSlop) {
                    return false
                }
                tracking = false
                if (dx >= touchSlop && dx >= dy * MIN_HORIZONTAL_RATIO) {
                    swiped = true
                    onEdgeSwipe()
                    return true
                }
            }
        }
        return false
    }

    // Swallows the rest of a gesture taken by onInterceptTouchEvent. Not a click, so no performClick;
    // screen readers open the drawer through the WebView's "Open app menu" action instead.
    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        return swiped
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        val exclusionBottom = min(h, (GESTURE_EXCLUSION_DP * density).toInt())
        ViewCompat.setSystemGestureExclusionRects(this, listOf(Rect(0, 0, edgePx.toInt(), exclusionBottom)))
    }
}
