import {useState, useMemo, useRef, useEffect, useId} from 'preact/hooks';
import {EditorDialog} from '../../components/editor_dialog';
import {HelpDetails} from '../../components/help_details';
import {TblDataSource, TblDataSourceFood, TblUserFood} from '../../api/types';
import {ApiError} from '../../api/api';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {FieldError} from '../../components/field_error';
import {DoRender} from '../../hooks/doRender';
import {NumberInput} from '../../components/number_input';
import {FoodSearchPanel} from './food_search_panel';
import {messages as t} from '@i18n';

type AddFoodPanelProps = {
    food: TblUserFood;
    // Saves the food; rejects with an ApiError when the server refuses it.
    addFood: (food: TblUserFood) => Promise<void>;
    onCancel: () => void;
    dataSources: TblDataSource[] | null;
    className?: string;
    readonly doRefresh: () => void;
};
export function AddFoodPanel({food, dataSources, addFood, onCancel, doRefresh}: AddFoodPanelProps) {
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [fieldErrors, setFieldErrors] = useState<Map<string, string>>(new Map());
    const [saving, setSaving] = useState<boolean>(false);
    const baseId = useId();
    const nameId = `${baseId}-name`;
    const unitId = `${baseId}-unit`;
    const portionId = `${baseId}-portion`;
    const fieldIds = new Map<string, string>([
        ['#/name', nameId],
        ['#/unit', unitId],
        ['#/portion', portionId],
    ]);

    const foodRef = useRef<HTMLInputElement>(null);
    const tmpFood = useMemo<TblUserFood>(() => ({...food}), [food]);
    const render = DoRender();

    useEffect(() => {
        foodRef.current?.focus();
    }, []);

    // A new starting food (e.g. Copy on another food) makes old errors meaningless.
    useEffect(() => {
        setErrorMsg(null);
        setFieldErrors(new Map());
    }, [food]);

    // clearFieldError drops the error of a field the user is editing, so it stops reading as invalid.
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

    const onSaveClick = () => {
        // aria-disabled rather than disabled while saving, so the button keeps focus for keyboard users.
        if (saving) {
            return;
        }
        setErrorMsg(null);
        setFieldErrors(new Map());
        setSaving(true);

        addFood({...food, ...tmpFood})
            .catch((e: unknown) => {
                if (!(e instanceof ApiError)) {
                    setErrorMsg(e instanceof Error ? e : String(e));
                    return;
                }
                if (e.isUnauthorizedError()) {
                    doRefresh();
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

    const onChooseFood = (chosenFood: TblDataSourceFood) => {
        tmpFood.name = chosenFood.name;
        tmpFood.unit = chosenFood.unit;
        tmpFood.portion = chosenFood.portion;
        tmpFood.fat = chosenFood.fat;
        tmpFood.carb = chosenFood.carb;
        tmpFood.fibre = chosenFood.fibre;
        tmpFood.protein = chosenFood.protein;
        foodRef.current?.scrollIntoView({behavior: 'smooth', block: 'start'});
        render();
    };

    return (
        <EditorDialog
            title={t.food_add_title}
            saveLabel={t.common_create}
            saving={saving}
            onSave={onSaveClick}
            onClose={onCancel}
        >
            <div className="w-full">
                <HelpDetails summary={t.food_add_help}>
                    <p>{t.food_add_help_intro}</p>

                    <section>
                        <h4>{t.food_add_help_label_title}</h4>

                        <ol>
                            <li>{t.food_add_help_label_find}</li>

                            <li>
                                {t.food_add_help_label_unit}
                                <p>{t.food_add_help_label_unit_any}</p>
                                <p>{t.food_add_help_label_example(<strong>{t.food_add_help_label_example_value}</strong>)}</p>
                                <ul>
                                    <li>
                                        {t.food_add_help_label_grams}
                                        <span className="ml-1">
                                            {t.food_add_help_label_unit_portion(<strong>g</strong>, <strong>45</strong>)}
                                        </span>
                                    </li>
                                    <li>
                                        {t.food_add_help_label_kilograms}
                                        <span className="ml-1">
                                            {t.food_add_help_label_unit_portion(<strong>kg</strong>, <strong>0.045</strong>)}
                                        </span>
                                    </li>
                                    <li>
                                        {t.food_add_help_label_item}
                                        <span className="ml-1">
                                            {t.food_add_help_label_unit_portion(
                                                <strong>{t.food_add_help_label_bars}</strong>,
                                                <strong>1</strong>
                                            )}
                                        </span>
                                    </li>
                                </ul>
                            </li>

                            <li>{t.food_add_help_label_values}</li>

                            <li>{t.food_add_help_create}</li>
                        </ol>
                    </section>

                    <section>
                        <h4>{t.food_add_help_source_title}</h4>

                        <ol>
                            <li>{t.food_add_help_source_expand(<strong>{t.food_add_search_sources}</strong>)}</li>
                            <li>{t.food_add_help_source_pick}</li>
                            <li>{t.food_add_help_source_search}</li>
                            <li>{t.food_add_help_source_review}</li>
                            <li>{t.food_add_help_source_choose(<strong>{t.food_source_choose}</strong>)}</li>
                            <li>{t.food_add_help_source_adjust}</li>
                            <li>{t.food_add_help_create}</li>
                        </ol>
                    </section>
                </HelpDetails>
            </div>

            <div className="flex flex-col gap-2">
                <div className="flex flex-row flex-wrap gap-2">
                    <div className="flex flex-col flex-auto gap-1">
                        <input
                            ref={foodRef}
                            id={nameId}
                            type="text"
                            value={tmpFood.name}
                            onInput={(e) => {
                                tmpFood.name = e.currentTarget.value;
                                clearFieldError('#/name');
                            }}
                            placeholder={t.food_name_label}
                            aria-label={t.food_name_label}
                            aria-invalid={fieldErrors.has('#/name') || undefined}
                            aria-describedby={fieldErrors.has('#/name') ? `${nameId}-error` : undefined}
                        />
                        <FieldError id={`${nameId}-error`} message={fieldErrors.get('#/name')} />
                    </div>
                    <div className="flex flex-col flex-auto max-w-32 gap-1">
                        <input
                            id={unitId}
                            type="text"
                            value={tmpFood.unit}
                            onInput={(e) => {
                                tmpFood.unit = e.currentTarget.value;
                                clearFieldError('#/unit');
                            }}
                            placeholder={t.food_unit_label}
                            aria-label={t.food_unit_label}
                            aria-invalid={fieldErrors.has('#/unit') || undefined}
                            aria-describedby={fieldErrors.has('#/unit') ? `${unitId}-error` : undefined}
                        />
                        <FieldError id={`${unitId}-error`} message={fieldErrors.get('#/unit')} />
                    </div>
                </div>
                <NumberInput
                    id={portionId}
                    className="w-full"
                    innerClassName="w-full"
                    min={0}
                    label={t.common_portion}
                    value={tmpFood.portion}
                    invalid={fieldErrors.has('#/portion')}
                    errorId={`${portionId}-error`}
                    onValueChange={(portion: number) => {
                        tmpFood.portion = portion;
                        clearFieldError('#/portion');
                        render();
                    }}
                />
                <FieldError id={`${portionId}-error`} message={fieldErrors.get('#/portion')} />
            </div>

            <div className="flex flex-wrap flex-col sm:flex-row justify-evenly gap-2">
                <NumberInput
                    className="flex-1 flex-grow"
                    innerClassName="w-full min-w-12"
                    label={t.common_fat}
                    min={0}
                    precision={4}
                    value={tmpFood.fat}
                    onValueChange={(fat: number) => {
                        tmpFood.fat = fat;
                        render();
                    }}
                />
                <NumberInput
                    className="flex-1 flex-grow"
                    innerClassName="w-full min-w-12"
                    label={t.common_carb}
                    min={0}
                    precision={4}
                    value={tmpFood.carb}
                    onValueChange={(carb: number) => {
                        tmpFood.carb = carb;
                        render();
                    }}
                />
                <NumberInput
                    className="flex-1 flex-grow"
                    innerClassName="w-full min-w-12"
                    label={t.common_fibre}
                    min={0}
                    precision={4}
                    value={tmpFood.fibre}
                    onValueChange={(fibre: number) => {
                        tmpFood.fibre = fibre;
                        render();
                    }}
                />
                <NumberInput
                    className="flex-1 flex-grow"
                    innerClassName="w-full min-w-12"
                    label={t.common_protein}
                    min={0}
                    precision={4}
                    value={tmpFood.protein}
                    onValueChange={(protein: number) => {
                        tmpFood.protein = protein;
                        render();
                    }}
                />
            </div>

            <label className="flex flex-col gap-1">
                {t.food_note}
                <textarea
                    rows={2}
                    value={tmpFood.note}
                    placeholder={t.food_note_placeholder}
                    onInput={(e) => {
                        tmpFood.note = e.currentTarget.value;
                    }}
                />
            </label>

            <ErrorDiv errorMsg={errorMsg} />

            <details className="w-full">
                <summary className="cursor-pointer">{t.food_add_search_sources}</summary>

                <div class="w-full pt-2">
                    {dataSources !== null && dataSources.length > 0 ? (
                        <FoodSearchPanel dataSources={dataSources} doRefresh={doRefresh} onChooseFood={onChooseFood} />
                    ) : (
                        t.food_add_no_sources
                    )}
                </div>
            </details>
        </EditorDialog>
    );
}
