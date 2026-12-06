// Japanese UI text. Keys and value types must match en.ts, which `satisfies Messages` checks.
import {ComponentChildren} from 'preact';
import type {Messages} from './en';

export const lang = 'ja';

export const messages = {
    common_create: '作成',
    common_save: '保存',
    common_edit: '編集',
    common_delete: '削除',
    common_duplicate: '複製',
    common_copy_as_text: 'テキストとしてコピー',
    common_search: '検索',
    common_searching: '検索中...',
    common_name: '名前',
    common_unit: '単位',
    common_portion: '分量',
    common_fat: '脂質',
    common_carb: '炭水化物',
    common_carbs: '炭水化物',
    common_fibre: '食物繊維',
    common_protein: 'たんぱく質',
    common_actions_for: (name: string) => `${name}の操作`,

    settings_language: '言語',
    settings_language_auto: 'ブラウザの言語',

    food_new: '新しい食品',
    food_build: '食品ビルダー',
    food_delete_confirm: 'この食品を削除しますか？',
    food_search_placeholder: '検索',
    food_search_label: '食品を検索',
    food_empty_title: 'リストは空です。',
    food_empty_hint: '食品を追加してみましょう！',
    food_items: '食品',
    food_name_label: '食品名',
    food_unit_label: '分量の単位',
    food_calories: (kcal: string) => `カロリー ${kcal}`,
    food_edit_title: '食品を編集',
    food_nutrients_per_portion: '分量あたりの栄養素',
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
        `${v.portion} ${v.unit}あたり: 脂質 ${v.fat}g、炭水化物 ${v.carb}g、食物繊維 ${v.fibre}g、` +
        `たんぱく質 ${v.protein}g、糖質 ${v.netCarb}g、${v.kcal} kcal`,

    food_add_title: '新しい食品',
    food_add_help: '食品の追加方法',
    food_add_help_intro: '栄養成分表示または内蔵のデータソースの情報を使って食品を追加します。',
    food_add_help_label_title: '栄養成分表示から',
    food_add_help_label_find: 'パッケージの栄養成分表示を探します。',
    food_add_help_label_unit: '表示に合った単位と分量を選びます。',
    food_add_help_label_unit_any: 'その単位の分量が表示と同じ量を表していれば、どの単位でも構いません。',
    food_add_help_label_example: (example: ComponentChildren) => ['例: ', example],
    food_add_help_label_example_value: '1本（45 g）',
    food_add_help_label_grams: 'グラムで記録:',
    food_add_help_label_kilograms: 'キログラムで記録:',
    food_add_help_label_item: '個数で記録:',
    food_add_help_label_unit_portion: (unit: ComponentChildren, portion: ComponentChildren) => [
        '単位 ',
        unit,
        '、分量 ',
        portion,
    ],
    food_add_help_label_bars: '本',
    food_add_help_label_values: '表示どおりに栄養成分（脂質、炭水化物、食物繊維、たんぱく質）を入力します。',
    food_add_help_create: '食品を作成します。',
    food_add_help_source_title: '内蔵のデータソースから',
    food_add_help_source_expand: (section: ComponentChildren) => ['下の', section, 'を開きます。'],
    food_add_help_source_pick: '検索するデータソースを選びます。',
    food_add_help_source_search: '追加したい食品を検索します。',
    food_add_help_source_review: '検索結果を確認し、目的の食品を選びます。',
    food_add_help_source_choose: (choose: ComponentChildren) => [choose, 'を押して食品の情報をコピーします。'],
    food_add_help_source_adjust: '食品の詳細を必要に応じて調整します。',
    food_add_search_sources: 'データソースで食品を検索',
    food_add_no_sources: 'このサーバーには食品を検索できる外部データソースがありません。',

    food_source_label: 'データソース',
    food_source_pick: 'データソースを選択',
    food_source_search_placeholder: '食品名を入力...',
    food_source_search_label: '食品名を検索',
    food_source_col_name: '名前',
    food_source_col_name_title: '食品名',
    food_source_col_amount: '量',
    food_source_col_amount_title: '分量',
    food_source_col_fat: '脂質',
    food_source_col_carb: '炭水化物',
    food_source_col_fibre: '繊維',
    food_source_col_protein: 'たんぱく質',
    food_source_row_id: (id: number) => `ID ${id}`,
    food_source_choose: '選択',
    food_source_no_results: '結果が見つかりません。',

    food_builder_title: '食品ビルダー',
    food_builder_build: '作成',
    food_builder_help: 'レシピから食品を作る方法',
    food_builder_help_intro: '既存の食品を組み合わせて新しい食品を作ります。自炊やレシピに最適です。',
    food_builder_help_cooking_title: '例: 自炊',
    food_builder_help_cooking_add: '材料をそれぞれ食品として追加します。',
    food_builder_help_cooking_amounts: '下の表に各材料の量を入力します。',
    food_builder_help_cooking_cook: '料理を作ります。',
    food_builder_help_cooking_weigh: (important: ComponentChildren) => [
        '出来上がりの重さを量ります',
        important,
        '。すべてを合わせた調理後の総重量です。',
    ],
    food_builder_help_cooking_important: '（重要！）',
    food_builder_help_cooking_name: '食品に名前を付け、最終的な重さと単位を入力します。',
    food_builder_help_cooking_build: '食品を作成します。',
    food_builder_help_cookies_title: '例: 材料3つのクッキー',
    food_builder_help_cookies_add: '次の材料をそれぞれ食品として追加します:',
    food_builder_help_cookies_peanut_butter: 'ピーナッツバター',
    food_builder_help_cookies_sugar: '砂糖',
    food_builder_help_cookies_eggs: '卵',
    food_builder_help_cookies_portions: '表に各材料の分量を入力します（例: ピーナッツバター1カップ、砂糖1/2カップ、卵1個）。',
    food_builder_help_cookies_bake: '混ぜてクッキーを焼きます。',
    food_builder_help_cookies_weigh: '焼き上がった全体の重さを量ります。',
    food_builder_help_cookies_name:
        '食品に名前を付け（例:「ピーナッツバタークッキー」）、最終的な重さと単位を入力します（例: クッキー12枚 / 300g）。',
    food_builder_help_cookies_build: '食品を作成して保存します。',
    food_builder_ingredients: '材料',
    food_builder_add_row: '行を追加',
    food_builder_new_food: '新しい食品',
} satisfies Messages;
