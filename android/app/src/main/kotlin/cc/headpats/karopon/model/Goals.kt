package cc.headpats.karopon.model

import java.time.ZoneId
import kotlin.math.roundToLong

// Goal logic ported from the web (src/ui/src/pages/goalspage/goal_progress.ts).

// TIME goals store their tags in target_metric as "namespace:name" strings joined by the ASCII
// unit separator (0x1F), which can't be typed into a tag name. Opaque to the server.
private const val GOAL_TAG_DELIMITER = '\u001f'

fun encodeGoalTags(tags: List<Tag>): String = tags.joinToString(GOAL_TAG_DELIMITER.toString())

fun decodeGoalTags(targetMetric: String): List<Tag> =
    if (targetMetric.isEmpty()) {
        emptyList()
    } else {
        targetMetric.split(GOAL_TAG_DELIMITER).map { Tag(it.substringBefore(':'), it.substringAfter(':', "")) }
    }

/** The stats range for the period the goal is in now, as the web asks for it: [start, end). */
val GoalTimeExpr.statsRange: Pair<String, String>
    get() = when (this) {
        GoalTimeExpr.HOURLY -> "now-0h" to "now+1h"
        GoalTimeExpr.DAILY -> "now-0d" to "now+1d"
        GoalTimeExpr.WEEKLY -> "now-0w" to "now+1w"
        GoalTimeExpr.MONTHLY -> "now-0m" to "now+1m"
        GoalTimeExpr.YEARLY -> "now-0y" to "now+1y"
    }

/** When the goal's current period ends: the end of [statsRange], resolved like the server does. */
fun goalPeriodEnd(timeExpr: GoalTimeExpr, dayOffsetSeconds: Long, nowMillis: Long, zone: ZoneId = ZoneId.systemDefault()): Long =
    parseRelativeTime(timeExpr.statsRange.second, dayOffsetSeconds, nowMillis, zone) ?: nowMillis

/** Whether [current] satisfies the goal, compared at the one decimal place both are shown with. */
fun Goal.isMet(current: Double): Boolean {
    val c = (current * 10).roundToLong()
    val t = (targetValue * 10).roundToLong()
    return when (comparison) {
        GoalComparison.EQUAL_TO -> c == t
        GoalComparison.LESS_THAN -> c < t
        GoalComparison.GREATER_THAN -> c > t
        GoalComparison.LESS_THAN_OR_EQUAL_TO -> c <= t
        GoalComparison.GREATER_THAN_OR_EQUAL_TO -> c >= t
    }
}
