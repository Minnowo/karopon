package cc.headpats.karopon.ui.food

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableDoubleStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import cc.headpats.karopon.model.EventLog
import cc.headpats.karopon.model.Food
import cc.headpats.karopon.model.FoodLog
import cc.headpats.karopon.model.Macros
import cc.headpats.karopon.model.UserSettings
import cc.headpats.karopon.model.calcInsulin
import cc.headpats.karopon.model.macros

/** One food row in the event editor. */
class FoodRow(val key: Int, name: String, unit: String, portion: Double, macros: Macros, template: Food?) {
    var name by mutableStateOf(name)
    var unit by mutableStateOf(unit)
    var portion by mutableDoubleStateOf(portion)

    /** Nutrition for the whole portion. */
    var macros by mutableStateOf(macros)

    /** The library food this row matches, per 1 unit. Changing the portion rescales from it. */
    var template by mutableStateOf(template)

    val isBlank get() = name.isBlank()
}

/**
 * Editing state for one event log, with the same rules as the web's AddEventsPanel and
 * AddFoodlogPanelRow. [initial] is the log being edited or copied; [keepTime] keeps its time
 * (editing) rather than using now (new or copy).
 */
class EventDraft(
    private val user: UserSettings,
    private val foods: List<Food>,
    initial: EventLog?,
    keepTime: Boolean,
) {
    var event by mutableStateOf(initial?.event ?: "")
    var time by mutableLongStateOf(if (keepTime && initial != null) initial.userTime else System.currentTimeMillis())
    var bloodSugar by mutableDoubleStateOf(0.0)
    var insulinToCarbRatio by mutableDoubleStateOf(0.0)
    var insulinTaken by mutableDoubleStateOf(0.0)
    val rows = mutableStateListOf<FoodRow>()

    private var nextKey = 0
    private val trailingRows = maxOf(1, user.eventLogTrailingRows)

    init {
        fillFrom(initial)
    }

    /** Copies another log's readings and foods, but not its name or time (web: setFromLastEvent). */
    fun fillFrom(log: EventLog?) {
        bloodSugar = log?.bloodGlucose ?: 0.0
        insulinToCarbRatio = log?.insulinToCarbRatio ?: 0.0
        insulinTaken = log?.actualInsulinTaken ?: 0.0
        rows.clear()
        log?.foods?.forEach { food ->
            rows += FoodRow(nextKey++, food.name, food.unit, food.portion, food.macros, libraryFood(food.name))
        }
        ensureTrailingRows()
    }

    /** Picking an event name can fill the editor from the last time it was logged (a user setting). */
    fun selectEvent(name: String, eventLogs: List<EventLog>) {
        event = name
        if (user.fillEventlogFromLast) {
            eventLogs.firstOrNull { it.event == name }?.let(::fillFrom)
        }
    }

    fun rename(row: FoodRow, name: String) {
        row.name = name
        row.template = libraryFood(name)
        row.template?.let { row.unit = it.unit }
        ensureTrailingRows()
    }

    /** Picking a library food: 1 unit of it, like the web. */
    fun select(row: FoodRow, food: Food) {
        val perUnit = food.scaledTo(1.0)
        row.name = food.name
        row.unit = food.unit
        row.portion = 1.0
        row.macros = perUnit.macros
        row.template = perUnit
        ensureTrailingRows()
    }

    fun setPortion(row: FoodRow, portion: Double) {
        row.portion = portion
        // Foods not in the library keep their nutrition; only the amount changes.
        row.template?.let { row.macros = it.macros * portion }
    }

    fun remove(row: FoodRow) {
        rows.remove(row)
        ensureTrailingRows()
    }

    /** Rows that count toward the totals and get saved. */
    private val filledRows get() = rows.filter { !it.isBlank && it.portion != 0.0 }

    val totals: Macros get() = filledRows.fold(Macros.Zero) { total, row -> total + row.macros }

    val recommendedInsulin: Double
        get() = calcInsulin(totals.netCarbs, bloodSugar, user.targetBloodSugar, insulinToCarbRatio, user.insulinSensitivityFactor)

    fun toEventLog(id: Long) = EventLog(
        id = id,
        event = event.trim(),
        userTime = time,
        bloodGlucose = bloodSugar,
        bloodGlucoseTarget = user.targetBloodSugar,
        insulinSensitivityFactor = user.insulinSensitivityFactor,
        insulinToCarbRatio = insulinToCarbRatio,
        recommendedInsulinAmount = recommendedInsulin,
        actualInsulinTaken = insulinTaken,
        foods = rows.filter { !it.isBlank }.map { row ->
            val m = row.macros
            FoodLog(0, row.name.trim(), row.unit.trim(), row.portion, m.protein, m.carb, m.fibre, m.fat)
        },
    )

    private fun libraryFood(name: String) = foods.firstOrNull { it.name == name }?.scaledTo(1.0)

    /** Keeps [trailingRows] empty rows at the end, so there's always somewhere to add a food. */
    private fun ensureTrailingRows() {
        val trailingBlank = rows.asReversed().takeWhile { it.isBlank }.size
        repeat(trailingRows - trailingBlank) {
            rows += FoodRow(nextKey++, "", "", 0.0, Macros.Zero, null)
        }
    }
}
