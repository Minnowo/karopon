// One exercise's page: its records and every workout it was done in, newest first.
import {useEffect, useState} from 'preact/hooks';
import {TblUser, TblUserExercise, WorkoutLogWithSteps} from '../../api/types';
import {ApiError, ApiGetExerciseHistory} from '../../api/api';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {LoadMore, useListPaging} from '../../components/load_more';
import {FormatDuration} from '../../utils/time';
import {UnitLabel} from '../../utils/workout_units';
import {E1RM_MAX_REPS, ExerciseRecord, ExerciseRecordsOf} from './exercise_records';
import {StepActualText} from './workout_log_text';
import {LOCALE} from '../../i18n/locale';
import {messages as t} from '@i18n';

type ExercisePageProps = {
    // Undefined while the exercises load, or when there is no exercise with the page's id.
    exercise: TblUserExercise | undefined;
    exerciseID: number;
    user: TblUser;
    // Where the back link goes: the exercise list.
    backHref: string;
    // Called when loading the history finds the session has ended.
    onUnauthorized: () => void;
};

const numberFormat = new Intl.NumberFormat(LOCALE, {maximumFractionDigits: 1});
const formatNumber = (n: number) => numberFormat.format(n);
const formatDate = (time: number) => new Date(time).toLocaleDateString(LOCALE);

type RecordsSectionProps = {
    history: WorkoutLogWithSteps[];
    user: TblUser;
};

// RecordsSection shows the records the history has, in the user's preferred units.
function RecordsSection({history, user}: RecordsSectionProps) {
    const r = ExerciseRecordsOf(history, user);
    const weightUnit = UnitLabel(user.weight_unit);
    const weight = (n: number) => `${formatNumber(n)} ${weightUnit}`;
    const set = (rec: ExerciseRecord) => t.exercise_set_text(rec.reps, weight(rec.weight));

    // note is shown under the value, for a value that needs a warning.
    const rows: Array<{label: string; value: string; note?: string; time: number}> = [];
    if (r.heaviest !== null) {
        rows.push({label: t.exercise_record_heaviest, value: set(r.heaviest), time: r.heaviest.time});
    }
    if (r.e1rm !== null) {
        rows.push({
            label: t.exercise_record_e1rm,
            value: t.exercise_value_from_set(weight(r.e1rm.value), set(r.e1rm)),
            note: r.e1rmRough ? t.exercise_e1rm_rough(E1RM_MAX_REPS) : undefined,
            time: r.e1rm.time,
        });
    }
    if (r.setVolume !== null) {
        rows.push({
            label: t.exercise_record_set_volume,
            value: t.exercise_value_from_set(weight(r.setVolume.value), set(r.setVolume)),
            time: r.setVolume.time,
        });
    }
    if (r.sessionVolume !== null) {
        rows.push({label: t.exercise_record_session_volume, value: weight(r.sessionVolume.value), time: r.sessionVolume.time});
    }
    if (r.mostReps !== null) {
        rows.push({label: t.exercise_record_most_reps, value: formatNumber(r.mostReps.value), time: r.mostReps.time});
    }
    if (r.longestSeconds !== null) {
        rows.push({
            label: t.exercise_record_longest_time,
            value: FormatDuration(r.longestSeconds.value * 1000),
            time: r.longestSeconds.time,
        });
    }
    if (r.longestDistance !== null) {
        rows.push({
            label: t.exercise_record_longest_distance,
            value: `${formatNumber(r.longestDistance.value)} ${UnitLabel(user.distance_unit)}`,
            time: r.longestDistance.time,
        });
    }

    if (rows.length === 0) {
        return null;
    }

    return (
        <section className="flex flex-col gap-4">
            <h2>{t.exercise_records_heading}</h2>
            <div className="overflow-x-auto">
                <table>
                    <thead>
                        <tr>
                            <th scope="col">{t.exercise_record_column}</th>
                            <th scope="col">{t.exercise_best_column}</th>
                            <th scope="col">{t.exercise_date_column}</th>
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map((row) => (
                            <tr key={row.label}>
                                <th scope="row">{row.label}</th>
                                <td>
                                    {row.value}
                                    {row.note !== undefined && <small className="block">{row.note}</small>}
                                </td>
                                <td>{formatDate(row.time)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            {r.repMaxes.length > 0 && (
                <>
                    <h3>{t.exercise_rep_maxes_heading}</h3>
                    <div className="overflow-x-auto">
                        <table>
                            <thead>
                                <tr>
                                    <th scope="col">{t.exercise_reps_column}</th>
                                    <th scope="col">{t.exercise_weight_column}</th>
                                    <th scope="col">{t.exercise_date_column}</th>
                                </tr>
                            </thead>
                            <tbody>
                                {r.repMaxes.map((rec) => (
                                    <tr key={rec.reps}>
                                        <th scope="row">{rec.reps}</th>
                                        <td>{weight(rec.weight)}</td>
                                        <td>{formatDate(rec.time)}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </>
            )}
        </section>
    );
}

// SessionCard is one workout the exercise was done in, with each set as it was logged.
function SessionCard({log}: {log: WorkoutLogWithSteps}) {
    return (
        <div className="surface-1 flex flex-col gap-2">
            <div className="flex flex-col gap-1">
                <h3 className="word-break-word">{log.workoutlog.name}</h3>
                <small>{formatDate(log.workoutlog.start_time)}</small>
            </div>
            <ul className="flex flex-col gap-1">
                {log.steps.map((s) => (
                    <li key={s.id}>{s.kind === 'timed' ? FormatDuration(s.actual_seconds * 1000) : StepActualText(s)}</li>
                ))}
            </ul>
        </div>
    );
}

export function ExercisePage({exercise, exerciseID, user, backHref, onUnauthorized}: ExercisePageProps) {
    const [history, setHistory] = useState<WorkoutLogWithSteps[] | null>(null);
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const paging = useListPaging({total: history?.length ?? 0});

    useEffect(() => {
        if (exercise === undefined) {
            return;
        }
        ApiGetExerciseHistory(exerciseID)
            .then(setHistory)
            .catch((e: unknown) => {
                setErrorMsg(e instanceof Error ? e : String(e));
                if (e instanceof ApiError && e.isUnauthorizedError()) {
                    onUnauthorized();
                }
            });
        // The page is remounted for each exercise (keyed by id), so this runs once per page.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [exerciseID]);

    return (
        <div className="flex flex-col gap-4">
            <a href={backHref}>{t.exercise_back}</a>

            {exercise === undefined ? (
                <p>{t.exercise_not_found}</p>
            ) : (
                <>
                    <div className="flex flex-col gap-1">
                        <h1 className="word-break-word">{exercise.name}</h1>
                        {exercise.note && <small className="word-break-word">{exercise.note}</small>}
                    </div>

                    <ErrorDiv errorMsg={errorMsg} />

                    {history === null ? (
                        errorMsg === null && <p>{t.common_loading}</p>
                    ) : history.length === 0 ? (
                        <p>{t.exercise_no_history}</p>
                    ) : (
                        <>
                            <RecordsSection history={history} user={user} />

                            <section className="flex flex-col gap-2">
                                <h2>{t.exercise_history_heading}</h2>
                                <div ref={paging.listRef} className="contents">
                                    {history.slice(0, paging.shown).map((log) => (
                                        <SessionCard key={log.workoutlog.id} log={log} />
                                    ))}
                                </div>
                                <LoadMore paging={paging} itemsName={t.workout_items} />
                            </section>
                        </>
                    )}
                </>
            )}
        </div>
    );
}
