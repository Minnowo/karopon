package cc.headpats.karopon.ui.food

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.DataSource
import cc.headpats.karopon.model.Event
import cc.headpats.karopon.model.EventLog
import cc.headpats.karopon.model.Food
import cc.headpats.karopon.model.UserSettings
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

private const val STALE_AFTER_MS = 30_000L

/** The Food page's data: the user's settings, food library, events and logged events. */
class FoodViewModel(private val api: ApiClient) : ViewModel() {

    var user by mutableStateOf<UserSettings?>(null)
        private set
    var foods by mutableStateOf<List<Food>>(emptyList())
        private set
    var events by mutableStateOf<List<Event>>(emptyList())
        private set

    /** Newest first. */
    var eventLogs by mutableStateOf<List<EventLog>>(emptyList())
        private set
    var dataSources by mutableStateOf<List<DataSource>>(emptyList())
        private set

    /** Why the last load failed, cleared by the next successful one. */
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
                load()
                loadError = null
                lastLoaded = System.currentTimeMillis()
            } catch (e: Exception) {
                loadError = e
            } finally {
                refreshing = false
            }
        }
    }

    /** Reloads if the data may be out of date, e.g. after changes made in the web UI. */
    fun refreshIfStale() {
        if (System.currentTimeMillis() - lastLoaded > STALE_AFTER_MS) {
            refresh()
        }
    }

    private suspend fun load() = coroutineScope {
        val me = api.getUser()
        val foodsAsync = async { api.getFoods() }
        val eventsAsync = async { api.getEvents() }
        val logsAsync = async { api.getEventLogs(me.eventHistoryFetchLimit) }
        // Optional: without it the food editor just has no database search.
        val sourcesAsync = async { runCatching { api.getDataSources() }.getOrDefault(emptyList()) }

        foods = foodsAsync.await().sortedBy { it.name.lowercase() }
        events = eventsAsync.await()
        eventLogs = logsAsync.await().sortedByDescending { it.userTime }
        dataSources = sourcesAsync.await()
        user = me
    }

    /** Creates the food, or updates it when it has an id. Throws if the server rejects it. */
    suspend fun saveFood(food: Food) {
        val saved = if (food.id > 0) {
            api.updateFood(food)
            // The server stores it per 1 unit; keep the local copy the same shape.
            perUnit(food)
        } else {
            api.newFood(food)
        }
        foods = (foods.filter { it.id != saved.id } + saved).sortedBy { it.name.lowercase() }
    }

    suspend fun deleteFood(food: Food) {
        api.deleteFood(food.id)
        foods = foods.filter { it.id != food.id }
    }

    /** Creates the event log, or updates it when it has an id. */
    suspend fun saveEventLog(log: EventLog) {
        val saved = if (log.id > 0) api.updateEventLog(log) else api.newEventLog(log)
        eventLogs = (eventLogs.filter { it.id != saved.id } + saved).sortedByDescending { it.userTime }
        // Logging a new event name creates that event on the server.
        if (events.none { it.name == saved.event }) {
            events = runCatching { api.getEvents() }.getOrDefault(events + Event(0, saved.event))
        }
    }

    suspend fun deleteEventLog(log: EventLog) {
        api.deleteEventLog(log.id)
        eventLogs = eventLogs.filter { it.id != log.id }
    }

    suspend fun searchDataSource(dataSourceId: Long, query: String): List<Food> =
        api.searchDataSource(dataSourceId, query)
}

/** Same scaling the server applies on save (TblUserFood.Scale). */
private fun perUnit(food: Food): Food {
    if (food.portion == 1.0 || food.portion <= 0) {
        return food
    }
    val p = food.portion
    return food.copy(portion = 1.0, protein = food.protein / p, carb = food.carb / p, fibre = food.fibre / p, fat = food.fat / p)
}
