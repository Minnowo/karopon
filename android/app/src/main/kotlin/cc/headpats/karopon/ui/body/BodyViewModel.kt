package cc.headpats.karopon.ui.body

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.BodyLog
import cc.headpats.karopon.model.BodyMetric
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

private const val STALE_AFTER_MS = 30_000L

/** Body logs and the metrics they record, shared by the Body page and the Body metrics screen. */
class BodyViewModel(private val api: ApiClient) : ViewModel() {

    /** Newest first. */
    var logs by mutableStateOf<List<BodyLog>>(emptyList())
        private set

    /** Sorted by name. */
    var metrics by mutableStateOf<List<BodyMetric>>(emptyList())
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
                    val allLogs = async { api.getBodyLogs() }
                    val allMetrics = async { api.getBodyMetrics() }
                    logs = sortLogs(allLogs.await())
                    metrics = sortMetrics(allMetrics.await())
                }
                loaded = true
                loadError = null
                lastLoaded = System.currentTimeMillis()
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

    // Logs

    suspend fun createLog(log: BodyLog) {
        val created = api.newBodyLog(log.copy(id = 0))
        logs = sortLogs(logs + created)
    }

    suspend fun updateLog(log: BodyLog) {
        val saved = api.updateBodyLog(log)
        logs = sortLogs(logs.map { if (it.id == saved.id) saved else it })
    }

    suspend fun deleteLog(log: BodyLog) {
        api.deleteBodyLog(log.id)
        logs = logs.filter { it.id != log.id }
    }

    // Metrics

    suspend fun createMetric(name: String, unit: String) {
        val created = api.newBodyMetric(BodyMetric(0, name, unit))
        metrics = sortMetrics(metrics + created)
    }

    /** Deletes the metric and, like the server, every value recorded for it. */
    suspend fun deleteMetric(metric: BodyMetric) {
        api.deleteBodyMetric(metric.id)
        metrics = metrics.filter { it.id != metric.id }
        logs = logs.map { if (metric.id in it.values) it.copy(values = it.values - metric.id) else it }
    }
}

private fun sortLogs(logs: List<BodyLog>) = logs.sortedByDescending { it.userTime }

// Matches the web's localeCompare order closely enough for metric names.
private fun sortMetrics(metrics: List<BodyMetric>) = metrics.sortedWith(compareBy(String.CASE_INSENSITIVE_ORDER) { it.name })
