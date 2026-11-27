package cc.headpats.karopon.ui.components

import cc.headpats.karopon.api.ApiException
import java.io.IOException

/** A message for the user about a failed request. */
fun errorText(e: Throwable): String = when {
    e is ApiException && e.isUnauthorized -> "Not signed in. Sign in through the web app, then try again."
    e is ApiException -> e.message ?: "The server rejected the request (${e.status})"
    e is IOException -> "Can't reach the server"
    else -> e.message ?: e.toString()
}
