package cc.headpats.karopon.ui.components

import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material3.Icon
import androidx.compose.material3.InputChip
import androidx.compose.material3.InputChipDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.luminance
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.ui.theme.LocalWebColors

private const val THEME_VAR_PREFIX = "--color-c-"

// The web's default tag color when its namespace has none.
private const val DEFAULT_TAG_COLOR = "--color-c-pink"

/**
 * Resolves a tag color setting ("#rgb", "#rrggbb" or "--color-c-<role>") to a color, using the
 * web theme's colors for variables. Null if it can't be resolved.
 */
fun resolveTagColor(value: String?, webColors: Map<String, Color>): Color? {
    val v = value?.trim().orEmpty()
    return when {
        v.startsWith(THEME_VAR_PREFIX) -> webColors[v.removePrefix(THEME_VAR_PREFIX)]
        v.startsWith("#") -> parseHex(v)
        else -> null
    }
}

private fun parseHex(hex: String): Color? {
    val digits = hex.removePrefix("#")
    val full = when (digits.length) {
        3 -> digits.map { "$it$it" }.joinToString("")
        6 -> digits
        else -> return null
    }
    return full.toLongOrNull(16)?.let { Color(0xFF000000 or it) }
}

/** Chip background for a namespace, falling back like the web: its color, then pink, then the theme's tertiary. */
@Composable
fun tagColor(namespace: String, colors: Map<String, String>): Color {
    val web = LocalWebColors.current
    return resolveTagColor(colors[namespace], web)
        ?: resolveTagColor(DEFAULT_TAG_COLOR, web)
        ?: MaterialTheme.colorScheme.tertiaryContainer
}

/** Black or white, whichever reads better on [background]. */
fun contentColorOn(background: Color) = if (background.luminance() > 0.4f) Color.Black else Color.White

/** A tag shown as a colored label. [colors] maps namespace to color setting. */
@Composable
fun TagChip(tag: Tag, colors: Map<String, String>, modifier: Modifier = Modifier) {
    val bg = tagColor(tag.namespace, colors)
    Surface(color = bg, contentColor = contentColorOn(bg), shape = MaterialTheme.shapes.small, modifier = modifier) {
        Text(tag.toString(), style = MaterialTheme.typography.labelLarge, modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp))
    }
}

/** A tag in an editable list, with a remove button. */
@Composable
fun RemovableTagChip(tag: Tag, colors: Map<String, String>, onRemove: () -> Unit) {
    val bg = tagColor(tag.namespace, colors)
    val fg = contentColorOn(bg)
    val removeLabel = stringResource(R.string.component_tag_remove)
    InputChip(
        selected = false,
        onClick = onRemove,
        label = { Text(tag.toString()) },
        trailingIcon = { Icon(Icons.Filled.Close, contentDescription = null, modifier = Modifier.size(18.dp)) },
        colors = InputChipDefaults.inputChipColors(containerColor = bg, labelColor = fg, trailingIconColor = fg),
        border = null,
        // Tapping removes it; say so instead of the generic "activate".
        modifier = Modifier.semantics {
            onClick(label = removeLabel) {
                onRemove()
                true
            }
        },
    )
}
