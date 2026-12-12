import {useId, useMemo, useRef, useState} from 'preact/hooks';
import {EditorDialog} from '../../components/editor_dialog';
import {HelpDetails} from '../../components/help_details';
import {TblUserExercise, TblUserPlan, TblUserWorkout} from '../../api/types';
import {NumberInput} from '../../components/number_input';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {FieldError} from '../../components/field_error';
import {ApiError} from '../../api/api';
import {Icon} from '../../components/icons';
import {UnitLabel} from '../../utils/workout_units';
import {ParseStructure, TargetText, WorkoutStructure} from './structure';
import {
    ApplyPlanRules,
    EmptyPlanStructure,
    FillPlanRow,
    ParsePlanStructure,
    PLAN_MAX_WEEKS,
    PercentWeight,
    PLAN_MAX_WEIGHT_PCT,
    PlanChanged,
    PlanField,
    PlanRow,
    PlanRuleProjection,
    PlanRows,
    PlanSlot,
    PlanStructure,
    PlanStructureAt,
    PlanTM,
    PlanTMOf,
    PlanValue,
    PlanWeightedExercises,
    PlanWeightPct,
    SetPlanRule,
    SetPlanTM,
    SetPlanValue,
    SetPlanWeightPct,
    StringifyPlanStructure,
} from './plan';
import {DoubleProgression, FIVE_THREE_ONE_SETS, FiveThreeOne, LinearWeights} from './plan_templates';
import {PlanRule, PlanRuleKind} from './plan_rules';
import {messages as t} from '@i18n';

type PlanBuilderPanelProps = {
    workouts: TblUserWorkout[];
    exercises: TblUserExercise[];
    title: string;
    submitLabel: string;
    initial?: TblUserPlan;
    // Saves; rejects with an ApiError when the server refuses it.
    onSubmit: (p: TblUserPlan) => Promise<void>;
    onCancel: () => void;
};

const move = <T,>(arr: T[], i: number, dir: -1 | 1): T[] => {
    const j = i + dir;
    if (j < 0 || j >= arr.length) {
        return arr;
    }
    const out = [...arr];
    [out[i], out[j]] = [out[j], out[i]];
    return out;
};

// The fields a plan week can change for a step of each kind.
const fieldsOf = (r: PlanRow): PlanField[] => {
    switch (r.kind) {
        case 'timed':
            return ['rounds', 'seconds'];
        case 'reps':
            return ['rounds', 'reps'];
        case 'weighted':
            return ['rounds', 'reps', 'weight'];
        case 'distance':
            return ['rounds', 'distance'];
    }
};

const FIELD_LABELS: Record<PlanField, string> = {
    rounds: t.workout_rounds,
    seconds: t.workout_seconds,
    reps: t.workout_reps,
    weight: t.workout_weight,
    distance: t.workout_distance,
};

// One step's targets in a week, e.g. "3 x 5 x 100 kg": rounds first when there are more than one,
// and the percent of the training max when the weight is given as one.
const cellText = (s: WorkoutStructure, r: PlanRow, pct: number | undefined): string => {
    const set = s.sets[r.setIdx];
    const target = TargetText(r.kind, set.steps[r.stepIdx]);
    const text = set.rounds > 1 ? `${set.rounds} x ${target}` : target;
    return pct === undefined ? text : t.plan_pct_cell(text, pct);
};

type WeightFieldProps = {
    structure: WorkoutStructure;
    slot: PlanSlot;
    week: number;
    row: PlanRow;
    name: string;
    tms: PlanTM[];
    onChange: (slot: PlanSlot) => void;
};

