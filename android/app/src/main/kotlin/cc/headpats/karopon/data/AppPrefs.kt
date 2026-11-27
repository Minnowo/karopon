package cc.headpats.karopon.data

import android.content.Context
import android.content.SharedPreferences
import java.util.UUID

private const val PREFS_NAME = "karopon"
private const val SESSION_SECRET_KEY = "session_secret"
private const val THEME_COLORS_KEY = "theme_colors"

fun Context.appPrefs(): SharedPreferences = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)

/** Secret the local Go server signs sessions with, generated on first use. */
fun sessionSecret(context: Context): String {
    val prefs = context.appPrefs()
    prefs.getString(SESSION_SECRET_KEY, null)?.let { return it }

    val secret = UUID.randomUUID().toString() + UUID.randomUUID().toString()
    prefs.edit().putString(SESSION_SECRET_KEY, secret).apply()
    return secret
}

// Saved so the app opens in the last theme before the page has loaded.
fun loadThemeColorsJson(context: Context): String = context.appPrefs().getString(THEME_COLORS_KEY, null) ?: ""

fun saveThemeColorsJson(context: Context, json: String) {
    context.appPrefs().edit().putString(THEME_COLORS_KEY, json).apply()
}
