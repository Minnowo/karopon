package cc.headpats.karopon.ui.settings

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Slider
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.data.AppSettings
import cc.headpats.karopon.data.ServerMode
import cc.headpats.karopon.data.normalizeRemoteUrl
import cc.headpats.karopon.ui.components.SectionHeader
import kotlin.math.roundToInt

private const val MAX_REFRESH_TRIGGER_DP = 400
private const val REFRESH_TRIGGER_STEP_DP = 20

// MD3 list items carry their own 16dp side padding; other content lines up with them.
private val ContentPadding = 16.dp

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SettingsScreen(settings: AppSettings, onSave: (AppSettings) -> Unit, onBack: () -> Unit) {
    var mode by remember { mutableStateOf(settings.serverMode) }
    var remoteUrl by remember { mutableStateOf(settings.remoteUrl) }
    var refreshTriggerDp by remember { mutableIntStateOf(settings.refreshTriggerDp) }
    val normalizedUrl = normalizeRemoteUrl(remoteUrl)
    val urlError = mode == ServerMode.REMOTE && normalizedUrl == null

    // Tints the app bar once content scrolls under it.
    val scrollBehavior = TopAppBarDefaults.pinnedScrollBehavior()

    Scaffold(
        modifier = Modifier.nestedScroll(scrollBehavior.nestedScrollConnection),
        topBar = {
            TopAppBar(
                title = { Text("Settings") },
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Back")
                    }
                },
                scrollBehavior = scrollBehavior,
            )
        },
    ) { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
                .consumeWindowInsets(padding)
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(bottom = ContentPadding),
        ) {
            SectionHeader("Server")

            Column(modifier = Modifier.selectableGroup()) {
                ServerModeOption(
                    title = "Local",
                    description = "Run the server on this device",
                    selected = mode == ServerMode.LOCAL,
                    onClick = { mode = ServerMode.LOCAL },
                )
                ServerModeOption(
                    title = "Remote",
                    description = "Connect to a server at the URL below",
                    selected = mode == ServerMode.REMOTE,
                    onClick = { mode = ServerMode.REMOTE },
                )
            }

            OutlinedTextField(
                value = remoteUrl,
                onValueChange = { remoteUrl = it },
                label = { Text("Remote URL") },
                placeholder = { Text("https://example.com") },
                supportingText = { Text("Must be an https:// URL") },
                singleLine = true,
                enabled = mode == ServerMode.REMOTE,
                isError = urlError,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = ContentPadding),
            )

            SectionHeader("Pull to refresh")

            val refreshTriggerText = if (refreshTriggerDp == 0) "Off" else "Pull distance: $refreshTriggerDp dp"
            Text(
                refreshTriggerText,
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(horizontal = ContentPadding),
            )
            Slider(
                value = refreshTriggerDp.toFloat(),
                onValueChange = { refreshTriggerDp = it.roundToInt() },
                valueRange = 0f..MAX_REFRESH_TRIGGER_DP.toFloat(),
                steps = MAX_REFRESH_TRIGGER_DP / REFRESH_TRIGGER_STEP_DP - 1,
                modifier = Modifier
                    .padding(horizontal = ContentPadding)
                    .semantics {
                        contentDescription = "Pull to refresh distance"
                        stateDescription = refreshTriggerText
                    },
            )

            Button(
                onClick = { onSave(AppSettings(mode, normalizedUrl ?: remoteUrl.trim(), refreshTriggerDp)) },
                enabled = !urlError,
                modifier = Modifier
                    .align(Alignment.End)
                    .padding(horizontal = ContentPadding, vertical = 8.dp),
            ) {
                Text("Save")
            }
        }
    }
}

@Composable
private fun ServerModeOption(title: String, description: String, selected: Boolean, onClick: () -> Unit) {
    ListItem(
        headlineContent = { Text(title) },
        supportingContent = { Text(description) },
        // The whole row is the radio button; the RadioButton itself is just the indicator.
        leadingContent = { RadioButton(selected = selected, onClick = null) },
        modifier = Modifier.selectable(selected = selected, onClick = onClick, role = Role.RadioButton),
    )
}
