package cc.headpats.karopon.ui.food

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.Icon
import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import cc.headpats.karopon.R
import cc.headpats.karopon.model.Food
import cc.headpats.karopon.model.UserSettings
import cc.headpats.karopon.model.macros
import cc.headpats.karopon.ui.components.formatAmount
import cc.headpats.karopon.ui.components.formatCalories

/** The food library, searchable. Tap a food to edit it. */
@Composable
fun FoodList(
    foods: List<Food>,
    user: UserSettings,
    onEdit: (Food) -> Unit,
    onCopy: (Food) -> Unit,
    onDelete: (Food) -> Unit,
) {
    var search by rememberSaveable { mutableStateOf("") }
    val shown = foods.filter { it.name.contains(search.trim(), ignoreCase = true) }

    LazyColumn(contentPadding = FabListPadding) {
        item {
            OutlinedTextField(
                value = search,
                onValueChange = { search = it },
                label = { Text(stringResource(R.string.food_search_foods)) },
                leadingIcon = { Icon(Icons.Filled.Search, contentDescription = null) },
                singleLine = true,
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 16.dp, vertical = 8.dp),
            )
        }
        if (shown.isEmpty()) {
            item {
                Text(
                    if (foods.isEmpty()) stringResource(R.string.food_no_foods) else stringResource(R.string.food_no_match, search.trim()),
                    style = MaterialTheme.typography.bodyLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(16.dp),
                )
            }
        }
        items(shown, key = { it.id }) { food ->
            val portion = displayPortion(food.unit)
            val m = food.scaledTo(portion).macros
            ListItem(
                headlineContent = { Text(food.name) },
                supportingContent = {
                    Text(
                        stringResource(
                            R.string.food_per_portion,
                            formatAmount(portion),
                            food.unit,
                            formatCalories(m.calories(user.calorieFormula)),
                            formatAmount(m.netCarbs),
                            formatAmount(m.protein),
                            formatAmount(m.fat),
                        ),
                    )
                },
                trailingContent = { ActionsMenu(stringResource(R.string.food_actions_for, food.name), onEdit = null, onCopy = { onCopy(food) }, onDelete = { onDelete(food) }) },
                modifier = Modifier.clickable(onClickLabel = stringResource(R.string.common_edit)) { onEdit(food) },
            )
        }
    }
}
