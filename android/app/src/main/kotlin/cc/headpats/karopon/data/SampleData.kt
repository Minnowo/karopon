package cc.headpats.karopon.data

import cc.headpats.karopon.model.Activity
import cc.headpats.karopon.model.Reminder
import cc.headpats.karopon.model.Tag

private const val MINUTE = 60_000L
private const val HOUR = 60 * MINUTE
private const val DAY = 24 * HOUR

/**
 * Made-up content for building the native UI before it talks to the server.
 * Times are relative to when the app started, so the data always looks recent.
 */
object SampleData {

    private val now = System.currentTimeMillis()

    private val stretching = Tag("move", "stretch")
    private val strength = Tag("move", "strength")

    val reminders = listOf(
        Reminder(
            1, "Time to move", enabled = true, intervalMinutes = 60, isAlarm = false,
            activities = listOf(
                Activity(1, "Calf raises", 60, strength),
                Activity(2, "Neck rolls", 30, stretching),
                Activity(3, "Walk around", 180, Tag("move", "walk")),
            ),
        ),
        Reminder(
            2, "Insulin check", enabled = true, intervalMinutes = 240, isAlarm = true,
            activities = emptyList(),
        ),
        Reminder(
            3, "Stretch", enabled = false, intervalMinutes = 90, isAlarm = false,
            activities = listOf(Activity(4, "Hamstring stretch", 60, stretching)),
        ),
    )
}
