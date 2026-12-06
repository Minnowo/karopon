package cc.headpats.karopon.ui.food

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.FilterChip
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.DataSource
import cc.headpats.karopon.model.Food
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatAmount
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch

/** Finds a food in one of the server's food databases; choosing one fills the food editor. */
@Composable
fun DataSourceSearchDialog(
    dataSources: List<DataSource>,
    onSearch: suspend (dataSourceId: Long, query: String) -> List<Food>,
    onChoose: (Food) -> Unit,
    onDismiss: () -> Unit,
) {
    var sourceId by remember { mutableLongStateOf(dataSources.first().id) }
    var query by remember { mutableStateOf("") }
    var results by remember { mutableStateOf<List<Food>?>(null) }
    var loading by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var job by remember { mutableStateOf<Job?>(null) }
    val scope = rememberCoroutineScope()
    val context = LocalContext.current

    fun search() {
        val q = query.trim()
        if (q.isEmpty()) {
            return
        }
        job?.cancel()
        job = scope.launch {
            loading = true
            error = null
            try {
                results = onSearch(sourceId, q)
            } catch (e: Exception) {
                error = errorText(context, e)
            } finally {
                loading = false
            }
        }
    }

    FullScreenDialog(
        title = stringResource(R.string.food_search_database),
        actionLabel = stringResource(R.string.food_search),
        onAction = ::search,
        onDismiss = onDismiss,
    ) { padding ->
        Column(
            modifier = Modifier
                .padding(padding)
                .consumeWindowInsets(padding)
                .imePadding()
                .fillMaxSize(),
        ) {
            Column(modifier = Modifier.padding(horizontal = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                if (dataSources.size > 1) {
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        dataSources.forEach { source ->
                            FilterChip(
                                selected = source.id == sourceId,
                                onClick = { sourceId = source.id },
                                label = { Text(source.name) },
                            )
                        }
                    }
                }
                OutlinedTextField(
                    value = query,
                    onValueChange = { query = it },
                    label = { Text(stringResource(R.string.food_search_name)) },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
                    keyboardActions = KeyboardActions(onSearch = { search() }),
                    modifier = Modifier.fillMaxWidth(),
                )
            }

            if (loading) {
                LinearProgressIndicator(modifier = Modifier.fillMaxWidth().padding(top = 8.dp))
            }

            val status = error ?: results?.let {
                if (it.isEmpty()) stringResource(R.string.food_search_none) else pluralStringResource(R.plurals.food_search_found, it.size, it.size)
            }
            status?.let {
                Text(
                    it,
                    color = if (error != null) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant,
                    style = MaterialTheme.typography.bodyMedium,
                    modifier = Modifier
                        .padding(16.dp)
                        .semantics { liveRegion = LiveRegionMode.Polite },
                )
            }

            LazyColumn {
                items(results.orEmpty()) { food ->
                    ListItem(
                        headlineContent = { Text(food.name) },
                        supportingContent = {
                            Text(
                                stringResource(
                                    R.string.food_search_result,
                                    formatAmount(food.portion),
                                    food.unit,
                                    formatAmount(food.carb),
                                    formatAmount(food.fibre),
                                    formatAmount(food.protein),
                                    formatAmount(food.fat),
                                ),
                            )
                        },
                        modifier = Modifier.clickable(onClickLabel = stringResource(R.string.food_use_this_food)) { onChoose(food) },
                    )
                }
            }
        }
    }
}
