package cc.headpats.karopon.model

import java.time.DayOfWeek
import java.time.Duration
import java.time.Instant
import java.time.ZoneId
import java.time.temporal.ChronoUnit

private val REL_TIME = Regex("^now([+-])(\\d+)([hdwmy])$")

/**
 * Resolves a relative time expression like "now", "now-7d" or "now+1w" to epoch millis, like the
 * server's ParseRelativeTimeExpr: hours, days, months and years snap to their start, weeks walk
 * back to Monday at the current time. [dayOffsetSeconds] is when the user's day starts (not a UTC
 * offset). Null for an expression it can't read.
 */
fun parseRelativeTime(expr: String, dayOffsetSeconds: Long, nowMillis: Long, zone: ZoneId = ZoneId.systemDefault()): Long? {
    val shift = Duration.ofSeconds(dayOffsetSeconds)
    val now = Instant.ofEpochMilli(nowMillis).minus(shift).atZone(zone)
    if (expr == "now") {
        return nowMillis
    }
    val m = REL_TIME.matchEntire(expr.lowercase()) ?: return null
    val n = m.groupValues[2].toLong().let { if (m.groupValues[1] == "-") -it else it }
    val at = when (m.groupValues[3]) {
        "h" -> now.truncatedTo(ChronoUnit.HOURS).plus(shift).plusHours(n)
        "d" -> now.toLocalDate().atStartOfDay(zone).plus(shift).plusDays(n)
        "w" -> {
            var base = now.plus(shift)
            while (base.dayOfWeek != DayOfWeek.MONDAY) {
                base = base.minusDays(1)
            }
            base.plusWeeks(n)
        }
        "m" -> now.toLocalDate().withDayOfMonth(1).atStartOfDay(zone).plus(shift).plusMonths(n)
        else -> now.toLocalDate().withDayOfYear(1).atStartOfDay(zone).plus(shift).plusYears(n)
    }
    return at.toInstant().toEpochMilli()
}
