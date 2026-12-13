import {useState, useRef, useId} from 'preact/hooks';
import {EditorDialog} from '../../components/editor_dialog';
import {TblUser, TblUserFood} from '../../api/types';
import {DropdownButton} from '../../components/drop_down_button';
import {DoRender} from '../../hooks/doRender';
import {CalculateCalories, Str2CalorieFormula} from '../../utils/calories';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {FieldError} from '../../components/field_error';
import {ApiError} from '../../api/api';
import {NumberInput} from '../../components/number_input';
import {CopyText} from '../../utils/clipboard';
import {FoodText} from './food_text';
import {messages as t} from '@i18n';

type FoodEditPanelProps = {
    user: TblUser;
    food: TblUserFood;
    // Saves the food; rejects with an ApiError when the server refuses it.
    updateFood: (_food: TblUserFood) => Promise<void>;
    deleteFood?: (food: TblUserFood) => void;
    copyFood?: (food: TblUserFood) => void;
};

export const FoodEditPanel = ({user, food, updateFood, copyFood, deleteFood}: FoodEditPanelProps) => {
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
    const [showUpdatePanel, setShowUpdatePanel] = useState<boolean>(false);
    const [portion, setPortion] = useState<number>(food.portion);
    const tmpFood = useRef<TblUserFood>({...food});

    const render = DoRender();

    const onEditClicked = () => {
        tmpFood.current = {
            id: food.id,
            user_id: food.user_id,
            name: food.name,
            unit: food.unit,
            note: food.note,
            fat: food.fat * portion,
            carb: food.carb * portion,
            fibre: food.fibre * portion,
            protein: food.protein * portion,
            portion,
        };
        setShowUpdatePanel(true);
    };

    const onCancelClick = () => {
        setShowUpdatePanel(false);
        setErrorMsg(null);
        setFieldErrors(new Map());
    };

    const onSaveClick = () => {
        // aria-disabled rather than disabled while saving, so the button keeps focus for keyboard users.
        if (saving) {
            return;
        }
        setErrorMsg(null);
        setFieldErrors(new Map());
        setSaving(true);

        const newFood = {...food, ...tmpFood.current};
        newFood.name = newFood.name.trim();
        newFood.unit = newFood.unit.trim();
        newFood.note = newFood.note.trim();

        updateFood(newFood)
            .then(() => setShowUpdatePanel(false))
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

    return (
        <div className="w-full surface-1 flex flex-col gap-2">
            <div className="w-full flex flex-col gap-2">
                <div className="w-full flex flex-row">
                    <div className="w-full flex flex-col">
                        <h2>{food.name}</h2>
                        {food.note && <small className="word-break-word whitespace-pre-line">{food.note}</small>}
                    </div>
                    <DropdownButton
                        ariaLabel={t.common_actions_for(food.name)}
                        actions={[
                            {
                                label: t.common_duplicate,
                                onClick: () => {
                                    if (copyFood) {
                                        copyFood({
                                            id: food.id,
                                            user_id: food.user_id,
                                            name: food.name,
                                            unit: food.unit,
                                            note: food.note,
                                            fat: food.fat * portion,
                                            carb: food.carb * portion,
                                            fibre: food.fibre * portion,
                                            protein: food.protein * portion,
                                            portion,
                                        });
                                    }
                                },
                            },
                            {label: t.common_edit, onClick: onEditClicked},
                            {label: t.common_copy_as_text, onClick: () => void CopyText(FoodText(user, food, portion))},
                            {
                                label: t.common_delete,

                                dangerous: true,
                                onClick: () => {
                                    if (deleteFood) {
                                        deleteFood(food);
                                    }
                                },
                            },
                        ]}
                    />
                </div>
                <div className="w-full flex flex-row items-center justify-between">
                    <NumberInput innerClassName="w-24" label={food.unit} min={0} value={portion} onValueChange={setPortion} />
                    <span>
                        {t.food_calories(
                            CalculateCalories(
                                food.protein * portion,
                                (food.carb - food.fibre) * portion,
                                food.fibre * portion,
                                food.fat * portion,
                                Str2CalorieFormula(user.caloric_calc_method)
                            ).toFixed(1)
                        )}
                    </span>
                </div>
            </div>
            <div class="w-full">
                <div class="flex flex-col gap-2 sm:hidden">
                    <div class="flex justify-between">
                        <span>{t.common_fat}</span>
                        <span>{(food.fat * portion).toFixed(3)}</span>
                    </div>
                    <div class="flex justify-between">
                        <span>{t.common_carbs}</span>
                        <span>{(food.carb * portion).toFixed(3)}</span>
                    </div>
                    <div class="flex justify-between">
                        <span>{t.common_fibre}</span>
                        <span>{(food.fibre * portion).toFixed(3)}</span>
                    </div>
                    <div class="flex justify-between">
                        <span>{t.common_protein}</span>
                        <span>{(food.protein * portion).toFixed(3)}</span>
                    </div>
                </div>

                <div class="hidden sm:flex flex-col gap-1 w-full">
                    <div class="flex w-full">
                        <small class="flex-1">{t.common_fat}</small>
                        <small class="flex-1">{t.common_carbs}</small>
                        <small class="flex-1">{t.common_fibre}</small>
                        <small class="flex-1">{t.common_protein}</small>
                    </div>

                    <div class="flex w-full">
                        <div class="flex-1">{(food.fat * portion).toFixed(3)}</div>
                        <div class="flex-1">{(food.carb * portion).toFixed(3)}</div>
                        <div class="flex-1">{(food.fibre * portion).toFixed(3)}</div>
                        <div class="flex-1">{(food.protein * portion).toFixed(3)}</div>
                    </div>
                </div>
            </div>

            {showUpdatePanel && (
                <EditorDialog
                    title={t.food_edit_title}
                    saveLabel={t.common_save}
                    saving={saving}
                    onSave={onSaveClick}
                    onClose={onCancelClick}
                >
                    <label className="flex flex-col gap-1">
                        {t.common_name}
                        <input
                            id={nameId}
                            type="text"
                            onInput={(e) => {
                                tmpFood.current.name = e.currentTarget.value;
                                clearFieldError('#/name');
                            }}
                            value={tmpFood.current.name}
                            aria-invalid={fieldErrors.has('#/name') || undefined}
                            aria-describedby={fieldErrors.has('#/name') ? `${nameId}-error` : undefined}
                        />
                    </label>
                    <FieldError id={`${nameId}-error`} message={fieldErrors.get('#/name')} />
                    <div className="grid grid-cols-2 gap-2">
                        <div className="flex flex-col gap-1">
                            <label className="flex flex-col gap-1">
                                {t.common_unit}
                                {/* Read-only: past meals are in this unit, so another unit is another food. */}
                                <input
                                    id={unitId}
                                    type="text"
                                    readOnly
                                    className="opacity-60"
                                    value={tmpFood.current.unit}
                                    aria-invalid={fieldErrors.has('#/unit') || undefined}
                                    aria-describedby={
                                        fieldErrors.has('#/unit') ? `${unitId}-hint ${unitId}-error` : `${unitId}-hint`
                                    }
                                />
                            </label>
                            <FieldError id={`${unitId}-error`} message={fieldErrors.get('#/unit')} />
                        </div>
                        <div className="flex flex-col gap-1 justify-end">
                            <NumberInput
                                id={portionId}
                                innerClassName="w-full"
                                label={t.common_portion}
                                value={tmpFood.current.portion}
                                invalid={fieldErrors.has('#/portion')}
                                errorId={`${portionId}-error`}
                                onValueChange={(p: number) => {
                                    tmpFood.current.portion = p;
                                    clearFieldError('#/portion');
                                    render();
                                }}
                            />
                            <FieldError id={`${portionId}-error`} message={fieldErrors.get('#/portion')} />
                        </div>
                    </div>
                    <small id={`${unitId}-hint`}>{t.food_edit_unit_fixed}</small>
                    <h3>{t.food_nutrients_per_portion}</h3>
                    <p>
                        <small>{t.food_edit_updates_meals}</small>
                    </p>
                    <div className="grid grid-cols-2 gap-2">
                        <NumberInput
                            innerClassName="w-full"
                            label={t.common_fat}
                            value={tmpFood.current.fat}
                            precision={3}
                            onValueChange={(fat: number) => {
                                tmpFood.current.fat = fat;
                                render();
                            }}
                        />
                        <NumberInput
                            innerClassName="w-full"
                            label={t.common_carb}
                            value={tmpFood.current.carb}
                            precision={3}
                            onValueChange={(carb: number) => {
                                tmpFood.current.carb = carb;
                                render();
                            }}
                        />
                        <NumberInput
                            innerClassName="w-full"
                            label={t.common_fibre}
                            value={tmpFood.current.fibre}
                            precision={3}
                            onValueChange={(fibre: number) => {
                                tmpFood.current.fibre = fibre;
                                render();
                            }}
                        />
                        <NumberInput
                            innerClassName="w-full"
                            label={t.common_protein}
                            value={tmpFood.current.protein}
                            precision={3}
                            onValueChange={(protein: number) => {
                                tmpFood.current.protein = protein;
                                render();
                            }}
                        />
                    </div>
                    <label className="flex flex-col gap-1">
                        {t.food_note}
                        <textarea
                            rows={4}
                            value={tmpFood.current.note}
                            placeholder={t.food_note_placeholder}
                            onInput={(e) => {
                                tmpFood.current.note = e.currentTarget.value;
                            }}
                        />
                    </label>
                    <ErrorDiv errorMsg={errorMsg} />
                </EditorDialog>
            )}
        </div>
    );
};
