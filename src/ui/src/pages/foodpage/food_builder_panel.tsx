import {useId, useState, useRef} from 'preact/hooks';
import {TblUser, TblUserFood, TblUserFoodLog, TblUserFoodLogWithKey} from '../../api/types';
import {NumberInput} from '../../components/number_input';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {EditorDialog} from '../../components/editor_dialog';
import {HelpDetails} from '../../components/help_details';
import {FieldError} from '../../components/field_error';
import {ApiError} from '../../api/api';
import {DoRender} from '../../hooks/doRender';
import {TblUserFoodFactory, TblUserFoodLogFactory} from '../../api/factories';
import {AddFoodlogPanelRow} from '../../components/add_foodlog_row';
import {IngredientList} from './ingredient_list';
import {messages as t} from '@i18n';

type FoodBuilderPanelProps = {
    user: TblUser;
    foods: TblUserFood[];
    // Saves the built food; rejects with the API error so the dialog can show it.
    addFood: (food: TblUserFood) => Promise<void>;
    onCancel: () => void;
};

export const FoodBuilderPanel = (p: FoodBuilderPanelProps) => {
    // Used for the foods array key={} when rendering the food list.
    // The foods array is a ref which is passed into the row component, where it is edited by ref.
    // This ensures that each row in the array has a unique key for proper re-render.
    const keyRef = useRef<number>(-1);

    const mutateWithKey = (l: TblUserFoodLog): TblUserFoodLogWithKey => {
        (l as TblUserFoodLogWithKey).key = --keyRef.current;
        return l as TblUserFoodLogWithKey;
    };

    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    // The server checks the new food; its field errors, by JSON Pointer.
    const [fieldErrors, setFieldErrors] = useState<Map<string, string>>(new Map());
    const [saving, setSaving] = useState<boolean>(false);
    const baseId = useId();
    const fieldIds = new Map<string, string>([
        ['#/name', `${baseId}-name`],
        ['#/unit', `${baseId}-unit`],
        ['#/portion', `${baseId}-portion`],
    ]);
    const clearFieldError = (pointer: string) => {
        setFieldErrors((prev) => {
            if (!prev.has(pointer)) {
                return prev;
            }
            const next = new Map(prev);
            next.delete(pointer);
            return next;
        });
    };
    const food = useRef<TblUserFood>(TblUserFoodFactory.empty());
    // Like the event editor: there are always empty rows at the end (the user's trailing rows
    // setting), so typing in the last one makes room for the next ingredient.
    const trailingRows = Math.max(1, p.user.event_log_trailing_rows);
    const foodsRef = useRef<TblUserFoodLogWithKey[] | null>(null);
    if (foodsRef.current === null) {
        foodsRef.current = Array.from({length: trailingRows}, () => mutateWithKey(TblUserFoodLogFactory.empty()));
    }
    const foods = foodsRef.current;
    const render = DoRender();
    // The note lists the ingredients until the user types in it.
    const noteEdited = useRef<boolean>(false);
    const ingredients = IngredientList(foods);
    const note = noteEdited.current
        ? food.current.note
        : ingredients.length > 0
          ? t.food_builder_note_from_ingredients(ingredients)
          : '';

    const renderWithTrailing = () => {
        let trailingEmpty = 0;
        for (let i = foods.length - 1; i >= 0 && foods[i].name === ''; i--) {
            trailingEmpty++;
        }
        for (; trailingEmpty < trailingRows; trailingEmpty++) {
            foods.push(mutateWithKey(TblUserFoodLogFactory.empty()));
        }
        render();
    };

    const totals = (() => {
        const cols = [0, 0, 0, 0];
        for (let i = 0; i < foods.length; i++) {
            if (foods[i].portion !== 0 && foods[i].name !== '') {
                cols[0] += foods[i].protein;
                cols[1] += foods[i].carb;
                cols[2] += foods[i].fibre;
                cols[3] += foods[i].fat;
            }
        }
        return {
            protein: cols[0],
            carb: cols[1],
            fibre: cols[2],
            fat: cols[3],
        };
    })();

    const onCreateClick = () => {
        // aria-disabled rather than disabled while saving, so the button keeps focus for keyboard users.
        if (saving) {
            return;
        }
        setErrorMsg(null);
        setFieldErrors(new Map());
        setSaving(true);

        const newFood: TblUserFood = {
            ...food.current,
            name: food.current.name.trim(),
            unit: food.current.unit.trim(),
            note: note.trim(),
            protein: totals.protein,
            carb: totals.carb,
            fibre: totals.fibre,
            fat: totals.fat,
        };

        p.addFood(newFood)
            .catch((e: unknown) => {
                if (!(e instanceof ApiError)) {
                    setErrorMsg(e instanceof Error ? e : String(e));
                    return;
                }
                const errs = e.fieldErrors();
                setFieldErrors(errs);
                setErrorMsg(e);
                for (const [pointer, id] of fieldIds) {
                    if (errs.has(pointer)) {
                        document.getElementById(id)?.focus();
                        break;
                    }
                }
            })
            .finally(() => setSaving(false));
    };

    const summary = (
        <dl className="editor-summary">
            <div>
                <dt>{t.common_fat}</dt>
                <dd>{totals.fat.toFixed(1)}</dd>
            </div>
            <div>
                <dt>{t.common_carbs}</dt>
                <dd>{totals.carb.toFixed(1)}</dd>
            </div>
            <div>
                <dt>{t.common_fibre}</dt>
                <dd>{totals.fibre.toFixed(1)}</dd>
            </div>
            <div>
                <dt>{t.common_protein}</dt>
                <dd>{totals.protein.toFixed(1)}</dd>
            </div>
        </dl>
    );

    return (
        <EditorDialog
            title={t.food_builder_title}
            saveLabel={t.food_builder_build}
            saving={saving}
            onSave={onCreateClick}
            onClose={p.onCancel}
            summary={summary}
        >
            <div>
                <HelpDetails summary={t.food_builder_help}>
                    <p>{t.food_builder_help_intro}</p>

                    <section>
                        <h4>{t.food_builder_help_cooking_title}</h4>

                        <ol>
                            <li>{t.food_builder_help_cooking_add}</li>
                            <li>{t.food_builder_help_cooking_cook}</li>
                            <li>{t.food_builder_help_cooking_unit}</li>
                            <li>{t.food_builder_help_cooking_name}</li>
                            <li>{t.food_builder_help_cooking_build}</li>
                        </ol>
                    </section>

                    <section>
                        <h4>{t.food_builder_help_cookies_title}</h4>

                        <ol>
                            <li>
                                {t.food_builder_help_cookies_add}
                                <ul>
                                    <li>{t.food_builder_help_cookies_peanut_butter}</li>
                                    <li>{t.food_builder_help_cookies_sugar}</li>
                                    <li>{t.food_builder_help_cookies_eggs}</li>
                                </ul>
                            </li>
                            <li>{t.food_builder_help_cookies_bake}</li>
                            <li>{t.food_builder_help_cookies_weigh}</li>
                            <li>{t.food_builder_help_cookies_name}</li>
                            <li>{t.food_builder_help_cookies_build}</li>
                        </ol>
                    </section>
                </HelpDetails>
            </div>

            <h3>{t.food_builder_ingredients}</h3>
            <ul aria-label={t.food_builder_ingredients} className="flex flex-col gap-2">
                {foods.map((f: TblUserFoodLogWithKey, index: number) => (
                    <AddFoodlogPanelRow
                        key={f.key}
                        user={p.user}
                        foods={p.foods}
                        food={f}
                        render={renderWithTrailing}
                        deleteSelf={() => {
                            foods.splice(index, 1);
                            renderWithTrailing();
                        }}
                        showNetCarb={false}
                        showCalories={false}
                    />
                ))}
            </ul>

            <div className="flex flex-col gap-2">
                <h3>{t.food_builder_new_food}</h3>
                <div className="flex flex-row flex-wrap gap-2">
                    <div className="flex flex-auto flex-col gap-1">
                        <input
                            id={fieldIds.get('#/name')}
                            type="text"
                            value={food.current.name}
                            onInput={(e) => {
                                food.current.name = e.currentTarget.value;
                                clearFieldError('#/name');
                            }}
                            placeholder={t.food_name_label}
                            aria-label={t.food_name_label}
                            aria-invalid={fieldErrors.has('#/name') || undefined}
                            aria-describedby={fieldErrors.has('#/name') ? `${baseId}-name-error` : undefined}
                        />
                        <FieldError id={`${baseId}-name-error`} message={fieldErrors.get('#/name')} />
                    </div>
                    <div className="flex flex-auto flex-col gap-1 sm:max-w-32">
                        <input
                            id={fieldIds.get('#/unit')}
                            type="text"
                            value={food.current.unit}
                            onInput={(e) => {
                                food.current.unit = e.currentTarget.value;
                                clearFieldError('#/unit');
                            }}
                            placeholder={t.food_unit_label}
                            aria-label={t.food_unit_label}
                            aria-invalid={fieldErrors.has('#/unit') || undefined}
                            aria-describedby={fieldErrors.has('#/unit') ? `${baseId}-unit-error` : undefined}
                        />
                        <FieldError id={`${baseId}-unit-error`} message={fieldErrors.get('#/unit')} />
                    </div>
                </div>
                <NumberInput
                    id={fieldIds.get('#/portion')}
                    className={'w-full'}
                    innerClassName={'w-full'}
                    min={0}
                    label={t.common_portion}
                    value={food.current.portion}
                    invalid={fieldErrors.has('#/portion')}
                    errorId={`${baseId}-portion-error`}
                    onValueChange={(portion: number) => {
                        food.current.portion = portion;
                        clearFieldError('#/portion');
                        render();
                    }}
                />
                <FieldError id={`${baseId}-portion-error`} message={fieldErrors.get('#/portion')} />
                <label className="flex flex-col gap-1">
                    {t.food_note}
                    <textarea
                        rows={4}
                        value={note}
                        placeholder={t.food_note_placeholder}
                        onInput={(e) => {
                            food.current.note = e.currentTarget.value;
                            noteEdited.current = true;
                        }}
                    />
                </label>
            </div>

            <ErrorDiv errorMsg={errorMsg} />
        </EditorDialog>
    );
};
