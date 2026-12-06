package cc.headpats.karopon.ui.components

import android.content.Context
import cc.headpats.karopon.R
import cc.headpats.karopon.api.ApiException
import java.io.IOException

/** A message for the user about a failed request. */
fun errorText(context: Context, e: Throwable): String = when {
    e is ApiException && e.isUnauthorized -> context.getString(R.string.component_error_not_signed_in)
    e is ApiException -> e.message ?: context.getString(R.string.component_error_server_rejected, e.status)
    e is IOException -> context.getString(R.string.component_error_unreachable)
    else -> e.message ?: e.toString()
}
