import {useState} from 'preact/hooks';
import {WorkoutLogWithSteps} from '../../api/types';
import {DropdownButton} from '../../components/drop_down_button';
import {FormatDuration} from '../../utils/time';
import {CopyText} from '../../utils/clipboard';
import {StepActualText, StepTargetText, WorkoutLogText} from './workout_log_text';
import {ActualInputs} from './runner';
import {Actuals} from './run_state';
import {LOCALE} from '../../i18n/locale';
import {messages as t} from '@i18n';

type WorkoutLogPanelProps = {
    log: WorkoutLogWithSteps;
    // The plan and week the log was run as, if any.
    planLabel?: string;
    hour12: boolean;
    updateLog: (log: WorkoutLogWithSteps) => void;
    deleteLog: (log: WorkoutLogWithSteps) => void;
};

export function WorkoutLogPanel({log, planLabel, hour12, updateLog, deleteLog}: WorkoutLogPanelProps) {
    const [draft, setDraft] = useState<WorkoutLogWithSteps | null>(null);
    const {workoutlog} = log;
    const shown = draft ?? log;
    const activeMs = workoutlog.stop_time - workoutlog.start_time - workoutlog.paused_ms;

    const setActuals = (i: number, a: Actuals) =>
        setDraft((d) => d && {...d, steps: d.steps.map((s, j) => (j === i ? {...s, ...a} : s))});

    return (
        <div className="w-full surface-1 flex items-start gap-2">
            <details className="flex-1" open={draft !== null ? true : undefined}>
                <summary className="cursor-pointer">
                    <h2 className="inline">{workoutlog.name}</h2>
                    <small className="block">
                        {new Date(workoutlog.start_time).toLocaleString(LOCALE, {hour12})} - {FormatDuration(activeMs)} -{' '}
                        {workoutlog.completed ? t.workout_log_completed : t.workout_log_ended_early}
                    </small>
                    {planLabel && <small className="block word-break-word">{planLabel}</small>}
                </summary>

                <div className="flex flex-col gap-2 pt-2">
                    {shown.steps.map((s, i) => (
                        <div key={s.id} className="flex flex-col gap-1">
                            <div className="flex flex-wrap justify-between gap-2">
                                <span>
                                    <strong>{s.name}</strong> - {StepTargetText(s)}
                                </span>
                                <small>
                                    {s.actual_seconds === 0
                                        ? t.workout_skipped
                                        : t.workout_step_time(
                                              FormatDuration(s.actual_seconds * 1000),
                                              draft === null ? StepActualText(s) : ''
                                          )}
                                </small>
                            </div>
                            {draft !== null && s.actual_seconds > 0 && s.kind !== 'timed' && (
                                <ActualInputs kind={s.kind} value={s} onChange={(a) => setActuals(i, a)} />
                            )}
                        </div>
                    ))}

                    {draft !== null ? (
                        <>
                            <label className="flex flex-col gap-1">
                                {t.workout_note}
                                <textarea
                                    rows={2}
                                    value={draft.workoutlog.note}
                                    onInput={(e) => {
                                        const note = e.currentTarget.value;
                                        setDraft((d) => d && {...d, workoutlog: {...d.workoutlog, note}});
                                    }}
                                />
                            </label>
                            <div className="flex justify-end gap-2">
                                <button onClick={() => setDraft(null)}>{t.common_cancel}</button>
                                <button
                                    className="btn-success"
                                    onClick={() => {
                                        updateLog(draft);
                                        setDraft(null);
                                    }}
                                >
                                    {t.common_save}
                                </button>
                            </div>
                        </>
                    ) : (
                        workoutlog.note && <p>{workoutlog.note}</p>
                    )}
                </div>
            </details>
            <DropdownButton
                ariaLabel={t.common_actions_for(workoutlog.name)}
                actions={[
                    {label: t.common_edit, onClick: () => setDraft(structuredClone(log))},
                    {label: t.common_copy_as_text, onClick: () => void CopyText(WorkoutLogText(log))},
                    {label: t.common_delete, dangerous: true, onClick: () => deleteLog(log)},
                ]}
            />
        </div>
    );
}