// The weight of one step in a week, typed as a number or as a percent of the training max.
function WeightField({structure, slot, week, row, name, tms, onChange}: WeightFieldProps) {
    const at = PlanStructureAt(structure, slot, week, tms);
    const step = at.sets[row.setIdx].steps[row.stepIdx];
    const pct = PlanWeightPct(slot, week, row);
    const tm = PlanTMOf(tms, row.exercise_id);
    const unit = UnitLabel(step.unit);

    const onModeChange = (toPct: boolean) => {
        if (toPct) {
            const tmWeight = PercentWeight(tm, 100, step.unit);
            const start = tmWeight ? Math.round((step.weight / tmWeight) * 100) : 100;
            onChange(SetPlanWeightPct(slot, week, row, Math.min(start, PLAN_MAX_WEIGHT_PCT)));
        } else {
            onChange(SetPlanValue(structure, slot, week, row, 'weight', step.weight, tms));
        }
    };

    return (
        <div className="flex flex-wrap items-end gap-2">
            {pct === undefined ? (
                <NumberInput
                    label={`${FIELD_LABELS.weight} (${unit})`}
                    ariaLabel={`${name} ${FIELD_LABELS.weight}`}
                    min={0}
                    precision={2}
                    value={step.weight}
                    onValueChange={(v) => onChange(SetPlanValue(structure, slot, week, row, 'weight', v, tms))}
                />
            ) : (
                <NumberInput
                    label={t.plan_weight_pct}
                    ariaLabel={`${name} ${t.plan_weight_pct}`}
                    min={0}
                    max={PLAN_MAX_WEIGHT_PCT}
                    precision={1}
                    value={pct}
                    onValueChange={(v) => onChange(SetPlanWeightPct(slot, week, row, v))}
                />
            )}
            <select
                aria-label={t.plan_weight_as(name)}
                value={pct === undefined ? 'abs' : 'pct'}
                onChange={(e) => onModeChange(e.currentTarget.value === 'pct')}
            >
                <option value="abs">{unit}</option>
                <option value="pct">{t.plan_pct_of_tm}</option>
            </select>
            {pct !== undefined && <small>{tm ? t.plan_pct_result(`${step.weight} ${unit}`) : t.plan_no_tm}</small>}
        </div>
    );
}

type RowFillProps = {
    structure: WorkoutStructure;
    slot: PlanSlot;
    row: PlanRow;
    week: number;
    name: string;
    weeks: number;
    tms: PlanTM[];
    onChange: (slot: PlanSlot) => void;
};

type FillPattern = 'linear' | 'double' | 'fivethreeone';

