package cc.headpats.karopon.web

import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable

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
                Text("OK")
            }
        },
        dismissButton = if (dialog.isConfirm) {
            { TextButton(onClick = cancel) { Text("Cancel") } }
        } else {
            null
        },
    )
}
