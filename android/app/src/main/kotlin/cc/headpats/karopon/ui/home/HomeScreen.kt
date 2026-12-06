package cc.headpats.karopon.ui.home

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.PrimaryScrollableTabRow
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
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
import cc.headpats.karopon.ui.activity.ActivityPage
import cc.headpats.karopon.ui.body.BodyMetricsScreen
import cc.headpats.karopon.ui.body.BodyPage
import cc.headpats.karopon.ui.food.FoodPage
import cc.headpats.karopon.ui.goals.GoalsPage
import cc.headpats.karopon.ui.components.MenuAction
import cc.headpats.karopon.ui.components.OverflowMenu
import cc.headpats.karopon.ui.stats.StatsPage
import cc.headpats.karopon.ui.tags.TagsScreen
import cc.headpats.karopon.ui.time.TimePage
import cc.headpats.karopon.ui.workout.ExercisesScreen
import cc.headpats.karopon.ui.workout.WorkoutRunnerScreen
import kotlinx.coroutines.launch

/** Top-level pages of the native client, in tab order. */
enum class HomePage(val titleRes: Int) {
    FOOD(R.string.home_tab_food),
    TIME(R.string.home_tab_time),
    GOALS(R.string.home_tab_goals),
    BODY(R.string.home_tab_body),
    STATS(R.string.home_tab_stats),
    ACTIVITY(R.string.home_tab_activity),
}

/** Screens opened over the tabs. */
private enum class Overlay { TAGS, BODY_METRICS, EXERCISES, WORKOUT_RUN }

/**
 * The native client's home: one tab per page, and swipe between neighbouring pages.
 * [baseUrl] is the server to talk to, null while the local one starts.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun HomeScreen(baseUrl: String?, onBack: () -> Unit) {
    val pages = HomePage.entries
    val pagerState = rememberPagerState { pages.size }
    val scope = rememberCoroutineScope()
    var overlay by rememberSaveable { mutableStateOf<Overlay?>(null) }

    Box(modifier = Modifier.fillMaxSize()) {
        Scaffold(
            topBar = {
                Column {
                    TopAppBar(
                        title = { Text(stringResource(R.string.app_name)) },
                        navigationIcon = {
                            IconButton(onClick = onBack) {
                                Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = stringResource(R.string.home_back_to_web))
                            }
                        },
                        actions = {
                            if (baseUrl != null) {
                                OverflowMenu(
                                    stringResource(R.string.home_more_options),
                                    listOf(
                                        MenuAction(stringResource(R.string.home_menu_tags)) { overlay = Overlay.TAGS },
                                        MenuAction(stringResource(R.string.home_menu_body_metrics)) { overlay = Overlay.BODY_METRICS },
                                        MenuAction(stringResource(R.string.home_menu_exercises)) { overlay = Overlay.EXERCISES },
                                    ),
                                )
                            }
                        },
                    )
                    // Follows the swipe target, so the indicator moves as soon as a swipe settles on a page.
                    PrimaryScrollableTabRow(selectedTabIndex = pagerState.targetPage, edgePadding = 16.dp) {
                        pages.forEachIndexed { index, page ->
                            Tab(
                                selected = index == pagerState.targetPage,
                                onClick = { scope.launch { pagerState.animateScrollToPage(index) } },
                                text = { Text(stringResource(page.titleRes)) },
                            )
                        }
                    }
                }
            },
        ) { padding ->
            HorizontalPager(
                state = pagerState,
                key = { pages[it] },
                modifier = Modifier
                    .padding(padding)
                    .consumeWindowInsets(padding)
                    .fillMaxSize(),
            ) { index ->
                when (pages[index]) {
                    HomePage.FOOD -> FoodPage(baseUrl)
                    HomePage.TIME -> TimePage(baseUrl)
                    HomePage.GOALS -> GoalsPage(baseUrl)
                    HomePage.BODY -> BodyPage(baseUrl, onManageMetrics = { overlay = Overlay.BODY_METRICS })
                    HomePage.STATS -> StatsPage(baseUrl)
                    HomePage.ACTIVITY -> ActivityPage(
                        baseUrl,
                        onOpenExercises = { overlay = Overlay.EXERCISES },
                        onOpenRunner = { overlay = Overlay.WORKOUT_RUN },
                    )
                }
            }
        }

        // Drawn over the tabs rather than replacing them, so the pager keeps its place.
        if (baseUrl != null) {
            Overlay.entries.forEach { screen ->
                AnimatedVisibility(
                    visible = overlay == screen,
                    enter = slideInHorizontally { it / 4 } + fadeIn(),
                    exit = slideOutHorizontally { it / 4 } + fadeOut(),
                ) {
                    BackHandler(enabled = overlay == screen) { overlay = null }
                    when (screen) {
                        Overlay.TAGS -> TagsScreen(baseUrl = baseUrl, onBack = { overlay = null })
                        Overlay.BODY_METRICS -> BodyMetricsScreen(baseUrl = baseUrl, onBack = { overlay = null })
                        Overlay.EXERCISES -> ExercisesScreen(baseUrl = baseUrl, onBack = { overlay = null })
                        Overlay.WORKOUT_RUN -> WorkoutRunnerScreen(baseUrl = baseUrl, onClose = { overlay = null })
                    }
                }
            }
        }
    }
}
