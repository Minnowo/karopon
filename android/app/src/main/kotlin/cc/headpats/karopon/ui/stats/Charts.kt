package cc.headpats.karopon.ui.stats

import android.content.Context
import android.text.format.DateFormat
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextMeasurer
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.drawText
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.ChartData
import cc.headpats.karopon.model.StatsGroupBy
import cc.headpats.karopon.model.seriesName
import cc.headpats.karopon.ui.components.resolveTagColor
import cc.headpats.karopon.ui.theme.LocalWebColors
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale
import kotlin.math.abs
import kotlin.math.atan2
import kotlin.math.ceil
import kotlin.math.max

// Dashboard charts drawn on a Canvas, ported from the web's SVG graphs
// (src/ui/src/pages/statspage/graph_*.tsx). The drawing is hidden from screen readers in
// favour of a summary, and the Table style reads every value.

private val CHART_HEIGHT = 240.dp
private val PAD = 32.dp
private const val BAR_FILL_RATIO = 0.8f
// Below this much room per label, labels are thinned out instead of overlapping.
private val MIN_LABEL_SPACE = 56.dp
private val MIN_VALUE_SPACE = 30.dp

/** The key the web uses for the table's Sum row in hidden labels. */
const val SUM_ROW_KEY = "\${SUM}"

/** How chart values are written. */
fun interface ValueFormat {
    fun format(v: Double): String
}

fun withUnit(value: String, unit: String) = if (unit.isEmpty()) value else "$value $unit"

/** The unit every one of [cols] shares, or "" when they differ. */
fun commonUnit(data: ChartData, cols: List<Int>): String {
    val unit = cols.firstOrNull()?.let { data.units.getOrNull(it) }.orEmpty()
    return if (cols.all { data.units.getOrNull(it).orEmpty() == unit }) unit else ""
}

private val TIME = DateTimeFormatter.ofPattern("HH:mm")
private val TIME_SECONDS = DateTimeFormatter.ofPattern("HH:mm:ss")
// Day and month labels use the language's own order and month names, not a fixed English one.
private val DAY = localizedPattern("MMMdd")
private val MONTH = localizedPattern("MMMyyyy")
private val YEAR = DateTimeFormatter.ofPattern("yyyy")

/** A bucket's label: "14:05", "Oct 06", "Oct 06 - Oct 13", "Oct 2026" (the web's FormatXLabel). */
fun xLabel(context: Context, x: Long, groupBy: StatsGroupBy): String {
    val t = Instant.ofEpochMilli(x).atZone(ZoneId.systemDefault())
    return when (groupBy) {
        StatsGroupBy.ONE -> context.getString(R.string.chart_all)
        StatsGroupBy.SECOND -> t.format(TIME_SECONDS)
        StatsGroupBy.MINUTE, StatsGroupBy.HOUR -> t.format(TIME)
        StatsGroupBy.DAY -> t.format(DAY)
        StatsGroupBy.WEEK -> context.getString(R.string.chart_week_range, t.format(DAY), t.plusDays(7).format(DAY))
        StatsGroupBy.MONTH -> t.format(MONTH)
        StatsGroupBy.YEAR -> t.format(YEAR)
    }
}

/** A series color from the web theme, with fallbacks for while the theme hasn't arrived. */
@Composable
fun seriesColors(data: ChartData): List<Color> {
    val web = LocalWebColors.current
    val fallback = listOf(
        MaterialTheme.colorScheme.primary,
        MaterialTheme.colorScheme.tertiary,
        MaterialTheme.colorScheme.secondary,
        MaterialTheme.colorScheme.error,
    )
    return data.colors.mapIndexed { i, role -> resolveTagColor("--color-c-$role", web) ?: fallback[i % fallback.size] }
}

/** Options from the card that change how values are drawn. */
data class ChartOptions(val hideZeroValues: Boolean, val hideValueLabels: Boolean, val showYAxis: Boolean)

/** Every [step]th index, so labels that need [labelSpace] each fit in [available] for [count] items. */
private fun labelStep(count: Int, available: Float, labelSpace: Float): Int =
    if (count <= 1) 1 else max(1, ceil(labelSpace / (available / count)).toInt())

