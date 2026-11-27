package cc.headpats.karopon.ui.theme

import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.enableEdgeToEdge
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.remember
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.luminance
import androidx.compose.ui.graphics.toArgb

/**
 * Material 3 theme built from the web UI's colors (see [webColorScheme]).
 * Also draws the activity edge-to-edge, with system bar icons that contrast with the theme's surface.
 */
@Composable
fun KaroponTheme(activity: ComponentActivity, webColors: Map<String, Color>, content: @Composable () -> Unit) {
    val colorScheme = remember(webColors) { webColorScheme(webColors) }
    val isLight = colorScheme.surface.luminance() > 0.5f

    // Runs as the composition applies, so the first frame is already edge-to-edge.
    DisposableEffect(activity, isLight) {
        val transparent = Color.Transparent.toArgb()
        val style = if (isLight) {
            SystemBarStyle.light(transparent, transparent)
        } else {
            SystemBarStyle.dark(transparent)
        }
        activity.enableEdgeToEdge(statusBarStyle = style, navigationBarStyle = style)
        onDispose {}
    }

    CompositionLocalProvider(LocalWebColors provides webColors) {
        MaterialTheme(colorScheme = colorScheme, content = content)
    }
}

/** The web UI's --color-c-* colors by role (e.g. "pink", "surface"); empty until the page has sent them. */
val LocalWebColors = staticCompositionLocalOf<Map<String, Color>> { emptyMap() }