// Fills the reps and weight of one row from week on with a pattern; earlier weeks are kept.
function RowFill({structure, slot, row, week, name, weeks, tms, onChange}: RowFillProps) {
    const saved = PlanStructureAt(structure, slot, week, tms).sets[row.setIdx].steps[row.stepIdx];
    const unit = UnitLabel(saved.unit);
    const defaultStep = saved.unit === 'lb' ? 5 : 2.5;
    const count = weeks - week + 1;
    const [pattern, setPattern] = useState<FillPattern>('linear');
    const [start, setStart] = useState<number>(saved.weight);
    const [step, setStep] = useState<number>(defaultStep);
    const [minReps, setMinReps] = useState<number>(saved.reps);
    const [maxReps, setMaxReps] = useState<number>(saved.reps + 4);
    const detailsRef = useRef<HTMLDetailsElement>(null);

    // 5/3/1 fills the first steps of the exercise, one per set, so it is offered on the first.
    const sameExercise = PlanRows(structure).filter((x) => x.exercise_id === row.exercise_id && x.nth <= FIVE_THREE_ONE_SETS);
    const offer531 = row.nth === 1;
    const can531 = sameExercise.length === FIVE_THREE_ONE_SETS;
    const canFill = pattern !== 'fivethreeone' || can531;

    const onFill = () => {
        if (!canFill) {
            return;
        }
        if (pattern === 'fivethreeone') {
            const weeksTargets = FiveThreeOne(count);
            onChange(
                sameExercise.reduce(
                    (acc, r, k) =>
                        FillPlanRow(
                            structure,
                            acc,
                            r,
                            weeksTargets.map((w) => w[k]),
                            tms,
                            week
                        ),
                    slot
                )
            );
        } else {
            const targets =
                pattern === 'linear'
                    ? LinearWeights(start, step, count)
                    : DoubleProgression(start, step, minReps, maxReps, count);
            onChange(FillPlanRow(structure, slot, row, targets, tms, week));
        }
        if (detailsRef.current) {
            detailsRef.current.open = false;
        }
    };

    const field = (label: string) => t.plan_fill_field(name, label);

    return (
        <details ref={detailsRef} className="flex flex-col gap-2">
            <summary>{t.plan_fill_weeks(week)}</summary>
            <div className="flex flex-col gap-2">
                <label className="flex flex-col gap-1">
                    {t.plan_fill_pattern}
                    <select
                        className="self-start"
                        aria-label={field(t.plan_fill_pattern)}
                        value={pattern}
                        onChange={(e) => setPattern(e.currentTarget.value as FillPattern)}
                    >
                        <option value="linear">{t.plan_fill_linear}</option>
                        <option value="double">{t.plan_fill_double}</option>
                        {offer531 && <option value="fivethreeone">{t.plan_fill_531}</option>}
                    </select>
                </label>
                <small>
                    {pattern === 'linear'
                        ? t.plan_fill_help_linear(week)
                        : pattern === 'double'
                          ? t.plan_fill_help_double
                          : t.plan_fill_help_531}
                </small>
                {pattern === 'fivethreeone' && !can531 && <small>{t.plan_fill_531_needs_sets}</small>}
                {pattern === 'fivethreeone' && can531 && !PlanTMOf(tms, row.exercise_id) && <small>{t.plan_fill_needs_tm}</small>}
                <div className="flex flex-wrap items-end gap-2" hidden={pattern === 'fivethreeone'}>
                    <NumberInput
                        label={`${t.plan_fill_start_weight} (${unit})`}
                        ariaLabel={field(t.plan_fill_start_weight)}
                        min={0}
                        precision={2}
                        value={start}
                        onValueChange={setStart}
                    />
                    {pattern === 'double' && (
                        <>
                            <NumberInput
                                label={t.plan_fill_fewest_reps}
                                ariaLabel={field(t.plan_fill_fewest_reps)}
                                min={1}
                                precision={0}
                                value={minReps}
                                onValueChange={setMinReps}
                            />
                            <NumberInput
                                label={t.plan_fill_most_reps}
                                ariaLabel={field(t.plan_fill_most_reps)}
                                min={1}
                                precision={0}
                                value={maxReps}
                                onValueChange={setMaxReps}
                            />
                        </>
                    )}
                    <NumberInput
                        label={`${pattern === 'linear' ? t.plan_fill_add_each_week : t.plan_fill_add_weight} (${unit})`}
                        ariaLabel={field(pattern === 'linear' ? t.plan_fill_add_each_week : t.plan_fill_add_weight)}
                        min={0}
                        precision={2}
                        value={step}
                        onValueChange={setStep}
                    />
                </div>
                <small>{t.plan_fill_replaces(week)}</small>
                <button className="self-start" disabled={!canFill} onClick={onFill}>
                    {t.plan_fill_apply}
                </button>
            </div>
        </details>
    );
}

type SlotWeekProps = {
    slot: PlanSlot;
    slotIdx: number;
    week: number;
    weeks: number;
    tms: PlanTM[];
    rules: PlanRule[];
    slotExercises: Array<Set<number>>;
    workout: TblUserWorkout | undefined;
    exerciseMap: Map<number, TblUserExercise>;
    onChange: (slot: PlanSlot) => void;
};