private fun DrawScope.text(
    measurer: TextMeasurer,
    text: String,
    style: TextStyle,
    at: Offset,
    alignX: Float,
    alignY: Float = 1f,
) {
    val layout = measurer.measure(text, style)
    val x = (at.x - layout.size.width * alignX).coerceIn(0f, max(0f, size.width - layout.size.width))
    drawText(layout, topLeft = Offset(x, at.y - layout.size.height * alignY))
}

private fun DrawScope.yAxis(measurer: TextMeasurer, style: TextStyle, color: Color, maxVal: Double, pad: Float, fmt: ValueFormat, unit: String) {
    val top = pad
    val bottom = size.height - pad
    drawLine(color.copy(alpha = 0.4f), Offset(pad, top), Offset(pad, bottom))
    if (unit.isNotEmpty()) {
        text(measurer, unit, style, Offset(pad, top - 4f), alignX = 0.5f)
    }
    for (i in 0..4) {
        val value = maxVal * i / 4
        val y = bottom - (value / maxVal).toFloat() * (bottom - top)
        drawLine(color.copy(alpha = 0.4f), Offset(pad - 8f, y), Offset(pad, y))
        text(measurer, fmt.format(value), style, Offset(pad - 10f, y), alignX = 1f, alignY = 0.5f)
    }
}

/** What a tapped point or bar shows under the chart. */
@Composable
private fun Details(data: ChartData, cols: List<Int>, index: Int, groupBy: StatsGroupBy, fmt: ValueFormat, withTotal: Boolean) {
    val context = LocalContext.current
    val row = data.rows[index]
    val colors = seriesColors(data)
    val total = cols.sumOf { row.y[it] }
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(top = 8.dp)
            .background(MaterialTheme.colorScheme.surfaceContainerHigh, MaterialTheme.shapes.small)
            .padding(12.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        Text(xLabel(context, row.x, groupBy), style = MaterialTheme.typography.labelLarge)
        cols.filter { !withTotal || row.y[it] > 0 }.forEach { k ->
            Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.semantics(mergeDescendants = true) {}) {
                Box(Modifier.size(10.dp).background(colors[k], CircleShape))
                val pct = if (withTotal && total > 0) " (${String.format(Locale.getDefault(), "%.1f", row.y[k] / total * 100)}%)" else ""
                Text(
                    stringResource(
                        R.string.chart_series_value,
                        seriesName(context, data.labels[k]),
                        withUnit(fmt.format(row.y[k]), data.units.getOrNull(k).orEmpty()),
                        pct,
                    ),
                    style = MaterialTheme.typography.bodyMedium,
                    modifier = Modifier.padding(start = 8.dp),
                )
            }
        }
        if (withTotal) {
            Text(
                stringResource(R.string.chart_total, withUnit(fmt.format(total), commonUnit(data, cols))),
                style = MaterialTheme.typography.bodyMedium,
                fontWeight = FontWeight.Bold,
            )
        }
    }
}

