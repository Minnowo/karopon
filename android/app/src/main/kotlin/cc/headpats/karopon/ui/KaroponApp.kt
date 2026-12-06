package cc.headpats.karopon.ui

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.DrawerValue
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalDrawerSheet
import androidx.compose.material3.ModalNavigationDrawer
import androidx.compose.material3.NavigationDrawerItem
import androidx.compose.material3.NavigationDrawerItemDefaults
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.rememberDrawerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.data.AppSettings
import cc.headpats.karopon.ui.home.HomeScreen
import cc.headpats.karopon.ui.settings.SettingsScreen
import cc.headpats.karopon.web.ServerWebView
import cc.headpats.karopon.web.bridge.JsBridges
import kotlinx.coroutines.launch

/**
 * App shell: the web UI full height, with a drawer that opens on a swipe in from the left edge,
 * and native screens drawn over it.
 */
@Composable
fun KaroponApp(
    url: String?,
    jsBridges: JsBridges,
    settings: AppSettings,
    onSaveSettings: (AppSettings) -> Unit,
) {
    val drawerState = rememberDrawerState(DrawerValue.Closed)
    val scope = rememberCoroutineScope()
    var showSettings by rememberSaveable { mutableStateOf(false) }
    var showNative by rememberSaveable { mutableStateOf(false) }

    BackHandler(enabled = drawerState.isOpen) {
        scope.launch { drawerState.close() }
    }

    Box(modifier = Modifier.fillMaxSize()) {
        // Swiping here only closes the drawer; it opens from the left edge (EdgeSwipeLayout), so
        // other horizontal swipes still reach the web UI.
        ModalNavigationDrawer(
            drawerState = drawerState,
            gesturesEnabled = drawerState.isOpen,
            drawerContent = {
                ModalDrawerSheet {
                    Text(
                        stringResource(R.string.app_name),
                        style = MaterialTheme.typography.titleLarge,
                        // Lines up with the item icons (12dp sheet inset + 16dp item padding).
                        modifier = Modifier.padding(horizontal = 28.dp, vertical = 16.dp),
                    )
                    NavigationDrawerItem(
                        label = { Text(stringResource(R.string.app_menu_native_preview)) },
                        icon = { Icon(Icons.Filled.Home, contentDescription = null) },
                        selected = false,
                        onClick = {
                            scope.launch { drawerState.close() }
                            showNative = true
                        },
                        modifier = Modifier.padding(NavigationDrawerItemDefaults.ItemPadding),
                    )
                    NavigationDrawerItem(
                        label = { Text(stringResource(R.string.app_menu_settings)) },
                        icon = { Icon(Icons.Filled.Settings, contentDescription = null) },
                        selected = false,
                        onClick = {
                            scope.launch { drawerState.close() }
                            showSettings = true
                        },
                        modifier = Modifier.padding(NavigationDrawerItemDefaults.ItemPadding),
                    )
                }
            },
        ) {
            Scaffold { padding ->
                ServerWebView(
                    url = url,
                    jsBridges = jsBridges,
                    refreshTriggerDp = settings.refreshTriggerDp,
                    // Whatever is drawn over the page gets Back first.
                    backEnabled = !drawerState.isOpen && !showSettings && !showNative,
                    onOpenMenu = { scope.launch { drawerState.open() } },
                    // Edge-to-edge leaves resizing for the keyboard to us, or it would cover focused inputs.
                    modifier = Modifier
                        .padding(padding)
                        .consumeWindowInsets(padding)
                        .imePadding()
                        .fillMaxSize(),
                )
            }
        }

        // Native screens are drawn over the webview rather than replacing it, so the page
        // isn't reloaded on return and keeps syncing reminders and theme colors meanwhile.
        AnimatedVisibility(
            visible = showNative,
            enter = slideInHorizontally { it / 4 } + fadeIn(),
            exit = slideOutHorizontally { it / 4 } + fadeOut(),
        ) {
            BackHandler(enabled = showNative) { showNative = false }
            HomeScreen(baseUrl = url, onBack = { showNative = false })
        }

        AnimatedVisibility(
            visible = showSettings,
            enter = slideInHorizontally { it / 4 } + fadeIn(),
            exit = slideOutHorizontally { it / 4 } + fadeOut(),
        ) {
            // Still composed while the exit animation runs.
            BackHandler(enabled = showSettings) { showSettings = false }
            SettingsScreen(
                settings = settings,
                onSave = {
                    onSaveSettings(it)
                    showSettings = false
                },
                onBack = { showSettings = false },
            )
        }
    }
}
