package cc.headpats.karopon.model

import androidx.annotation.StringRes
import cc.headpats.karopon.R
import java.util.TimeZone

// Same formulas as the web UI (src/ui/src/utils/netcarbs.ts, calories.ts, insulin.ts).

/** The user's caloric_calc_method setting. */
enum class CalorieFormula(val key: String) {
    AUTO("auto"),
    ATWATER("atwater"),
    ATWATER_NO_FIBRE("atwater_no_fibre"),
    ;

    companion object {
        fun from(key: String) = entries.find { it.key == key } ?: AUTO
    }
}

data class Macros(val protein: Double, val carb: Double, val fibre: Double, val fat: Double) {
    val netCarbs get() = carb - fibre

    /** Atwater factors. "Auto" is Atwater with fibre at 2 kcal/g. */
    fun calories(formula: CalorieFormula = CalorieFormula.AUTO): Double {
        val fibreFactor = if (formula == CalorieFormula.ATWATER_NO_FIBRE) 0 else 2
        return protein * 4 + netCarbs * 4 + fibre * fibreFactor + fat * 9
    }

    operator fun plus(other: Macros) =
        Macros(protein + other.protein, carb + other.carb, fibre + other.fibre, fat + other.fat)

    operator fun times(factor: Double) = Macros(protein * factor, carb * factor, fibre * factor, fat * factor)

    companion object {
        val Zero = Macros(0.0, 0.0, 0.0, 0.0)
    }
}

val Food.macros get() = Macros(protein, carb, fibre, fat)

val FoodLog.macros get() = Macros(protein, carb, fibre, fat)

val EventLog.macros get() = foods.fold(Macros.Zero) { total, food -> total + food.macros }

/** Recommended insulin units for a meal, correcting toward the target blood sugar. Never negative. */
fun calcInsulin(
    netCarbs: Double,
    bloodGlucose: Double,
    targetGlucose: Double,
    insulinToCarbRatio: Double,
    insulinSensitivityFactor: Double,
): Double {
    if (insulinSensitivityFactor == 0.0) {
        return 0.0
    }
    val adjust = (bloodGlucose - targetGlucose) / insulinSensitivityFactor
    if (netCarbs == 0.0) {
        return maxOf(0.0, adjust)
    }
    if (insulinToCarbRatio == 0.0) {
        return 0.0
    }
    return maxOf(0.0, netCarbs / insulinToCarbRatio + adjust)
}

private const val DAY_MS = 24 * 60 * 60 * 1000L

/**
 * Where to inject and prick on the given day, as a string resource such as "Left-Upper". Rotates
 * daily so the same spot isn't used every day: left/right alternates each day, upper/lower every
 * two days.
 */
@StringRes
fun injectionSiteRes(timeMillis: Long): Int {
    val localMillis = timeMillis + TimeZone.getDefault().getOffset(timeMillis)
    val days = Math.floorDiv(localMillis, DAY_MS)
    val left = days % 2 == 0L
    val upper = Math.floorMod(days, 4L) <= 1
    return when {
        left && upper -> R.string.food_injection_left_upper
        left -> R.string.food_injection_left_lower
        upper -> R.string.food_injection_right_upper
        else -> R.string.food_injection_right_lower
    }
}