/** One line per series (the web's MultiLineGraph2). Tap near a point for its values. */
@Composable
fun LineChart(data: ChartData, cols: List<Int>, groupBy: StatsGroupBy, fmt: ValueFormat, options: ChartOptions, summary: String) {
    val measurer = rememberTextMeasurer()
    val context = LocalContext.current
    val colors = seriesColors(data)
    val axisColor = MaterialTheme.colorScheme.onSurfaceVariant
    val small = MaterialTheme.typography.labelSmall.copy(color = axisColor)
    var selected by remember(data) { mutableStateOf<Int?>(null) }
    val n = data.rows.size
    val maxVal = data.rows.maxOfOrNull { row -> cols.maxOfOrNull { row.y[it] } ?: 0.0 }?.takeIf { it > 0 } ?: 1.0
    val unit = commonUnit(data, cols)

    fun xAt(i: Int, width: Float, pad: Float) = if (n <= 1) width / 2 else pad + i.toFloat() / (n - 1) * (width - pad * 2)

    Canvas(
        modifier = Modifier
            .fillMaxWidth()
            .height(CHART_HEIGHT)
            .background(MaterialTheme.colorScheme.surfaceContainerLow, MaterialTheme.shapes.small)
            .semantics { contentDescription = summary }
            .pointerInput(data, cols) {
                detectTapGestures { tap ->
                    val pad = PAD.toPx()
                    val nearest = (0 until n).minByOrNull { abs(xAt(it, size.width.toFloat(), pad) - tap.x) }
                    selected = if (nearest == selected) null else nearest
                }
            },
    ) {
        val pad = PAD.toPx()
        val bottom = size.height - pad
        fun yAt(v: Double) = bottom - (v / maxVal).toFloat() * (bottom - pad)

        if (options.showYAxis) {
            yAxis(measurer, small, axisColor, maxVal, pad, fmt, unit)
        }
        selected?.let { i ->
            val x = xAt(i, size.width, pad)
            drawLine(axisColor.copy(alpha = 0.5f), Offset(x, pad), Offset(x, bottom), strokeWidth = 2f)
        }
        val valueStep = labelStep(n, size.width - pad * 2, MIN_VALUE_SPACE.toPx())
        for (k in cols) {
            val path = Path()
            for (i in 0 until n) {
                val p = Offset(xAt(i, size.width, pad), yAt(data.rows[i].y[k]))
                if (i == 0) path.moveTo(p.x, p.y) else path.lineTo(p.x, p.y)
            }
            drawPath(path, colors[k], style = Stroke(width = 2.dp.toPx()))
            for (i in 0 until n) {
                val v = data.rows[i].y[k]
                val p = Offset(xAt(i, size.width, pad), yAt(v))
                drawCircle(colors[k], radius = if (i == selected) 6.dp.toPx() else 4.dp.toPx(), center = p)
                val show = !options.hideValueLabels && !(options.hideZeroValues && v == 0.0) && i % valueStep == 0
                if (show) {
                    text(measurer, fmt.format(v), small.copy(color = colors[k]), Offset(p.x + 4f, p.y - 6f), alignX = 0f)
                }
            }
        }
        val step = labelStep(n, size.width - pad * 2, MIN_LABEL_SPACE.toPx())
        for (i in 0 until n step step) {
            text(measurer, xLabel(context, data.rows[i].x, groupBy), small, Offset(xAt(i, size.width, pad), size.height - 4f), alignX = 0.5f)
        }
    }
    selected?.let { Details(data, cols, it, groupBy, fmt, withTotal = false) }
}

