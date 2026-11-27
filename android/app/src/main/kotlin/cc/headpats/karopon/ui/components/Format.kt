package cc.headpats.karopon.ui.components

import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale
import kotlin.math.roundToLong

private val timeFormat = DateTimeFormatter.ofLocalizedTime(FormatStyle.SHORT)
private val dateFormat = DateTimeFormatter.ofPattern("EEE d MMM")

private fun localDate(millis: Long) = Instant.ofEpochMilli(millis).atZone(ZoneId.systemDefault())

/** "14:05", or "Yesterday 14:05" / "Mon 3 Oct 14:05" for older times. */
fun formatTime(millis: Long): String {
    val time = localDate(millis)
    val today = LocalDate.now()
    val day = when (time.toLocalDate()) {
        today -> ""
        today.minusDays(1) -> "Yesterday "
        else -> time.format(dateFormat) + " "
    }
    return day + time.format(timeFormat)
}

fun formatDate(millis: Long): String = localDate(millis).format(dateFormat)

/** "1h 05m", "12m", or "45s" for under a minute. */
fun formatDuration(millis: Long): String {
    val totalSeconds = millis / 1000
    val hours = totalSeconds / 3600
    val minutes = (totalSeconds % 3600) / 60
    return when {
        hours > 0 -> String.format(Locale.getDefault(), "%dh %02dm", hours, minutes)
        minutes > 0 -> "${minutes}m"
        else -> "${totalSeconds}s"
    }
}

/** Drops a trailing ".0", keeps one decimal otherwise: 12.0 -> "12", 12.34 -> "12.3". */
fun formatAmount(value: Double): String {
    val rounded = (value * 10).roundToLong() / 10.0
    return if (rounded % 1.0 == 0.0) rounded.toLong().toString() else rounded.toString()
}

/** Whole kilocalories; a decimal place there is just noise. */
fun formatCalories(kcal: Double): String = kcal.roundToLong().toString()

/** Running clock, "0:47:05". */
fun formatClock(millis: Long): String {
    val totalSeconds = millis / 1000
    return String.format(Locale.getDefault(), "%d:%02d:%02d", totalSeconds / 3600, (totalSeconds % 3600) / 60, totalSeconds % 60)
}