// The targets of one plan workout in one week, editable.
function SlotWeek({slot, slotIdx, week, weeks, tms, rules, slotExercises, workout, exerciseMap, onChange}: SlotWeekProps) {
    const structure = useMemo(() => (workout ? ParseStructure(workout.structure) : null), [workout]);
    const title = `${slotIdx + 1}. ${workout ? workout.name : t.plan_deleted_workout}`;

    if (structure === null) {
        return (
            <div className="surface-2 flex flex-col gap-2">
                <h3 className="word-break-word">{title}</h3>
            </div>
        );
    }

    const rows = PlanRows(structure);
    const at = PlanStructureAt(structure, slot, week, tms);
    const projected = ApplyPlanRules(at, PlanRuleProjection(rules, slotExercises, week, slotIdx));

    return (
        <div className="surface-2 flex flex-col gap-2">
            <h3 className="word-break-word">{title}</h3>
            {rows.length === 0 && <small>{t.plan_no_steps}</small>}
            {rows.map((r) => {
                const ex = exerciseMap.get(r.exercise_id);
                const name = ex ? ex.name : t.workout_deleted_exercise;
                const step = at.sets[r.setIdx].steps[r.stepIdx];
                const changed = fieldsOf(r).some((f) => PlanChanged(structure, slot, week, r, f));
                return (
                    <div
                        key={`${r.exercise_id}-${r.nth}`}
                        role="group"
                        aria-label={name}
                        className="surface-3 flex flex-col gap-2"
                    >
                        <h4 className="word-break-word">{name}</h4>
                        <div className="flex flex-wrap items-center gap-2">
                            {fieldsOf(r).map((f) =>
                                f === 'weight' ? (
                                    <WeightField
                                        key={f}
                                        structure={structure}
                                        slot={slot}
                                        week={week}
                                        row={r}
                                        name={name}
                                        tms={tms}
                                        onChange={onChange}
                                    />
                                ) : (
                                    <NumberInput
                                        key={f}
                                        label={
                                            f === 'distance' ? `${FIELD_LABELS[f]} (${UnitLabel(step.unit)})` : FIELD_LABELS[f]
                                        }
                                        ariaLabel={`${name} ${FIELD_LABELS[f]}`}
                                        min={f === 'rounds' || f === 'reps' || f === 'seconds' ? 1 : 0}
                                        precision={f === 'distance' ? 2 : 0}
                                        value={PlanValue(at, r, f)}
                                        onValueChange={(v) => onChange(SetPlanValue(structure, slot, week, r, f, v, tms))}
                                    />
                                )
                            )}
                        </div>
                        {changed && <small>{t.plan_changed_this_week}</small>}
                        {r.kind === 'weighted' && rules.some((x) => x.exercise_id === r.exercise_id) && (
                            <small>{t.plan_auto_preview(cellText(projected, r, undefined))}</small>
                        )}
                        {r.kind === 'weighted' && (
                            <RowFill
                                key={week}
                                structure={structure}
                                slot={slot}
                                row={r}
                                week={week}
                                name={name}
                                weeks={weeks}
                                tms={tms}
                                onChange={onChange}
                            />
                        )}
                    </div>
                );
            })}
        </div>
    );
}

type TrainingMaxesProps = {
    plan: PlanStructure;
    workoutMap: Map<number, TblUserWorkout>;
    exerciseMap: Map<number, TblUserExercise>;
    onChange: (tms: PlanTM[]) => void;
};

// The training max of each exercise with a weighted step in the plan. 0 means none.
function TrainingMaxes({plan, workoutMap, exerciseMap, onChange}: TrainingMaxesProps) {
    const id = useId();
    const rows = PlanWeightedExercises(plan, workoutMap);
    if (rows.length === 0) {
        return null;
    }
    return (
        <div role="group" aria-labelledby={id} className="flex flex-col gap-2">
            <h3 id={id}>{t.plan_training_maxes}</h3>
            <small>{t.plan_tm_hint}</small>
            {rows.map((r) => {
                const name = exerciseMap.get(r.exercise_id)?.name ?? t.workout_deleted_exercise;
                const tm = PlanTMOf(plan.tms, r.exercise_id);
                const unit = tm?.unit ?? (r.unit === 'lb' ? 'lb' : 'kg');
                return (
                    <div key={r.exercise_id} className="flex flex-wrap items-end gap-2">
                        <NumberInput
                            label={`${name} (${UnitLabel(unit)})`}
                            ariaLabel={t.plan_tm_label(name)}
                            min={0}
                            precision={2}
                            value={tm?.weight ?? 0}
                            onValueChange={(v) =>
                                onChange(
                                    v > 0
                                        ? SetPlanTM(plan.tms, {...tm, exercise_id: r.exercise_id, weight: v, unit})
                                        : plan.tms.filter((x) => x.exercise_id !== r.exercise_id)
                                )
                            }
                        />
                        {plan.repeat && tm && (
                            <NumberInput
                                label={`${t.plan_tm_step} (${UnitLabel(unit)})`}
                                ariaLabel={t.plan_tm_step_label(name)}
                                min={0}
                                precision={2}
                                value={tm.step ?? 0}
                                onValueChange={(v) => onChange(SetPlanTM(plan.tms, {...tm, step: v}))}
                            />
                        )}
                    </div>
                );
            })}
        </div>
    );
}