/** Series stacked per bucket, with the total on top (the web's StackedBarGraph2). Tap a bar for its values. */
@Composable
fun StackedBarChart(data: ChartData, cols: List<Int>, groupBy: StatsGroupBy, fmt: ValueFormat, options: ChartOptions, summary: String) {
    val measurer = rememberTextMeasurer()
    val context = LocalContext.current
    val colors = seriesColors(data)
    val axisColor = MaterialTheme.colorScheme.onSurfaceVariant
    val small = MaterialTheme.typography.labelSmall.copy(color = axisColor)
    var selected by remember(data) { mutableStateOf<Int?>(null) }
    val n = data.rows.size
    val totals = data.rows.map { row -> cols.sumOf { row.y[it].coerceAtLeast(0.0) } }
    val maxTotal = totals.maxOrNull()?.takeIf { it > 0 } ?: 1.0
    val unit = commonUnit(data, cols)

    Canvas(
        modifier = Modifier
            .fillMaxWidth()
            .height(CHART_HEIGHT)
            .background(MaterialTheme.colorScheme.surfaceContainerLow, MaterialTheme.shapes.small)
            .semantics { contentDescription = summary }
            .pointerInput(data, cols) {
                detectTapGestures { tap ->
                    val pad = PAD.toPx()
                    val slot = (size.width - pad * 2) / n
                    val i = ((tap.x - pad) / slot).toInt()
                    if (i in 0 until n) {
                        selected = if (i == selected) null else i
                    }
                }
            },
    ) {
        val pad = PAD.toPx()
        val bottom = size.height - pad
        val inner = bottom - pad
        val slot = (size.width - pad * 2) / n
        val barW = slot * BAR_FILL_RATIO

        if (options.showYAxis) {
            yAxis(measurer, small, axisColor, maxTotal, pad, fmt, unit)
        }
        val valueStep = labelStep(n, size.width - pad * 2, MIN_VALUE_SPACE.toPx())
        data.rows.forEachIndexed { i, row ->
            val barX = pad + i * slot + slot * (1 - BAR_FILL_RATIO) / 2
            if (i == selected) {
                drawRect(axisColor.copy(alpha = 0.12f), Offset(pad + i * slot, pad), Size(slot, inner))
            }
            var cumulative = 0.0
            for (k in cols) {
                val v = row.y[k]
                if (v <= 0) {
                    continue
                }
                val top = bottom - ((cumulative + v) / maxTotal).toFloat() * inner
                val h = (v / maxTotal).toFloat() * inner
                drawRect(colors[k], Offset(barX, top), Size(barW, h))
                cumulative += v
            }
            val show = !options.hideValueLabels && !(options.hideZeroValues && cumulative == 0.0) && i % valueStep == 0
            if (show) {
                val top = bottom - (cumulative / maxTotal).toFloat() * inner
                text(measurer, fmt.format(cumulative), small, Offset(barX + barW / 2, top - 4f), alignX = 0.5f)
            }
        }
        val step = labelStep(n, size.width - pad * 2, MIN_LABEL_SPACE.toPx())
        for (i in 0 until n step step) {
            text(measurer, xLabel(context, data.rows[i].x, groupBy), small, Offset(pad + i * slot + slot / 2, size.height - 4f), alignX = 0.5f)
        }
    }
    selected?.let { Details(data, cols, it, groupBy, fmt, withTotal = true) }
}

/** Each series' total over the range as a slice (the web's PieChart). The legend under it gives every value. */
@Composable
fun PieChart(data: ChartData, cols: List<Int>, fmt: ValueFormat, summary: String) {
    val context = LocalContext.current
    val colors = seriesColors(data)
    val gap = MaterialTheme.colorScheme.surfaceContainerLow
    val totals = cols.map { k -> k to data.rows.sumOf { it.y[k] } }.filter { it.second > 0 }
    val total = totals.sumOf { it.second }
    var selected by remember(data) { mutableStateOf<Int?>(null) }

    Column(horizontalAlignment = Alignment.CenterHorizontally, modifier = Modifier.fillMaxWidth()) {
        Canvas(
            modifier = Modifier
                .size(220.dp)
                .semantics { contentDescription = summary }
                .pointerInput(data, cols) {
                    detectTapGestures { tap ->
                        val c = Offset(size.width / 2f, size.height / 2f)
                        // Angle from 12 o'clock, clockwise, in [0, 360).
                        val deg = (Math.toDegrees(atan2((tap.y - c.y).toDouble(), (tap.x - c.x).toDouble())) + 90 + 360) % 360
                        var start = 0.0
                        selected = totals.firstOrNull { (_, v) ->
                            val sweep = v / total * 360
                            (deg >= start && deg < start + sweep).also { start += sweep }
                        }?.first?.takeIf { it != selected }
                    }
                },
        ) {
            var start = -90f
            for ((k, v) in totals) {
                val sweep = (v / total * 360).toFloat()
                val inset = if (k == selected) 0f else 6.dp.toPx()
                drawArc(colors[k], start, sweep, useCenter = true, topLeft = Offset(inset, inset), size = Size(size.width - inset * 2, size.height - inset * 2))
                drawArc(gap, start, sweep, useCenter = true, topLeft = Offset(inset, inset), size = Size(size.width - inset * 2, size.height - inset * 2), style = Stroke(2.dp.toPx()))
                start += sweep
            }
        }
        Column(modifier = Modifier.fillMaxWidth().padding(top = 12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            for ((k, v) in totals) {
                Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.semantics(mergeDescendants = true) {}) {
                    Box(Modifier.size(12.dp).background(colors[k], CircleShape))
                    Text(
                        stringResource(
                            R.string.chart_pie_legend,
                            seriesName(context, data.labels[k]),
                            String.format(Locale.getDefault(), "%.1f", v / total * 100),
                            withUnit(fmt.format(v), data.units.getOrNull(k).orEmpty()),
                        ),
                        style = MaterialTheme.typography.bodyMedium,
                        fontWeight = if (k == selected) FontWeight.Bold else null,
                        modifier = Modifier.padding(start = 8.dp),
                    )
                }
            }
        }
    }
}

