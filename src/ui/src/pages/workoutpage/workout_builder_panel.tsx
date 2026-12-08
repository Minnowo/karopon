import {useId, useMemo, useState} from 'preact/hooks';
import {EditorDialog} from '../../components/editor_dialog';
import {HelpDetails} from '../../components/help_details';
import {StepKind, StepKindValues, TblUser, TblUserExercise, TblUserWorkout, WorkoutUnit} from '../../api/types';
import {NumberInput} from '../../components/number_input';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {FieldError} from '../../components/field_error';
import {ApiError} from '../../api/api';
import {Icon} from '../../components/icons';
import {FormatDuration} from '../../utils/time';
import {StepExerciseField} from './step_exercise_field';
import {DefaultUnit, UnitLabel, UnitsFor} from '../../utils/workout_units';
import {
    CueSettings,
    EmptyStructure,
    NewWorkoutSet,
    NewWorkoutStep,
    ParseStructure,
    STEP_KIND_LABELS,
    StringifyStructure,
    WorkoutSet,
    WorkoutStep,
    WorkoutStructure,
} from './structure';
import {messages as t} from '@i18n';

type WorkoutBuilderPanelProps = {
    exercises: TblUserExercise[];
    // The user, whose preferred units new weighted and distance steps start with.
    user: TblUser;
    title: string;
    submitLabel: string;
    initial?: TblUserWorkout;
    // Saves; rejects with an ApiError when the server refuses it.
    onSubmit: (w: TblUserWorkout) => Promise<void>;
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

// Total time of timed steps and total step count, with rounds applied.
export const StructureSummary = (s: WorkoutStructure): string => {
    let ms = 0;
    let steps = 0;
    for (const b of s.sets) {
        if (steps > 0 && b.steps.length > 0) {
            ms += s.cues.betweenSetsSeconds * 1000;
        }
        steps += b.rounds * b.steps.length;
        if (b.steps.length > 0) {
            ms += (b.rounds - 1) * b.betweenRoundsSeconds * 1000;
        }
        for (const st of b.steps) {
            if (st.kind === 'timed') {
                ms += b.rounds * st.seconds * 1000;
            }
        }
    }
    return t.workout_structure_summary(steps, FormatDuration(ms));
};

type BoolCue = {[K in keyof CueSettings]: CueSettings[K] extends boolean ? K : never}[keyof CueSettings];

const CUE_OPTIONS: Array<{key: BoolCue; label: string}> = [
    {key: 'beeps', label: t.workout_cue_beeps},
    {key: 'sayStep', label: t.workout_cue_say_step},
    {key: 'sayNext', label: t.workout_cue_say_next},
    {key: 'sayCountdown', label: t.workout_cue_countdown},
    {key: 'saySetStart', label: t.workout_cue_say_set_start},
    {key: 'saySetEnd', label: t.workout_cue_say_set_end},
    {key: 'sayDone', label: t.workout_cue_say_done},
];

export function WorkoutBuilderPanel(p: WorkoutBuilderPanelProps) {
    const [name, setName] = useState<string>(p.initial?.name ?? '');
    const [note, setNote] = useState<string>(p.initial?.note ?? '');
    const soundsId = useId();
    const [structure, setStructure] = useState<WorkoutStructure>(() =>
        p.initial ? ParseStructure(p.initial.structure) : {...EmptyStructure(), sets: [NewWorkoutSet()]}
    );
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [nameError, setNameError] = useState<string | undefined>(undefined);
    const [saving, setSaving] = useState<boolean>(false);
    const nameId = `${useId()}-name`;

    const exerciseMap = useMemo(() => new Map(p.exercises.map((e) => [e.id, e])), [p.exercises]);

    const updateSets = (fn: (sets: WorkoutSet[]) => WorkoutSet[]) => setStructure((s) => ({...s, sets: fn(s.sets)}));

    const updateSet = (i: number, fn: (b: WorkoutSet) => WorkoutSet) =>
        updateSets((sets) => sets.map((b, j) => (j === i ? fn(b) : b)));

    const updateStep = (setIdx: number, stepIdx: number, patch: Partial<WorkoutStep>) =>
        updateSet(setIdx, (b) => ({...b, steps: b.steps.map((st, j) => (j === stepIdx ? {...st, ...patch} : st))}));

    const onSaveClick = () => {
        if (saving) {
            return;
        }
        setErrorMsg(null);
        setNameError(undefined);
        setSaving(true);
        const trimmedName = name.trim();

        p.onSubmit({
            id: p.initial?.id ?? 0,
            user_id: 0,
            name: trimmedName,
            note,
            structure: StringifyStructure(structure),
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

    const renderTargets = (setIdx: number, stepIdx: number, st: WorkoutStep) => {
        const kind = st.kind;
        return (
            <>
                {kind === 'timed' && (
                    <NumberInput
                        label={t.workout_seconds}
                        min={1}
                        precision={0}
                        value={st.seconds}
                        onValueChange={(v) => updateStep(setIdx, stepIdx, {seconds: v})}
                    />
                )}
                {(kind === 'reps' || kind === 'weighted') && (
                    <NumberInput
                        label={t.workout_reps}
                        min={1}
                        precision={0}
                        value={st.reps}
                        onValueChange={(v) => updateStep(setIdx, stepIdx, {reps: v})}
                    />
                )}
                {kind === 'weighted' && (
                    <NumberInput
                        label={t.workout_weight}
                        min={0}
                        precision={2}
                        value={st.weight}
                        onValueChange={(v) => updateStep(setIdx, stepIdx, {weight: v})}
                    />
                )}
                {kind === 'distance' && (
                    <NumberInput
                        label={t.workout_distance}
                        min={0}
                        precision={2}
                        value={st.distance}
                        onValueChange={(v) => updateStep(setIdx, stepIdx, {distance: v})}
                    />
                )}
                {UnitsFor(kind).length > 0 && (
                    <select
                        value={st.unit}
                        aria-label={t.common_unit}
                        onChange={(e) => updateStep(setIdx, stepIdx, {unit: e.currentTarget.value as WorkoutUnit})}
                    >
                        {UnitsFor(kind).map((u) => (
                            <option key={u} value={u}>
                                {UnitLabel(u)}
                            </option>
                        ))}
                    </select>
                )}
            </>
        );
    };

    const renderStep = (setIdx: number, stepIdx: number, st: WorkoutStep, count: number) => {
        const ex = exerciseMap.get(st.exercise_id);
        return (
            <div key={stepIdx} className="surface-3 flex flex-col gap-2">
                <div className="flex items-start gap-2">
                    <StepExerciseField
                        exercises={p.exercises}
                        currentName={ex ? ex.name : ''}
                        ariaLabel={
                            ex
                                ? t.workout_step_exercise_label(stepIdx + 1, setIdx + 1)
                                : t.workout_step_exercise_deleted_label(stepIdx + 1, setIdx + 1)
                        }
                        placeholder={ex ? t.workout_search_exercises : t.workout_deleted_exercise}
                        onPick={(e) => updateStep(setIdx, stepIdx, {exercise_id: e.id})}
                    />
                    <button
                        className="btn-outlined-error"
                        aria-label={ex ? t.workout_remove_exercise(ex.name) : t.workout_remove_step}
                        onClick={() => updateSet(setIdx, (b) => ({...b, steps: b.steps.filter((_, j) => j !== stepIdx)}))}
                    >
                        <Icon name="close" size="1lh" />
                    </button>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <select
                        value={st.kind}
                        aria-label={t.workout_step_kind}
                        onChange={(e) => {
                            const kind = e.currentTarget.value as StepKind;
                            updateStep(setIdx, stepIdx, {kind, unit: DefaultUnit(kind, p.user)});
                        }}
                    >
                        {StepKindValues.map((k) => (
                            <option key={k} value={k}>
                                {STEP_KIND_LABELS[k]}
                            </option>
                        ))}
                    </select>
                    {renderTargets(setIdx, stepIdx, st)}
                </div>

                <div className="flex justify-end gap-2">
                    <button
                        aria-label={ex ? t.workout_duplicate_exercise(ex.name) : t.workout_duplicate_step}
                        onClick={() =>
                            updateSet(setIdx, (b) => ({
                                ...b,
                                steps: [...b.steps.slice(0, stepIdx + 1), {...st}, ...b.steps.slice(stepIdx + 1)],
                            }))
                        }
                    >
                        {t.common_duplicate}
                    </button>
                    <button
                        disabled={stepIdx === 0}
                        aria-label={t.workout_move_step_up}
                        onClick={() => updateSet(setIdx, (b) => ({...b, steps: move(b.steps, stepIdx, -1)}))}
                    >
                        <Icon name="keyboardArrowUp" size="1lh" />
                    </button>
                    <button
                        disabled={stepIdx === count - 1}
                        aria-label={t.workout_move_step_down}
                        onClick={() => updateSet(setIdx, (b) => ({...b, steps: move(b.steps, stepIdx, 1)}))}
                    >
                        <Icon name="keyboardArrowDown" size="1lh" />
                    </button>
                </div>
            </div>
        );
    };

    const renderSet = (b: WorkoutSet, setIdx: number) => (
        <div key={setIdx} className="surface-2 flex flex-col gap-4">
            <div className="flex flex-col gap-2">
                <div className="flex items-end gap-2">
                    <label className="flex-1 min-w-0 flex flex-col gap-1">
                        {t.common_name}
                        <input
                            type="text"
                            value={b.name}
                            placeholder={t.workout_set_name_placeholder(setIdx + 1)}
                            onInput={(e) => updateSet(setIdx, (x) => ({...x, name: e.currentTarget.value}))}
                        />
                    </label>
                    <button
                        className="btn-outlined-error"
                        aria-label={t.workout_delete_set(setIdx + 1)}
                        onClick={() => updateSets((bs) => bs.filter((_, j) => j !== setIdx))}
                    >
                        <Icon name="close" size="1lh" />
                    </button>
                </div>
                <div className="flex items-end gap-2">
                    <label className="flex flex-col gap-1">
                        {t.workout_rounds}
                        <NumberInput
                            className="self-start"
                            min={1}
                            precision={0}
                            value={b.rounds}
                            onValueChange={(v) => updateSet(setIdx, (x) => ({...x, rounds: v}))}
                        />
                    </label>
                    <label className="flex flex-col gap-1">
                        {t.workout_between_rounds}
                        <NumberInput
                            className="self-start"
                            min={0}
                            precision={0}
                            ariaLabel={t.workout_between_rounds}
                            label={t.workout_seconds}
                            value={b.betweenRoundsSeconds}
                            disabled={b.rounds < 2}
                            onValueChange={(v) => updateSet(setIdx, (x) => ({...x, betweenRoundsSeconds: v}))}
                        />
                    </label>
                </div>
            </div>

            <div className="flex flex-col gap-2">
                {b.steps.map((st, stepIdx) => renderStep(setIdx, stepIdx, st, b.steps.length))}
                {/* Always-empty last row: picking an exercise here appends a step and a fresh empty row. */}
                <div className="surface-3 flex">
                    <StepExerciseField
                        exercises={p.exercises}
                        currentName=""
                        ariaLabel={t.workout_add_exercise_label(setIdx + 1)}
                        placeholder={t.workout_add_exercise}
                        onPick={(e) => updateSet(setIdx, (x) => ({...x, steps: [...x.steps, NewWorkoutStep(e.id)]}))}
                    />
                </div>
            </div>

            <div className="flex justify-end gap-2">
                <button
                    onClick={() => updateSets((bs) => [...bs.slice(0, setIdx + 1), structuredClone(b), ...bs.slice(setIdx + 1)])}
                >
                    {t.workout_duplicate_set}
                </button>
                <button
                    disabled={setIdx === 0}
                    aria-label={t.workout_move_set_up}
                    onClick={() => updateSets((bs) => move(bs, setIdx, -1))}
                >
                    <Icon name="keyboardArrowUp" size="1lh" />
                </button>
                <button
                    disabled={setIdx === structure.sets.length - 1}
                    aria-label={t.workout_move_set_down}
                    onClick={() => updateSets((bs) => move(bs, setIdx, 1))}
                >
                    <Icon name="keyboardArrowDown" size="1lh" />
                </button>
            </div>
        </div>
    );

    return (
        <EditorDialog title={p.title} saveLabel={p.submitLabel} saving={saving} onSave={onSaveClick} onClose={p.onCancel}>
            <HelpDetails summary={t.workout_how_to_build}>
                <p>{t.workout_help_intro}</p>
                <section>
                    <h4>{t.workout_help_rest_title}</h4>
                    <p>{t.workout_help_rest}</p>
                </section>
                <section>
                    <h4>{t.workout_help_tabata_title}</h4>
                    <ol>
                        <li>{t.workout_help_tabata_create}</li>
                        <li>{t.workout_help_tabata_rest}</li>
                        <li>{t.workout_help_tabata_name}</li>
                        <li>{t.workout_help_tabata_rounds}</li>
                        <li>{t.workout_help_tabata_steps}</li>
                        <li>{t.workout_help_tabata_save}</li>
                    </ol>
                </section>
            </HelpDetails>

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
                    placeholder={t.workout_name_placeholder}
                    aria-label={t.workout_name}
                    aria-invalid={nameError !== undefined || undefined}
                    aria-describedby={nameError !== undefined ? `${nameId}-error` : undefined}
                />
                <FieldError id={`${nameId}-error`} message={nameError} />

                <label className="flex flex-col gap-1">
                    {t.workout_note}
                    <textarea
                        rows={2}
                        value={note}
                        placeholder={t.workout_note_placeholder}
                        onInput={(e) => setNote(e.currentTarget.value)}
                    />
                </label>

                <div role="group" aria-labelledby={soundsId} className="flex flex-col gap-1">
                    {/* Not a <label>: it captions a group of checkboxes, not one field. Styled to match. */}
                    <span id={soundsId} className="text-sm text-c-on-surface-variant">
                        {t.workout_sounds}
                    </span>
                    {CUE_OPTIONS.map((o) => (
                        <label key={o.key} className="flex items-center gap-2 cursor-pointer">
                            <input
                                type="checkbox"
                                checked={structure.cues[o.key]}
                                onChange={(e) => {
                                    const checked = e.currentTarget.checked;
                                    setStructure((s) => ({...s, cues: {...s.cues, [o.key]: checked}}));
                                }}
                            />
                            <span>{o.label}</span>
                        </label>
                    ))}
                    <label className="flex flex-wrap items-center gap-2">
                        {t.workout_cue_next_label(
                            <NumberInput
                                min={1}
                                precision={0}
                                value={structure.cues.nextSeconds}
                                disabled={!structure.cues.sayNext}
                                onValueChange={(v) => setStructure((s) => ({...s, cues: {...s.cues, nextSeconds: v}}))}
                            />
                        )}
                    </label>
                    <label className="flex flex-wrap items-center gap-2">
                        {t.workout_cue_between_sets_label(
                            <NumberInput
                                min={0}
                                precision={0}
                                value={structure.cues.betweenSetsSeconds}
                                onValueChange={(v) => setStructure((s) => ({...s, cues: {...s.cues, betweenSetsSeconds: v}}))}
                            />
                        )}
                    </label>
                </div>

                {structure.sets.map(renderSet)}

                <button className="self-start" onClick={() => updateSets((bs) => [...bs, NewWorkoutSet()])}>
                    {t.workout_add_set}
                </button>

                <small>{StructureSummary(structure)}</small>
            </div>

            <ErrorDiv errorMsg={errorMsg} />
        </EditorDialog>
    );
}
