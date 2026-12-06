package cc.headpats.karopon.web

import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import cc.headpats.karopon.R

/** Material 3 dialog for a page's alert() or confirm(). [onDone] is called once the dialog is answered. */
@Composable
fun JsDialogHost(dialog: JsDialog, onDone: () -> Unit) {
    val cancel = {
        dialog.cancel()
        onDone()
    }

    AlertDialog(
        onDismissRequest = cancel,
        text = { Text(dialog.message) },
        confirmButton = {
            TextButton(
                onClick = {
                    dialog.confirm()
                    onDone()
                },
            ) {
                Text(stringResource(R.string.common_ok))
            }
        },
        dismissButton = if (dialog.isConfirm) {
            { TextButton(onClick = cancel) { Text(stringResource(R.string.common_cancel)) } }
        } else {
            null
        },
    )
}