private val CELL_HEIGHT = 40.dp

@Composable
private fun Cell(text: String, width: Dp? = null, bold: Boolean = false, color: Color = Color.Unspecified, align: TextAlign = TextAlign.End) {
    Box(
        contentAlignment = if (align == TextAlign.Start) Alignment.CenterStart else Alignment.CenterEnd,
        modifier = Modifier
            .height(CELL_HEIGHT)
            .then(if (width != null) Modifier.width(width) else Modifier.widthIn(min = 56.dp))
            .padding(horizontal = 8.dp),
    ) {
        Text(text, style = MaterialTheme.typography.bodyMedium, fontWeight = if (bold) FontWeight.Bold else null, color = color, textAlign = align, maxLines = 1)
    }
}

/**
 * Every value, a row per series and a column per bucket, plus a Sum row (the web's TableGraph2).
 * The series column stays put while the values scroll sideways.
 */
@Composable
fun ChartTable(data: ChartData, cols: List<Int>, groupBy: StatsGroupBy, fmt: ValueFormat, options: ChartOptions, showSum: Boolean) {
    val context = LocalContext.current
    val colors = seriesColors(data)
    fun cell(v: Double) = if (options.hideValueLabels || (options.hideZeroValues && v == 0.0)) "-" else fmt.format(v)
    fun name(k: Int) = seriesName(context, data.labels[k]).let { n -> data.units.getOrNull(k).orEmpty().let { if (it.isEmpty()) n else "$n ($it)" } }
    val sumUnit = commonUnit(data, cols)

    Row(modifier = Modifier.fillMaxWidth().background(MaterialTheme.colorScheme.surfaceContainerLow, MaterialTheme.shapes.small)) {
        // The values columns say their series, so this one is only for sight.
        Column(modifier = Modifier.clearAndSetSemantics {}) {
            Cell("", width = 128.dp, align = TextAlign.Start)
            if (showSum) {
                val sumLabel = if (sumUnit.isEmpty()) {
                    stringResource(R.string.chart_sum)
                } else {
                    stringResource(R.string.chart_sum_unit, sumUnit)
                }
                Cell(sumLabel, width = 128.dp, bold = true, align = TextAlign.Start)
            }
            cols.forEach { Cell(name(it), width = 128.dp, color = colors[it], align = TextAlign.Start) }
        }
        Row(modifier = Modifier.horizontalScroll(rememberScrollState())) {
            data.rows.forEach { row ->
                // Read as one line per bucket, so each value comes with its series.
                val spoken = buildList {
                    add(xLabel(context, row.x, groupBy))
                    if (showSum) add(context.getString(R.string.chart_spoken_sum, withUnit(cell(cols.sumOf { row.y[it] }), sumUnit)))
                    cols.forEach {
                        add(
                            context.getString(
                                R.string.chart_spoken_series,
                                seriesName(context, data.labels[it]),
                                withUnit(cell(row.y[it]), data.units.getOrNull(it).orEmpty()),
                            ),
                        )
                    }
                }.joinToString(", ")
                Column(horizontalAlignment = Alignment.End, modifier = Modifier.clearAndSetSemantics { contentDescription = spoken }) {
                    Cell(xLabel(context, row.x, groupBy), bold = true)
                    if (showSum) {
                        Cell(cell(cols.sumOf { row.y[it] }), bold = true)
                    }
                    cols.forEach { Cell(cell(row.y[it])) }
                }
            }
        }
    }
}

private fun localizedPattern(skeleton: String): DateTimeFormatter =
    DateTimeFormatter.ofPattern(DateFormat.getBestDateTimePattern(Locale.getDefault(), skeleton))
