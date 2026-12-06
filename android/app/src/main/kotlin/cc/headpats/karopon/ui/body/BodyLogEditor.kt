package cc.headpats.karopon.ui.body

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.BodyLog
import cc.headpats.karopon.model.BodyMetric
import cc.headpats.karopon.ui.components.DateTimeFields
import cc.headpats.karopon.ui.components.DecimalField
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.errorText
import java.math.BigDecimal
import java.math.RoundingMode
import kotlinx.coroutines.launch

/** A measurement with up to 3 decimals, as the web enters them: 78.25 -> "78.25", 80.0 -> "80". */
fun formatMeasurement(value: Double): String =
    BigDecimal(value).setScale(3, RoundingMode.HALF_UP).stripTrailingZeros().toPlainString()

/** "78.2 kg", or just the number for a metric without a unit. */
fun formatMeasurement(value: Double, metric: BodyMetric): String =
    if (metric.unit.isEmpty()) formatMeasurement(value) else "${formatMeasurement(value)} ${metric.unit}"

/**
 * Creates or edits a body log (the web's AddBodyPanel): one field per metric, and the time.
 * A blank field records nothing for that metric, as on the web.
 */
@Composable
fun BodyLogEditorDialog(
    title: String,
    actionLabel: String,
    initial: BodyLog,
    metrics: List<BodyMetric>,
    onSave: suspend (BodyLog) -> Unit,
    onDismiss: () -> Unit,
) {
    val context = LocalContext.current
    var userTime by remember { mutableStateOf(initial.userTime) }
    // Only metrics that still exist, so a copy of an old log doesn't send deleted ones.
    val values = remember {
        mutableStateMapOf<Long, Double>().apply { metrics.forEach { m -> initial.values[m.id]?.let { put(m.id, it) } } }
    }
    var attempted by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()

    val recorded = values.filterValues { it != 0.0 }
    val empty = attempted && recorded.isEmpty()

    FullScreenDialog(
        title = title,
        actionLabel = actionLabel,
        busy = saving,
        onDismiss = onDismiss,
        onAction = {
            attempted = true
            error = null
            if (recorded.isEmpty()) {
                return@FullScreenDialog
            }
            scope.launch {
                saving = true
                try {
                    onSave(initial.copy(userTime = userTime, values = recorded))
                    onDismiss()
                } catch (e: Exception) {
                    error = errorText(context, e)
                } finally {
                    saving = false
                }
            }
        },
    ) { padding ->
        Column(
            modifier = Modifier
                .padding(padding)
                .consumeWindowInsets(padding)
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            (error ?: if (empty) stringResource(R.string.body_enter_measurement) else null)?.let {
                Text(it, color = MaterialTheme.colorScheme.error, modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
            }
            DateTimeFields(millis = userTime, onChange = { userTime = it }, label = stringResource(R.string.body_measured))
            metrics.forEachIndexed { index, metric ->
                DecimalField(
                    value = values[metric.id] ?: 0.0,
                    onValueChange = { values[metric.id] = it },
                    label = metric.name,
                    suffix = metric.unit.ifEmpty { null },
                    isError = empty,
                    imeAction = if (index == metrics.lastIndex) ImeAction.Done else ImeAction.Next,
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        }
    }
}
