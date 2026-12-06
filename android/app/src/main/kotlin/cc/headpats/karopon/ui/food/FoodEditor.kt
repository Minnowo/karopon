package cc.headpats.karopon.ui.food

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableDoubleStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.CalorieFormula
import cc.headpats.karopon.model.DataSource
import cc.headpats.karopon.model.Food
import cc.headpats.karopon.model.macros
import cc.headpats.karopon.ui.components.DecimalField
import cc.headpats.karopon.ui.components.FullScreenDialog
import cc.headpats.karopon.ui.components.errorText
import cc.headpats.karopon.ui.components.formatAmount
import cc.headpats.karopon.ui.components.formatCalories
import kotlinx.coroutines.launch

/**
 * Create or edit a library food (the web's add and edit food panels). Nutrition is entered for
 * the portion given, as on a label; the server scales it to 1 unit.
 */
@Composable
fun FoodEditorDialog(
    initial: Food,
    title: String,
    actionLabel: String,
    calorieFormula: CalorieFormula,
    dataSources: List<DataSource>,
    onSearch: suspend (dataSourceId: Long, query: String) -> List<Food>,
    onSave: suspend (Food) -> Unit,
    onDismiss: () -> Unit,
) {
    var name by remember { mutableStateOf(initial.name) }
    var unit by remember { mutableStateOf(initial.unit) }
    var portion by remember { mutableDoubleStateOf(initial.portion) }
    var fat by remember { mutableDoubleStateOf(initial.fat) }
    var carb by remember { mutableDoubleStateOf(initial.carb) }
    var fibre by remember { mutableDoubleStateOf(initial.fibre) }
    var protein by remember { mutableDoubleStateOf(initial.protein) }

    // Validation only shows after the first save attempt, so an empty form isn't all red.
    var attempted by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var saving by remember { mutableStateOf(false) }
    var searching by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val context = LocalContext.current

    val nameError = attempted && name.isBlank()
    val unitError = attempted && unit.isBlank()
    val portionError = attempted && portion <= 0

    val food = initial.copy(
        name = name.trim(),
        unit = unit.trim(),
        portion = portion,
        protein = protein,
        carb = carb,
        fibre = fibre,
        fat = fat,
    )

    FullScreenDialog(
        title = title,
        actionLabel = actionLabel,
        busy = saving,
        onDismiss = onDismiss,
        onAction = {
            attempted = true
            error = null
            if (food.name.isEmpty() || food.unit.isEmpty() || food.portion <= 0) {
                return@FullScreenDialog
            }
            scope.launch {
                saving = true
                try {
                    onSave(food)
                    onDismiss()
                } catch (e: Exception) {
                    error = errorText(context, e)
                } finally {
                    saving = false
                }
            }
        },
    ) { padding ->
        Column(
            modifier = Modifier
                .padding(padding)
                .consumeWindowInsets(padding)
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            error?.let {
                Text(
                    it,
                    color = MaterialTheme.colorScheme.error,
                    modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite },
                )
            }

            if (dataSources.isNotEmpty()) {
                OutlinedButton(onClick = { searching = true }, modifier = Modifier.fillMaxWidth()) {
                    Icon(Icons.Filled.Search, contentDescription = null, modifier = Modifier.padding(end = 8.dp))
                    Text(stringResource(R.string.food_search_database))
                }
            }

            OutlinedTextField(
                value = name,
                onValueChange = { name = it },
                label = { Text(stringResource(R.string.food_name)) },
                isError = nameError,
                supportingText = if (nameError) ({ Text(stringResource(R.string.food_name_error)) }) else null,
                singleLine = true,
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, imeAction = ImeAction.Next),
                modifier = Modifier.fillMaxWidth(),
            )

            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                DecimalField(
                    value = portion,
                    onValueChange = { portion = it },
                    label = stringResource(R.string.food_portion),
                    isError = portionError,
                    supportingText = if (portionError) stringResource(R.string.food_portion_error) else null,
                    modifier = Modifier.weight(1f),
                )
                OutlinedTextField(
                    value = unit,
                    onValueChange = { unit = it },
                    label = { Text(stringResource(R.string.food_unit)) },
                    placeholder = { Text(stringResource(R.string.food_unit_placeholder)) },
                    isError = unitError,
                    supportingText = if (unitError) ({ Text(stringResource(R.string.food_unit_error)) }) else null,
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next),
                    modifier = Modifier.weight(1f),
                )
            }
            Text(
                stringResource(R.string.food_nutrition_help),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )

            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                DecimalField(fat, { fat = it }, stringResource(R.string.food_fat), suffix = "g", modifier = Modifier.weight(1f))
                DecimalField(carb, { carb = it }, stringResource(R.string.food_carbs), suffix = "g", modifier = Modifier.weight(1f))
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                DecimalField(fibre, { fibre = it }, stringResource(R.string.food_fibre), suffix = "g", modifier = Modifier.weight(1f))
                DecimalField(protein, { protein = it }, stringResource(R.string.food_protein), suffix = "g", imeAction = ImeAction.Done, modifier = Modifier.weight(1f))
            }

            val macros = food.macros
            Text(
                stringResource(R.string.food_summary_net_carbs, formatCalories(macros.calories(calorieFormula)), formatAmount(macros.netCarbs)),
                style = MaterialTheme.typography.titleMedium,
                modifier = Modifier.padding(top = 8.dp),
            )
        }
    }

    if (searching) {
        DataSourceSearchDialog(
            dataSources = dataSources,
            onSearch = onSearch,
            onChoose = { chosen ->
                name = chosen.name
                unit = chosen.unit
                portion = chosen.portion
                fat = chosen.fat
                carb = chosen.carb
                fibre = chosen.fibre
                protein = chosen.protein
                searching = false
            },
            onDismiss = { searching = false },
        )
    }
}

/** Shorthand for the editor's initial state when creating a food. */
val NewFood = Food(id = 0, name = "", unit = "", portion = 1.0, protein = 0.0, carb = 0.0, fibre = 0.0, fat = 0.0)

/** Padding for lists that a FAB floats over. */
val FabListPadding = PaddingValues(bottom = 88.dp)
