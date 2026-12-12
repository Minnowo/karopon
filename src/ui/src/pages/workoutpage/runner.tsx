import {Fragment} from 'preact';
import {useEffect, useRef, useState} from 'preact/hooks';
import {StepKind, NewWorkoutLog, TblUserWorkoutStepLog} from '../../api/types';
import {EditorDialog} from '../../components/editor_dialog';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {NumberInput} from '../../components/number_input';
import {FormatDuration} from '../../utils/time';
import {UnlockAudioContext} from '../../utils/sound';
import {DEFAULT_CUES, TargetText} from './structure';
import {StepActualText} from './workout_log_text';
import {Cue, StopSpeaking, useWakeLock} from './cues';
import {
    Actuals,
    Back,
    Begin,
    BuildWorkoutLog,
    CompleteStep,
    CueEvents,
    Finish,
    Pause,
    ProgressMs,
    Resume,
    RunState,
    RunStep,
    Skip,
    StepElapsed,
    StepRemaining,
    Tick,
} from './run_state';
import {LINEAR_MISSES_BEFORE_DELOAD, PlanRuleNote} from './plan_rules';
import {UnitLabel} from '../../utils/workout_units';
import {messages as t} from '@i18n';

const clock = (ms: number, roundUp: boolean): string => {
    const total = Math.max(0, roundUp ? Math.ceil(ms / 1000) : Math.floor(ms / 1000));
    return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`;
};

// ruleNoteText says why a plan's rule moved an exercise's targets for this run.
const ruleNoteText = ({rule, change}: PlanRuleNote): string => {
    const amount = `${rule.step} ${UnitLabel(rule.unit)}`;
    switch (change.kind) {
        case 'weight':
            return t.plan_note_weight(amount);
        case 'reps':
            return t.plan_note_reps;
        case 'reset':
            return t.plan_note_reset(amount, Math.min(rule.min_reps ?? 1, rule.max_reps ?? 1));
        case 'same':
            return rule.kind === 'double'
                ? t.plan_note_same_double
                : t.plan_note_same(LINEAR_MISSES_BEFORE_DELOAD - change.misses);
        case 'deload':
            return t.plan_note_deload(change.misses);
    }
};

const stepTitle = (st: RunStep) => `${st.name} - ${TargetText(st.kind, st.target)}`;

// lastTimeOf returns what was done last time in the place of the run's step at index: the n-th
// done set of that exercise in its last workout when this is its n-th step in the run (skipped
// sets are not kept). Null when there is nothing to show, including when the last workout had
// fewer sets.
const lastTimeOf = (run: RunState, index: number, lastTime: Map<number, TblUserWorkoutStepLog[]>): string | null => {
    const st = run.steps[index];
    if (st.between || st.kind === 'timed') {
        return null;
    }
    const steps = lastTime.get(st.exercise_id);
    if (steps === undefined || steps.length === 0) {
        return null;
    }
    let n = 0;
    for (let i = 0; i < index; i++) {
        if (!run.steps[i].between && run.steps[i].exercise_id === st.exercise_id) {
            n++;
        }
    }
    if (n >= steps.length) {
        return null;
    }
    const last = steps[n];
    const text = StepActualText(last);
    return text === '' ? null : text;
};

type ActualInputsProps = {
    kind: StepKind;
    value: Actuals;
    onChange: (a: Actuals) => void;
};

export function ActualInputs({kind, value, onChange}: ActualInputsProps) {
    return (
        <div className="flex flex-wrap items-center gap-2">
            {(kind === 'reps' || kind === 'weighted') && (
                <NumberInput
                    label={t.workout_reps}
                    min={0}
                    precision={0}
                    value={value.actual_reps}
                    onValueChange={(v) => onChange({...value, actual_reps: v})}
                />
            )}
            {kind === 'weighted' && (
                <NumberInput
                    label={t.workout_weight}
                    min={0}
                    precision={2}
                    value={value.actual_weight}
                    onValueChange={(v) => onChange({...value, actual_weight: v})}
                />
            )}
            {kind === 'distance' && (
                <NumberInput
                    label={t.workout_distance}
                    min={0}
                    precision={2}
                    value={value.actual_distance}
                    onValueChange={(v) => onChange({...value, actual_distance: v})}
                />
            )}
        </div>
    );
}

type RunnerProps = {
    run: RunState;
    // Each exercise's steps from the last time it was done (exercise id -> steps), for the hint
    // under the target. An exercise missing from it has not loaded or has no history.
    lastTime: Map<number, TblUserWorkoutStepLog[]>;
    setRun: (s: RunState) => void;
    // Saves the log; rejects with the error so the summary can show it next to Save.
    onSave: (log: NewWorkoutLog) => Promise<void>;
    onDiscard: () => void;
};

function RunSummary(p: RunnerProps) {
    const {run} = p;
    const [note, setNote] = useState<string>('');
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [saving, setSaving] = useState<boolean>(false);

    const save = () => {
        if (saving) {
            return;
        }
        setErrorMsg(null);
        setSaving(true);
        p.onSave(BuildWorkoutLog(run, note))
            .catch((e: unknown) => setErrorMsg(e instanceof Error ? e : String(e)))
            .finally(() => setSaving(false));
    };

    const shown = run.steps.slice(0, run.furthest + 1);
    const done = shown.filter((st, i) => !st.between && run.progress[i].segments.length > 0).length;
    const total = shown.filter((st) => !st.between).length;
    const activeMs = (run.finished_at ?? run.started_at) - run.started_at - run.paused_ms;

    const setActuals = (i: number, a: Actuals) => {
        const progress = [...run.progress];
        progress[i] = {...progress[i], ...a};
        p.setRun({...run, progress});
    };

    return (
        <EditorDialog
            title={run.completed ? t.workout_complete : t.workout_ended_early}
            subtitle={t.workout_summary_subtitle({
                name: run.name,
                duration: FormatDuration(activeMs),
                done,
                total,
                paused: run.paused_ms > 0 ? FormatDuration(run.paused_ms) : null,
            })}
            saveLabel={t.workout_save_workout}
            saving={saving}
            onSave={save}
            onClose={p.onDiscard}
        >
            <div className="flex flex-col gap-2">
                {shown.map((st, i) => {
                    if (st.between) {
                        return null;
                    }
                    const pr = run.progress[i];
                    const skipped = pr.segments.length === 0;
                    return (
                        <div key={i} className="flex flex-col gap-1">
                            <div className="flex flex-wrap justify-between gap-2">
                                <strong>{stepTitle(st)}</strong>
                                <small>{skipped ? t.workout_skipped : FormatDuration(ProgressMs(pr))}</small>
                            </div>
                            {!skipped && st.kind !== 'timed' && (
                                <ActualInputs kind={st.kind} value={pr} onChange={(a) => setActuals(i, a)} />
                            )}
                        </div>
                    );
                })}
            </div>

            <label className="flex flex-col gap-1">
                {t.workout_note}
                <textarea
                    rows={2}
                    value={note}
                    placeholder={t.workout_note_placeholder}
                    onInput={(e) => setNote(e.currentTarget.value)}
                />
            </label>

            <ErrorDiv errorMsg={errorMsg} />
        </EditorDialog>
    );
}

export function Runner(p: RunnerProps) {
    const {run} = p;
    const running = run.finished_at === null;
    const [now, setNow] = useState<number>(() => Date.now());
    const [doneInput, setDoneInput] = useState<Actuals | null>(null);
    const last = useRef<{run: RunState; now: number}>({run, now});

    // Runs saved before cue settings existed have none.
    const cues = {...DEFAULT_CUES, ...run.cues};

    useWakeLock(running);

    useEffect(() => StopSpeaking, []);

    // Faster than useTimeNow so the countdown and beeps land close to the second.
    useEffect(() => {
        if (!running) {
            return;
        }
        const id = setInterval(() => setNow(Date.now()), 200);
        return () => clearInterval(id);
    }, [running]);

    const apply = (next: RunState, at: number) => {
        CueEvents(last.current.run, next, last.current.now, at, cues.nextSeconds * 1000).forEach((e) => Cue(e, cues));
        last.current = {run: next, now: at};
        if (next !== run) {
            p.setRun(next);
        }
    };

    useEffect(() => {
        if (running) {
            apply(Tick(run, now), now);
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [now]);

    const act = (fn: (s: RunState, at: number) => RunState) => {
        const at = Date.now();
        setDoneInput(null);
        apply(fn(Tick(run, at), at), at);
    };

    const begin = () => {
        // Inside the click, since some browsers only allow audio and speech after a user gesture.
        UnlockAudioContext();
        act(Begin);
        Cue({type: 'start', step: run.steps[0], next: run.steps[1] ?? null}, cues);
    };

    const discard = () => {
        if (confirm(t.workout_discard_confirm)) {
            p.onDiscard();
        }
    };

    if (!running) {
        return <RunSummary {...p} onDiscard={discard} />;
    }

    const st = run.steps[run.index];
    const next = run.steps[run.index + 1];
    const lastText = lastTimeOf(run, run.index, p.lastTime);
    const ruleNote = st.kind === 'weighted' ? run.plan?.notes?.find((x) => x.exercise_id === st.exercise_id) : undefined;
    const remaining = StepRemaining(run, now);
    const paused = run.paused_at !== null;
    // Each set is listed once, at the round it is on: done sets at their last, upcoming sets at their first.
    const shownRound = (set: number) =>
        set < st.set ? run.steps.find((x) => x.set === set)!.rounds - 1 : set === st.set ? Math.max(0, st.round) : 0;

    return (
        <div className="surface-1 flex flex-col items-center gap-4 text-center">
            <div className="w-full flex justify-between">
                <small>{run.name}</small>
                <small>
                    {t.workout_step_of(
                        run.steps.slice(0, run.index).filter((x) => !x.between).length + 1,
                        run.steps.filter((x) => !x.between).length
                    )}
                </small>
            </div>

            <p>
                {st.between
                    ? run.index === 0
                        ? t.workout_get_ready
                        : st.round < 0
                          ? t.workout_next_set
                          : st.set_name || t.workout_set_default(st.set + 1)
                    : t.workout_round_title(st.set_name || t.workout_set_default(st.set + 1), st.round + 1, st.rounds)}
            </p>

            <h1>{st.name}</h1>

            {remaining !== null ? (
                <div className="text-6xl tabular-nums">{clock(remaining, true)}</div>
            ) : (
                <>
                    <div className="text-3xl">{TargetText(st.kind, st.target)}</div>
                    {lastText !== null && <small>{t.workout_last_time(lastText)}</small>}
                    {ruleNote && <small>{ruleNoteText(ruleNote)}</small>}
                    <div className="text-xl tabular-nums">{clock(StepElapsed(run, now), false)}</div>
                </>
            )}

            {paused && !run.waiting && <strong>{t.workout_paused}</strong>}

            {doneInput !== null ? (
                <div className="flex flex-col items-center gap-2">
                    <ActualInputs kind={st.kind} value={doneInput} onChange={setDoneInput} />
                    <div className="flex gap-2">
                        <button onClick={() => setDoneInput(null)}>{t.common_cancel}</button>
                        <button className="btn-success" onClick={() => act((s, at) => CompleteStep(s, at, doneInput))}>
                            {t.workout_confirm}
                        </button>
                    </div>
                </div>
            ) : (
                remaining === null && (
                    <button
                        className="btn-success text-xl px-8"
                        onClick={() =>
                            setDoneInput({
                                actual_reps: st.target.reps,
                                actual_weight: st.target.weight,
                                actual_distance: st.target.distance,
                            })
                        }
                    >
                        {t.workout_done}
                    </button>
                )
            )}

            <small>{next ? t.workout_next_step(stepTitle(next)) : t.workout_last_step}</small>

            {run.waiting ? (
                <button className="btn-success text-xl px-8" onClick={begin}>
                    {t.workout_start}
                </button>
            ) : (
                <div className="flex flex-wrap justify-center gap-2">
                    <button disabled={run.index === 0} onClick={() => act(Back)}>
                        {t.workout_back}
                    </button>
                    <button onClick={() => act(paused ? Resume : Pause)}>{paused ? t.workout_resume : t.workout_pause}</button>
                    <button onClick={() => act(Skip)}>{t.workout_skip}</button>
                </div>
            )}

            <div className="flex flex-wrap justify-center gap-2">
                <button className="btn-outlined-error" onClick={discard}>
                    {t.workout_discard}
                </button>
                <button
                    className="btn-success"
                    onClick={() => {
                        if (confirm(t.workout_finish_confirm)) {
                            act(Finish);
                        }
                    }}
                >
                    {t.workout_finish}
                </button>
            </div>

            <div className="w-full surface-2 flex flex-col text-left">
                {run.steps.map((x, i) => {
                    if (x.between || x.round !== shownRound(x.set)) {
                        return null;
                    }
                    const prev = run.steps[i - 1];
                    const pr = run.progress[i];
                    const status =
                        i === run.index
                            ? t.workout_status_now
                            : pr.segments.length > 0
                              ? FormatDuration(ProgressMs(pr))
                              : i <= run.furthest
                                ? t.workout_skipped
                                : '';
                    return (
                        <Fragment key={i}>
                            {!prev || prev.between || prev.set !== x.set || prev.round !== x.round ? (
                                <h4 className={`px-2 ${x.set !== run.steps[0].set ? 'pt-3' : ''}`}>
                                    {x.set_name || t.workout_set_default(x.set + 1)}
                                    {x.rounds > 1 ? ` (${x.round + 1}/${x.rounds})` : ''}
                                </h4>
                            ) : null}
                            <div
                                className={`flex justify-between gap-2 px-2 py-1 rounded-sm ${i === run.index ? 'bg-c-surface-container-4' : ''}`}
                            >
                                <span>{i === run.index ? <strong>{stepTitle(x)}</strong> : stepTitle(x)}</span>
                                <small>{status}</small>
                            </div>
                        </Fragment>
                    );
                })}
            </div>
        </div>
    );
}
