package cc.headpats.karopon.ui.components

import android.content.Context
import android.text.format.DateFormat
import cc.headpats.karopon.R
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale
import kotlin.math.roundToLong

private val timeFormat = DateTimeFormatter.ofLocalizedTime(FormatStyle.SHORT)

private fun localDate(millis: Long) = Instant.ofEpochMilli(millis).atZone(ZoneId.systemDefault())

/** The day-and-month pattern for the app's language, in the order that language uses. */
private fun dateFormat(context: Context): DateTimeFormatter {
    val locale = context.resources.configuration.locales[0]
    return DateTimeFormatter.ofPattern(DateFormat.getBestDateTimePattern(locale, "EEEdMMM"))
}

/** "14:05", or "Yesterday 14:05" / "Mon 3 Oct 14:05" for older times. */
fun formatTime(context: Context, millis: Long): String {
    val time = localDate(millis)
    val clock = time.format(timeFormat)
    return when (time.toLocalDate()) {
        LocalDate.now() -> clock
        LocalDate.now().minusDays(1) -> context.getString(R.string.component_time_yesterday, clock)
        else -> context.getString(R.string.component_date_time, time.format(dateFormat(context)), clock)
    }
}

fun formatDate(context: Context, millis: Long): String = localDate(millis).format(dateFormat(context))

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
