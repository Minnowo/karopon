package cc.headpats.karopon.ui.food

import cc.headpats.karopon.model.Food

private val metricUnits = setOf("g", "gram", "grams", "ml", "millilitre", "milliliter", "millilitres", "milliliters")

/**
 * Portion to show a library food at. Foods are stored per 1 unit, which for grams or
 * millilitres is too small to read, so those show per 100.
 */
fun displayPortion(unit: String): Double = if (unit.trim().lowercase() in metricUnits) 100.0 else 1.0

/** The same food with nutrition for [portion] instead of its current portion. */
fun Food.scaledTo(portion: Double): Food {
    val factor = if (this.portion == 0.0) 0.0 else portion / this.portion
    return copy(portion = portion, protein = protein * factor, carb = carb * factor, fibre = fibre * factor, fat = fat * factor)
}
