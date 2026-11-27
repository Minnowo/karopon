package cc.headpats.karopon.ui.goals

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.BodyMetric
import cc.headpats.karopon.model.Goal
import cc.headpats.karopon.model.GoalTargetColumn
import cc.headpats.karopon.model.StatsGroupBy
import cc.headpats.karopon.model.StatsQuery
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.TagColor
import cc.headpats.karopon.model.decodeGoalTags
import cc.headpats.karopon.model.statsRange
import java.time.ZoneId
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

private const val STALE_AFTER_MS = 30_000L
private const val MILLIS_PER_HOUR = 3_600_000.0

/** A goal's value for its current period. */
sealed interface GoalProgress {
    data object Loading : GoalProgress
    data class Loaded(val current: Double) : GoalProgress
    data class Failed(val error: Throwable) : GoalProgress
}

/**
 * Goals and their progress, plus what the goal editor picks from: body metrics for BODY_METRIC
 * goals, and tag namespaces and colors for TIME goals.
 */
class GoalsViewModel(private val api: ApiClient) : ViewModel() {

    /** Sorted by name. */
    var goals by mutableStateOf<List<Goal>>(emptyList())
        private set

    /** Keyed by goal id. */
    val progress = mutableStateMapOf<Long, GoalProgress>()

    var bodyMetrics by mutableStateOf<List<BodyMetric>>(emptyList())
        private set
    var namespaces by mutableStateOf<List<String>>(emptyList())
        private set
    private var tagColors by mutableStateOf<List<TagColor>>(emptyList())
    val colorMap: Map<String, String> get() = tagColors.associate { it.namespace to it.color }

    /** When the user's day starts, for the time left in a period. */
    var dayOffsetSeconds by mutableLongStateOf(0L)
        private set

    var loaded by mutableStateOf(false)
        private set
    var loadError by mutableStateOf<Throwable?>(null)
        private set
    var refreshing by mutableStateOf(false)
        private set

    private var lastLoaded = 0L
    private var loadJob: Job? = null

    init {
        refresh()
    }

    fun refresh() {
        if (loadJob?.isActive == true) {
            return
        }
        loadJob = viewModelScope.launch {
            refreshing = true
            try {
                coroutineScope {
                    val allGoals = async { api.getGoals() }
                    val metrics = async { api.getBodyMetrics() }
                    val ns = async { api.getNamespaces() }
                    val colors = async { api.getTagColors() }
                    val user = async { api.getUser() }
                    goals = sortGoals(allGoals.await())
                    bodyMetrics = metrics.await().sortedWith(compareBy(String.CASE_INSENSITIVE_ORDER) { it.name })
                    namespaces = ns.await().sorted()
                    tagColors = colors.await()
                    dayOffsetSeconds = user.await().dayTimeOffsetSeconds
                }
                loaded = true
                loadError = null
                lastLoaded = System.currentTimeMillis()
                progress.keys.retainAll(goals.map { it.id }.toSet())
                goals.forEach(::loadProgress)
            } catch (e: Exception) {
                loadError = e
            } finally {
                refreshing = false
            }
        }
    }

    fun refreshIfStale() {
        if (System.currentTimeMillis() - lastLoaded > STALE_AFTER_MS) {
            refresh()
        }
    }

    /** Keeps the last value on screen while it reloads, so a refresh doesn't flash "Loading". */
    private fun loadProgress(goal: Goal) {
        if (progress[goal.id] !is GoalProgress.Loaded) {
            progress[goal.id] = GoalProgress.Loading
        }
        viewModelScope.launch {
            progress[goal.id] = try {
                GoalProgress.Loaded(currentValue(goal))
            } catch (e: Exception) {
                GoalProgress.Failed(e)
            }
        }
    }

    /** The goal's aggregated value over its current period (the web's GetGoalCurrentValue). */
    private suspend fun currentValue(goal: Goal): Double {
        val (start, end) = goal.timeExpr.statsRange
        val q = StatsQuery(start, end, StatsGroupBy.ONE, goal.aggregation, ZoneId.systemDefault().id)
        return when (goal.targetCol) {
            GoalTargetColumn.BLOOD_SUGAR -> api.getEventLogStats(q).firstOrNull()?.bloodGlucose ?: 0.0
            GoalTargetColumn.BODY_METRIC ->
                if (goal.targetMetric.isEmpty()) 0.0 else api.getBodyLogStats(q, listOf(goal.targetMetric)).firstOrNull()?.value ?: 0.0
            GoalTargetColumn.TIME -> {
                val tags = decodeGoalTags(goal.targetMetric)
                if (tags.isEmpty()) 0.0 else api.getTimeStats(q, tags.map { it.toString() }).sumOf { it.durationMillis } / MILLIS_PER_HOUR
            }
            else -> {
                val point = api.getMacroStats(q).firstOrNull() ?: return 0.0
                when (goal.targetCol) {
                    GoalTargetColumn.CALORIES -> point.calorie
                    GoalTargetColumn.NET_CARBS -> point.netCarb
                    GoalTargetColumn.CARBS -> point.carb
                    GoalTargetColumn.FAT -> point.fat
                    GoalTargetColumn.FIBRE -> point.fibre
                    else -> point.protein
                }
            }
        }
    }

    suspend fun createGoal(goal: Goal) {
        val created = api.newGoal(goal.copy(id = 0))
        goals = sortGoals(goals + created)
        progress.remove(created.id)
        loadProgress(created)
    }

    suspend fun updateGoal(goal: Goal) {
        val saved = api.updateGoal(goal)
        goals = sortGoals(goals.map { if (it.id == saved.id) saved else it })
        // What it measures may have changed, so the old value doesn't apply.
        progress.remove(saved.id)
        loadProgress(saved)
    }

    suspend fun deleteGoal(goal: Goal) {
        api.deleteGoal(goal)
        goals = goals.filter { it.id != goal.id }
        progress.remove(goal.id)
    }

    fun addNamespace(namespace: String) {
        if (namespace !in namespaces) {
            namespaces = (namespaces + namespace).sorted()
        }
    }

    suspend fun searchTags(namespace: String, query: String): List<Tag> = api.searchTags(namespace, query)
}

private fun sortGoals(goals: List<Goal>) = goals.sortedWith(compareBy(String.CASE_INSENSITIVE_ORDER) { it.name })
