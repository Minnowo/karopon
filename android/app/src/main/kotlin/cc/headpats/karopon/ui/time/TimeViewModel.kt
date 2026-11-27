package cc.headpats.karopon.ui.time

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import cc.headpats.karopon.api.ApiClient
import cc.headpats.karopon.model.Tag
import cc.headpats.karopon.model.TagColor
import cc.headpats.karopon.model.Timespan
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

private const val STALE_AFTER_MS = 30_000L

/** Timers and tags, shared by the Time page and the Tags screen so tag edits show up in timers. */
class TimeViewModel(private val api: ApiClient) : ViewModel() {

    /** Newest first. Running timers have a stop time of 0. */
    var timespans by mutableStateOf<List<Timespan>>(emptyList())
        private set
    var namespaces by mutableStateOf<List<String>>(emptyList())
        private set
    var tagColors by mutableStateOf<List<TagColor>>(emptyList())
        private set

    /** Every tag; only loaded once the Tags screen asks for it. */
    var tags by mutableStateOf<List<Tag>?>(null)
        private set

    var loaded by mutableStateOf(false)
        private set
    var loadError by mutableStateOf<Throwable?>(null)
        private set
    var refreshing by mutableStateOf(false)
        private set

    /** Namespace to color setting, for tag chips. */
    val colorMap: Map<String, String> get() = tagColors.associate { it.namespace to it.color }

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
                    val me = api.getUser()
                    val spans = async { api.getTimespans(me.timespanHistoryFetchLimit) }
                    val ns = async { api.getNamespaces() }
                    val colors = async { api.getTagColors() }
                    val allTags = if (tags != null) async { api.getTags() } else null
                    timespans = spans.await().sortedByDescending { it.startTime }
                    namespaces = ns.await().sorted()
                    tagColors = colors.await()
                    allTags?.let { tags = sortTags(it.await()) }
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

    // Timers

    /** Starts a timer now. */
    suspend fun startTimer(tags: List<Tag>, note: String?) {
        val created = api.newTimespan(Timespan(0, System.currentTimeMillis(), 0, note, tags))
        timespans = listOf(created) + timespans
    }

    suspend fun stopTimer(span: Timespan) {
        val stopped = span.copy(stopTime = System.currentTimeMillis())
        api.updateTimespan(stopped)
        replace(stopped)
    }

    /** Starts a new timer with the same tags (the web's "Continue"). */
    suspend fun continueTimer(span: Timespan) = startTimer(span.tags, null)

    /** Saves an edited timer. Times and note, and tags, are separate requests, so only changed parts are sent. */
    suspend fun saveTimer(original: Timespan, edited: Timespan) {
        if (edited.startTime != original.startTime || edited.stopTime != original.stopTime || edited.note != original.note) {
            api.updateTimespan(edited)
        }
        if (edited.tags != original.tags) {
            api.updateTimespanTags(edited)
        }
        replace(edited)
    }

    suspend fun deleteTimer(span: Timespan) {
        api.deleteTimespan(span.id)
        timespans = timespans.filter { it.id != span.id }
    }

    private fun replace(span: Timespan) {
        timespans = timespans.map { if (it.id == span.id) span else it }.sortedByDescending { it.startTime }
    }

    // Tags

    /** A namespace typed into a tag field; the server creates it with the first tag that uses it. */
    fun addNamespace(namespace: String) {
        if (namespace !in namespaces) {
            namespaces = (namespaces + namespace).sorted()
        }
    }

    suspend fun searchTags(namespace: String, query: String): List<Tag> = api.searchTags(namespace, query)

    fun loadTags() {
        if (tags != null) {
            return
        }
        viewModelScope.launch {
            try {
                tags = sortTags(api.getTags())
            } catch (e: Exception) {
                loadError = e
            }
        }
    }

    suspend fun createTag(tag: Tag) {
        val created = api.newTag(tag)
        tags = sortTags((tags.orEmpty() - created) + created)
        addNamespace(created.namespace)
    }

    suspend fun deleteTag(tag: Tag) {
        api.deleteTag(tag)
        tags = tags?.minus(tag)
        timespans = timespans.map { span -> if (tag in span.tags) span.copy(tags = span.tags - tag) else span }
    }

    /** Renames [tag] to [renamed] everywhere. With [merge], it's folded into an existing [renamed] tag. */
    suspend fun renameTag(tag: Tag, renamed: Tag, merge: Boolean) {
        if (tag == renamed) {
            return
        }
        api.updateTag(tag, renamed, merge)
        tags = tags?.let { all -> sortTags(if (renamed in all) all - tag else all.map { if (it == tag) renamed else it }) }
        addNamespace(renamed.namespace)
        // Same as the server: a timer that already has the new tag just loses the old one.
        timespans = timespans.map { span ->
            when {
                tag !in span.tags -> span
                renamed in span.tags -> span.copy(tags = span.tags - tag)
                else -> span.copy(tags = span.tags.map { if (it == tag) renamed else it })
            }
        }
    }

    /** Saves namespace colors: [colors] maps namespace to setting, blank to remove its color. */
    suspend fun saveTagColors(colors: Map<String, String>) {
        val saved = colorMap
        val toSet = colors.filter { (ns, c) -> c.isNotBlank() && c.trim() != saved[ns] }.map { (ns, c) -> TagColor(ns, c.trim()) }
        val toDelete = colors.filter { (ns, c) -> c.isBlank() && ns in saved }.keys.toList()
        if (toSet.isNotEmpty()) {
            api.setTagColors(toSet)
        }
        if (toDelete.isNotEmpty()) {
            api.deleteTagColors(toDelete)
        }
        tagColors = tagColors.filter { it.namespace !in toDelete && toSet.none { s -> s.namespace == it.namespace } } + toSet
    }
}

private fun sortTags(tags: List<Tag>) = tags.distinct().sortedBy { it.toString().lowercase() }