type ProgressionRulesProps = {
    plan: PlanStructure;
    workoutMap: Map<number, TblUserWorkout>;
    exerciseMap: Map<number, TblUserExercise>;
    onChange: (rules: PlanRule[]) => void;
};

// The progression rule of each exercise with a weighted step in the plan.
function ProgressionRules({plan, workoutMap, exerciseMap, onChange}: ProgressionRulesProps) {
    const id = useId();
    const rows = PlanWeightedExercises(plan, workoutMap);
    if (rows.length === 0) {
        return null;
    }
    return (
        <div role="group" aria-labelledby={id} className="flex flex-col gap-2">
            <h3 id={id}>{t.plan_progression}</h3>
            <small>{t.plan_rule_hint}</small>
            {rows.map((r) => {
                const name = exerciseMap.get(r.exercise_id)?.name ?? t.workout_deleted_exercise;
                const rule = plan.rules.find((x) => x.exercise_id === r.exercise_id);
                const unit = rule?.unit ?? (r.unit === 'lb' ? 'lb' : 'kg');
                const set = (next: PlanRule | undefined) => onChange(SetPlanRule(plan.rules, r.exercise_id, next));
                const onKind = (kind: PlanRuleKind | '') => {
                    if (kind === '') {
                        set(undefined);
                        return;
                    }
                    const step = rule?.step ?? (unit === 'lb' ? 5 : 2.5);
                    set(
                        kind === 'double'
                            ? {
                                  exercise_id: r.exercise_id,
                                  kind,
                                  step,
                                  unit,
                                  min_reps: rule?.min_reps ?? 8,
                                  max_reps: rule?.max_reps ?? 12,
                              }
                            : {exercise_id: r.exercise_id, kind, step, unit}
                    );
                };
                return (
                    <div key={r.exercise_id} className="flex flex-wrap items-end gap-2">
                        <label className="flex flex-col gap-1">
                            {name}
                            <select
                                aria-label={t.plan_rule_label(name)}
                                value={rule?.kind ?? ''}
                                onChange={(e) => onKind(e.currentTarget.value as PlanRuleKind | '')}
                            >
                                <option value="">{t.plan_rule_none}</option>
                                <option value="linear">{t.plan_rule_linear}</option>
                                <option value="double">{t.plan_fill_double}</option>
                            </select>
                        </label>
                        {rule?.kind === 'double' && (
                            <>
                                <NumberInput
                                    label={t.plan_fill_fewest_reps}
                                    ariaLabel={t.plan_fill_field(name, t.plan_fill_fewest_reps)}
                                    min={1}
                                    precision={0}
                                    value={rule.min_reps ?? 1}
                                    onValueChange={(v) => set({...rule, min_reps: v, max_reps: Math.max(v, rule.max_reps ?? v)})}
                                />
                                <NumberInput
                                    label={t.plan_fill_most_reps}
                                    ariaLabel={t.plan_fill_field(name, t.plan_fill_most_reps)}
                                    min={rule.min_reps ?? 1}
                                    precision={0}
                                    value={rule.max_reps ?? 1}
                                    onValueChange={(v) => set({...rule, max_reps: Math.max(v, rule.min_reps ?? 1)})}
                                />
                            </>
                        )}
                        {rule && (
                            <NumberInput
                                label={`${t.plan_rule_step} (${UnitLabel(unit)})`}
                                ariaLabel={t.plan_fill_field(name, t.plan_rule_step)}
                                min={0}
                                precision={2}
                                value={rule.step}
                                onValueChange={(v) => set({...rule, step: v})}
                            />
                        )}
                    </div>
                );
            })}
        </div>
    );
}

