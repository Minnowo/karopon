package cc.headpats.karopon.ui.components

import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import java.math.BigDecimal
import java.math.RoundingMode

/** Up to 4 decimals without trailing zeros; 0 shows as empty so the label reads as a hint. */
private fun formatInput(value: Double): String {
    if (value == 0.0) {
        return ""
    }
    return BigDecimal(value).setScale(4, RoundingMode.HALF_UP).stripTrailingZeros().toPlainString()
}

private fun parse(text: String): Double = text.toDoubleOrNull() ?: 0.0

/**
 * Text field for a non-negative decimal. Keeps its own text, so partial input like "1." or ""
 * survives, and follows [value] when it changes from outside (e.g. picking a food fills it).
 */
@Composable
fun DecimalField(
    value: Double,
    onValueChange: (Double) -> Unit,
    label: String,
    modifier: Modifier = Modifier,
    suffix: String? = null,
    supportingText: String? = null,
    isError: Boolean = false,
    enabled: Boolean = true,
    imeAction: ImeAction = ImeAction.Next,
) {
    var text by remember { mutableStateOf(formatInput(value)) }

    LaunchedEffect(value) {
        if (parse(text) != value) {
            text = formatInput(value)
        }
    }

    OutlinedTextField(
        value = text,
        onValueChange = { input ->
            // Some keyboards only offer a comma as the decimal separator.
            val cleaned = input.replace(',', '.').filter { it.isDigit() || it == '.' }
            if (cleaned.count { it == '.' } <= 1) {
                text = cleaned
                onValueChange(parse(cleaned))
            }
        },
        label = { Text(label) },
        suffix = suffix?.let { { Text(it) } },
        supportingText = supportingText?.let { { Text(it) } },
        isError = isError,
        enabled = enabled,
        singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal, imeAction = imeAction),
        modifier = modifier,
    )
}

/**
 * Text field for a non-negative whole number, like a count of reps or seconds. Empty reads as 0.
 * Keeps its own text like [DecimalField], so clearing it to type a new number works.
 */
@Composable
fun IntField(
    value: Int,
    onValueChange: (Int) -> Unit,
    label: String,
    modifier: Modifier = Modifier,
    suffix: String? = null,
    supportingText: String? = null,
    isError: Boolean = false,
    enabled: Boolean = true,
    imeAction: ImeAction = ImeAction.Next,
) {
    var text by remember { mutableStateOf(value.toString()) }

    LaunchedEffect(value) {
        if ((text.toIntOrNull() ?: 0) != value) {
            text = value.toString()
        }
    }

    OutlinedTextField(
        value = text,
        onValueChange = { input ->
            val digits = input.filter { it.isDigit() }.take(6)
            text = digits
            onValueChange(digits.toIntOrNull() ?: 0)
        },
        label = { Text(label) },
        suffix = suffix?.let { { Text(it) } },
        supportingText = supportingText?.let { { Text(it) } },
        isError = isError,
        enabled = enabled,
        singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number, imeAction = imeAction),
        modifier = modifier,
    )
}
