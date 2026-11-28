package cc.headpats.karopon.model

import java.time.Instant
import java.time.ZoneId

/** Server: TblUserReminder, the whole row (an update replaces all of it). */
data class ReminderRow(
    val id: Long,
    val name: String,
    val enabled: Boolean,
    val intervalMinutes: Int,
    val lastActivityAt: Long,
    val cron: String,
    val activityMode: String,
    val sound: String,
    val alarmMode: String,
    // JSON object of activity ID -> running timespan ID, opaque to the server.
    val activeTimers: String,
) {
    val isAlarm get() = alarmMode == "alarm"
}

/** One weekly window a reminder may fire in. Minutes of the day, both ends inclusive. */
data class ScheduleWindow(val dayOfWeek: Int, val startMinute: Int, val endMinute: Int)

// Ported from src/ui/src/pages/activitypage/schedule_window.ts; keep the two in sync.
// The cron string is "D:HHMM-HHMM" windows (day 0 = Sunday) joined by the ASCII Unit Separator.
private const val WINDOW_DELIMITER = '\u001f'
private const val MINUTES_PER_DAY = 24 * 60

fun parseCronSchedule(cron: String): List<ScheduleWindow> {
    val windows = mutableListOf<ScheduleWindow>()
    for (entry in cron.split(WINDOW_DELIMITER)) {
        val parts = entry.split(':')
        if (parts.size != 2) {
            continue
        }
        val range = parts[1].split('-')
        if (range.size != 2) {
            continue
        }
        val day = parts[0].toIntOrNull() ?: continue
        val start = hhmmToMinutes(range[0]) ?: continue
        val end = hhmmToMinutes(range[1]) ?: continue
        if (day !in 0..6) {
            continue
        }
        windows.add(ScheduleWindow(day, start, end))
    }
    return windows
}

private fun hhmmToMinutes(hhmm: String): Int? {
    if (hhmm.length != 4) {
        return null
    }
    val h = hhmm.substring(0, 2).toIntOrNull() ?: return null
    val m = hhmm.substring(2, 4).toIntOrNull() ?: return null
    val minutes = h * 60 + m
    if (minutes !in 0 until MINUTES_PER_DAY) {
        return null
    }
    return minutes
}

/**
 * The first moment at or after max(dueAt, now) that falls in a window, or null when there are
 * no windows. Windows repeat weekly, so 8 days of scanning always finds one if any exist.
 */
fun nextFireTime(dueAt: Long, windows: List<ScheduleWindow>, now: Long, zone: ZoneId = ZoneId.systemDefault()): Long? {
    if (windows.isEmpty()) {
        return null
    }

    val start = maxOf(dueAt, now)
    val startDate = Instant.ofEpochMilli(start).atZone(zone)

    for (dayOffset in 0L..7L) {
        val day = startDate.plusDays(dayOffset)
        // java.time is Monday = 1 .. Sunday = 7; the cron uses Sunday = 0.
        val dayOfWeek = day.dayOfWeek.value % 7
        val minuteFloor = if (dayOffset == 0L) day.hour * 60 + day.minute else 0

        var best: Long? = null
        for (w in windows) {
            if (w.dayOfWeek != dayOfWeek || w.endMinute < minuteFloor) {
                continue
            }
            val fireTime = if (dayOffset == 0L && w.startMinute <= minuteFloor) {
                start
            } else {
                day.toLocalDate().atStartOfDay(zone).plusMinutes(w.startMinute.toLong()).toInstant().toEpochMilli()
            }
            if (best == null || fireTime < best) {
                best = fireTime
            }
        }

        if (best != null) {
            return best
        }
    }

    return null
}