type WeeksTableProps = {
    plan: PlanStructure;
    slotExercises: Array<Set<number>>;
    workoutMap: Map<number, TblUserWorkout>;
    exerciseMap: Map<number, TblUserExercise>;
};

// Every target of every week, one row per exercise and one column per week.
// With auto, weights move on by the plan's rules as if every run hit its targets.
function WeeksTable({plan, slotExercises, workoutMap, exerciseMap}: WeeksTableProps) {
    const weeks = Array.from({length: plan.weeks}, (_, i) => i + 1);
    const [auto, setAuto] = useState<boolean>(true);
    const showAuto = auto && plan.rules.length > 0;
    return (
        <div className="flex flex-col gap-2">
            {plan.rules.length > 0 && (
                <label className="flex items-center gap-2">
                    <input type="checkbox" checked={auto} onChange={(e) => setAuto(e.currentTarget.checked)} />
                    {t.plan_show_auto}
                </label>
            )}
            <div className="overflow-x-auto">
                <table>
                    <thead>
                        <tr>
                            <th scope="col">{t.plan_exercise}</th>
                            {weeks.map((w) => (
                                <th key={w} scope="col">
                                    {t.plan_week(w)}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {plan.slots.flatMap((slot, slotIdx) => {
                            const workout = workoutMap.get(slot.workout_id);
                            if (!workout) {
                                return [];
                            }
                            const structure = ParseStructure(workout.structure);
                            const byWeek = weeks.map((w) => {
                                const at = PlanStructureAt(structure, slot, w, plan.tms);
                                return showAuto
                                    ? ApplyPlanRules(at, PlanRuleProjection(plan.rules, slotExercises, w, slotIdx))
                                    : at;
                            });
                            return PlanRows(structure).map((r) => (
                                <tr key={`${slotIdx}-${r.exercise_id}-${r.nth}`}>
                                    <th scope="row">
                                        {`${slotIdx + 1}. ${exerciseMap.get(r.exercise_id)?.name ?? t.workout_deleted_exercise}`}
                                    </th>
                                    {byWeek.map((s, i) => (
                                        <td key={i}>{cellText(s, r, PlanWeightPct(slot, i + 1, r))}</td>
                                    ))}
                                </tr>
                            ));
                        })}
                    </tbody>
                </table>
            </div>
        </div>
    );
}

export function PlanBuilderPanel(p: PlanBuilderPanelProps) {
    const [name, setName] = useState<string>(p.initial?.name ?? '');
    const [note, setNote] = useState<string>(p.initial?.note ?? '');
    const [plan, setPlan] = useState<PlanStructure>(() =>
        p.initial ? ParsePlanStructure(p.initial.structure) : EmptyPlanStructure()
    );
    const [week, setWeek] = useState<number>(1);
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [nameError, setNameError] = useState<string | undefined>(undefined);
    const [saving, setSaving] = useState<boolean>(false);
    const nameId = `${useId()}-name`;
    const workoutsId = useId();

    const workoutMap = useMemo(() => new Map(p.workouts.map((w) => [w.id, w])), [p.workouts]);
    const exerciseMap = useMemo(() => new Map(p.exercises.map((e) => [e.id, e])), [p.exercises]);
    // The weighted exercises of each workout of the plan, to preview its rules.
    const slotExercises = useMemo(
        () =>
            plan.slots.map((slot) => {
                const w = workoutMap.get(slot.workout_id);
                const rows = w ? PlanRows(ParseStructure(w.structure)) : [];
                return new Set(rows.filter((r) => r.kind === 'weighted').map((r) => r.exercise_id));
            }),
        [plan.slots, workoutMap]
    );

    // The week being edited stays inside the plan when weeks shrink.
    const shownWeek = Math.min(week, plan.weeks);

    const updateSlots = (fn: (slots: PlanSlot[]) => PlanSlot[]) => setPlan((s) => ({...s, slots: fn(s.slots)}));

    const onSaveClick = () => {
        if (saving) {
            return;
        }
        setErrorMsg(null);
        setNameError(undefined);
        setSaving(true);

        p.onSubmit({
            id: p.initial?.id ?? 0,
            user_id: 0,
            name: name.trim(),
            note,
            structure: StringifyPlanStructure(plan, (id) =>
                PlanWeightedExercises(plan, workoutMap).some((x) => x.exercise_id === id)
            ),
            week: p.initial?.week ?? 1,
            slot: p.initial?.slot ?? 1,
        })
            .catch((e: unknown) => {
                if (!(e instanceof ApiError)) {
                    setErrorMsg(e instanceof Error ? e : String(e));
                    return;
                }
                const fieldError = e.fieldErrors().get('#/name');
                setNameError(fieldError);
                setErrorMsg(e);
                if (fieldError !== undefined) {
                    document.getElementById(nameId)?.focus();
                }
            })
            .finally(() => setSaving(false));
    };

    const workoutOptions = p.workouts.map((w) => (
        <option key={w.id} value={w.id}>
            {w.name}
        </option>
    ));

    return (
        <EditorDialog title={p.title} saveLabel={p.submitLabel} saving={saving} onSave={onSaveClick} onClose={p.onCancel}>
            <HelpDetails summary={t.plan_how_to}>
                <p>{t.plan_help_intro}</p>
                <p>{t.plan_help_weeks}</p>
                <p>{t.plan_help_runs}</p>
                <p>{t.plan_help_tm}</p>
                <p>{t.plan_help_repeat}</p>
                <p>{t.plan_help_rules}</p>
            </HelpDetails>

            <div className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                    <input
                        className="w-full"
                        type="text"
                        id={nameId}
                        value={name}
                        onInput={(e) => {
                            setName(e.currentTarget.value);
                            setNameError(undefined);
                        }}
                        placeholder={t.plan_name_placeholder}
                        aria-label={t.plan_name}
                        aria-invalid={nameError !== undefined || undefined}
                        aria-describedby={nameError !== undefined ? `${nameId}-error` : undefined}
                    />
                    <FieldError id={`${nameId}-error`} message={nameError} />

                    <label className="flex flex-col gap-1">
                        {t.workout_note}
                        <textarea
                            rows={2}
                            value={note}
                            placeholder={t.plan_note_placeholder}
                            onInput={(e) => setNote(e.currentTarget.value)}
                        />
                    </label>

                    <label className="flex flex-col gap-1">
                        {t.plan_weeks}
                        <NumberInput
                            className="self-start"
                            min={1}
                            max={PLAN_MAX_WEEKS}
                            precision={0}
                            value={plan.weeks}
                            onValueChange={(v) => setPlan((s) => ({...s, weeks: v}))}
                        />
                    </label>

                    <label className="flex items-center gap-2">
                        <input
                            type="checkbox"
                            checked={plan.repeat}
                            onChange={(e) => {
                                const repeat = e.currentTarget.checked;
                                setPlan((s) => ({...s, repeat}));
                            }}
                        />
                        {t.plan_repeat}
                    </label>
                </div>

                <div role="group" aria-labelledby={workoutsId} className="flex flex-col gap-2">
                    {/* Captions the list of fields below, so it labels the group rather than one field. */}
                    <label id={workoutsId}>{t.plan_workouts}</label>
                    {plan.slots.map((slot, i) => (
                        <div key={i} className="flex items-center gap-2">
                            <select
                                className="flex-1 min-w-0"
                                aria-label={t.plan_slot_label(i + 1)}
                                value={slot.workout_id}
                                onChange={(e) => {
                                    const id = Number(e.currentTarget.value);
                                    // Changes name the old workout's exercises, so they go with it.
                                    updateSlots((ss) => ss.map((x, j) => (j === i ? {workout_id: id, changes: []} : x)));
                                }}
                            >
                                {!workoutMap.has(slot.workout_id) && (
                                    <option value={slot.workout_id}>{t.plan_deleted_workout}</option>
                                )}
                                {workoutOptions}
                            </select>
                            <button
                                disabled={i === 0}
                                aria-label={t.plan_move_slot_up(i + 1)}
                                onClick={() => updateSlots((ss) => move(ss, i, -1))}
                            >
                                <Icon name="keyboardArrowUp" size="1lh" />
                            </button>
                            <button
                                disabled={i === plan.slots.length - 1}
                                aria-label={t.plan_move_slot_down(i + 1)}
                                onClick={() => updateSlots((ss) => move(ss, i, 1))}
                            >
                                <Icon name="keyboardArrowDown" size="1lh" />
                            </button>
                            <button
                                className="btn-outlined-error"
                                aria-label={t.plan_remove_slot(i + 1)}
                                onClick={() => updateSlots((ss) => ss.filter((_, j) => j !== i))}
                            >
                                <Icon name="close" size="1lh" />
                            </button>
                        </div>
                    ))}
                    {/* Always-empty last row: picking a workout here appends it. */}
                    <select
                        aria-label={t.plan_add_workout}
                        value=""
                        onChange={(e) => {
                            const id = Number(e.currentTarget.value);
                            e.currentTarget.value = '';
                            if (id > 0) {
                                updateSlots((ss) => [...ss, {workout_id: id, changes: []}]);
                            }
                        }}
                    >
                        <option value="">{t.plan_add_workout}</option>
                        {workoutOptions}
                    </select>
                </div>

                <TrainingMaxes
                    plan={plan}
                    workoutMap={workoutMap}
                    exerciseMap={exerciseMap}
                    onChange={(tms) => setPlan((s) => ({...s, tms}))}
                />

                <ProgressionRules
                    plan={plan}
                    workoutMap={workoutMap}
                    exerciseMap={exerciseMap}
                    onChange={(rules) => setPlan((s) => ({...s, rules}))}
                />

                {plan.slots.length > 0 && (
                    <div className="flex flex-col gap-2">
                        <label className="flex flex-col gap-1">
                            {t.plan_targets_for}
                            <select
                                className="self-start"
                                value={shownWeek}
                                onChange={(e) => setWeek(Number(e.currentTarget.value))}
                            >
                                {Array.from({length: plan.weeks}, (_, i) => (
                                    <option key={i} value={i + 1}>
                                        {t.plan_week(i + 1)}
                                    </option>
                                ))}
                            </select>
                        </label>
                        {plan.slots.map((slot, i) => (
                            <SlotWeek
                                key={i}
                                slot={slot}
                                slotIdx={i}
                                week={shownWeek}
                                weeks={plan.weeks}
                                tms={plan.tms}
                                rules={plan.rules}
                                slotExercises={slotExercises}
                                workout={workoutMap.get(slot.workout_id)}
                                exerciseMap={exerciseMap}
                                onChange={(next) => updateSlots((ss) => ss.map((x, j) => (j === i ? next : x)))}
                            />
                        ))}
                    </div>
                )}

                {plan.slots.length > 0 && plan.weeks > 1 && (
                    <details className="flex flex-col gap-2">
                        <summary>{t.plan_all_weeks}</summary>
                        <WeeksTable plan={plan} slotExercises={slotExercises} workoutMap={workoutMap} exerciseMap={exerciseMap} />
                    </details>
                )}
            </div>

            <ErrorDiv errorMsg={errorMsg} />
        </EditorDialog>
    );
}
