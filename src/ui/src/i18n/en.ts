// English UI text, the source of every message. Other languages copy these keys (see ja.ts);
// the build picks one file per language through the `@i18n` import (vite.config.ts).
//
// Keys are snake_case with a page or component prefix; `common_` is shared words. Text with
// values is a function. Text with styled parts (such as <strong>) is a function that takes the
// styled parts, so each language can place them where its word order needs them.
import {ComponentChildren} from 'preact';

// lang is the language code of this build, used for <html lang> and dates (see locale.ts).
export const lang = 'en';

export const messages = {
    common_create: 'Create',
    common_save: 'Save',
    common_edit: 'Edit',
    common_delete: 'Delete',
    common_duplicate: 'Duplicate',
    common_copy_as_text: 'Copy as Text',
    common_search: 'Search',
    common_searching: 'Searching...',
    common_name: 'Name',
    common_unit: 'Unit',
    common_portion: 'Portion',
    common_fat: 'Fat',
    common_carb: 'Carb',
    common_carbs: 'Carbs',
    common_fibre: 'Fibre',
    common_protein: 'Protein',
    common_actions_for: (name: string) => `Actions for ${name}`,

    settings_language: 'Language',
    settings_language_auto: 'Browser language',

    food_new: 'New Food',
    food_build: 'Build Food',
    food_delete_confirm: 'Delete this food?',
    food_search_placeholder: 'search',
    food_search_label: 'Search foods',
    food_empty_title: 'The list is empty.',
    food_empty_hint: 'Try giving it some food!',
    food_items: 'foods',
    food_name_label: 'Food Name',
    food_unit_label: 'Portion Unit',
    food_calories: (kcal: string) => `Calories ${kcal}`,
    food_edit_title: 'Edit Food',
    food_nutrients_per_portion: 'Nutrients per portion',
    food_text_per_portion: (v: {
        portion: string;
        unit: string;
        fat: string;
        carb: string;
        fibre: string;
        protein: string;
        netCarb: string;
        kcal: string;
    }) =>
        `Per ${v.portion} ${v.unit}: fat ${v.fat}g, carb ${v.carb}g, fibre ${v.fibre}g, ` +
        `protein ${v.protein}g, net carb ${v.netCarb}g, ${v.kcal} kcal`,

    food_add_title: 'New Food',
    food_add_help: 'How to add a food',
    food_add_help_intro: 'Add a food using information from a nutrition label or a built-in data source.',
    food_add_help_label_title: 'From a food label',
    food_add_help_label_find: 'Find the nutrition label on the package.',
    food_add_help_label_unit: 'Choose a unit and portion size that match the label.',
    food_add_help_label_unit_any:
        'You can choose any unit, as long as the portion of that unit represents the same portion as the label.',
    food_add_help_label_example: (example: ComponentChildren) => ['Example: ', example],
    food_add_help_label_example_value: '1 bar (45 g)',
    food_add_help_label_grams: 'Track in grams:',
    food_add_help_label_kilograms: 'Track by kilograms:',
    food_add_help_label_item: 'Track by item:',
    food_add_help_label_unit_portion: (unit: ComponentChildren, portion: ComponentChildren) => [
        'Unit ',
        unit,
        ', Portion ',
        portion,
    ],
    food_add_help_label_bars: 'bars',
    food_add_help_label_values: 'Enter the nutrition values (Fat, Carbs, Fibre, Protein) as shown on the label.',
    food_add_help_create: 'Create the food.',
    food_add_help_source_title: 'From a built-in data source',
    food_add_help_source_expand: (section: ComponentChildren) => ['Expand the ', section, ' section below.'],
    food_add_help_source_pick: 'Select the data source you want to search.',
    food_add_help_source_search: 'Search for the food you want to add.',
    food_add_help_source_review: 'Review the search results and select the food you want.',
    food_add_help_source_choose: (choose: ComponentChildren) => ['Click ', choose, " to copy the food's information."],
    food_add_help_source_adjust: 'Make any final adjustments to the food details.',
    food_add_search_sources: 'Search data sources for food',
    food_add_no_sources: 'The server does not have any 3rd party data sources to search food.',

    food_source_label: 'Data source',
    food_source_pick: 'Select a datasource',
    food_source_search_placeholder: 'Type food name...',
    food_source_search_label: 'Search food name',
    food_source_col_name: 'Name',
    food_source_col_name_title: 'Food Name',
    food_source_col_amount: 'Amt',
    food_source_col_amount_title: 'Amount',
    food_source_col_fat: 'Fat',
    food_source_col_carb: 'Carb',
    food_source_col_fibre: 'Fib',
    food_source_col_protein: 'Prot',
    food_source_row_id: (id: number) => `ID ${id}`,
    food_source_choose: 'Choose',
    food_source_no_results: 'No results found.',

    food_builder_title: 'Food Builder',
    food_builder_build: 'Build',
    food_builder_help: 'How to build a food',
    food_builder_help_intro: 'Combine existing foods to create a new food. Best for home cooking and recipes.',
    food_builder_help_cooking_title: 'Example: home cooking',
    food_builder_help_cooking_add: 'Add each ingredient as its own food.',
    food_builder_help_cooking_amounts: 'Enter the amount of each ingredient in the table below.',
    food_builder_help_cooking_cook: 'Cook the food.',
    food_builder_help_cooking_weigh: (important: ComponentChildren) => [
        'Weigh the final result',
        important,
        ' - this should be the total cooked weight of everything.',
    ],
    food_builder_help_cooking_important: ' (important!)',
    food_builder_help_cooking_name: 'Give the food a name, then enter the final weight and unit of measure.',
    food_builder_help_cooking_build: 'Build the food.',
    food_builder_help_cookies_title: 'Example: baking 3-ingredient cookies',
    food_builder_help_cookies_add: 'Add these ingredients as separate foods:',
    food_builder_help_cookies_peanut_butter: 'Peanut butter',
    food_builder_help_cookies_sugar: 'Sugar',
    food_builder_help_cookies_eggs: 'Eggs',
    food_builder_help_cookies_portions:
        'Enter the portions for each ingredient in the table (e.g., 1 cup peanut butter, 1/2 cup sugar, 1 egg).',
    food_builder_help_cookies_bake: 'Mix and bake your cookies.',
    food_builder_help_cookies_weigh: 'Weigh the total batch after baking.',
    food_builder_help_cookies_name:
        'Name your food (e.g., "Peanut Butter Cookies") and enter the final weight and unit (e.g., 12 cookies / 300g).',
    food_builder_help_cookies_build: 'Build the food to save it.',
    food_builder_ingredients: 'Ingredients',
    food_builder_add_row: 'Add Row',
    food_builder_new_food: 'The new food',
};

export type Messages = typeof messages;
