// One exercise's page: its records and every workout it was done in, newest first.
import {useEffect, useId, useState} from 'preact/hooks';
import {TblUser, TblUserExercise, WorkoutLogWithSteps} from '../../api/types';
import {ApiError, ApiGetExerciseHistory} from '../../api/api';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {LoadMore, useListPaging} from '../../components/load_more';
import {DAY_IN_MS, FormatDuration} from '../../utils/time';
import {UnitLabel} from '../../utils/workout_units';
import {
    E1RM_MAX_REPS,
    ExerciseChartMeasure,
    ExerciseChartMeasures,
    ExerciseChartPoint,
    ExerciseChartPointsOf,
    ExerciseRecord,
    ExerciseRecordsOf,
} from './exercise_records';
import {LineChart} from '../../components/charts/line_chart';
import {ChartData} from '../../components/charts/chart_data';
import {GroupBy} from '../../api/types_stats';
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

// How far back the progress chart looks, and how it groups the workouts in that time.
const CHART_RANGES = [
    {key: '3m', days: 91, groupBy: GroupBy.Day},
    {key: '1y', days: 365, groupBy: GroupBy.Month},
    {key: 'all', days: 0, groupBy: GroupBy.Month},
] as const;
type ChartRangeKey = (typeof CHART_RANGES)[number]['key'];

const CHART_RANGE_LABELS: Record<ChartRangeKey, string> = {
    '3m': t.exercise_range_3_months,
    '1y': t.exercise_range_year,
    all: t.exercise_range_all,
};

const CHART_MEASURE_LABELS: Record<ExerciseChartMeasure, string> = {
    heaviest: t.exercise_record_heaviest,
    e1rm: t.exercise_record_e1rm,
    volume: t.exercise_chart_volume,
    reps: t.exercise_record_most_reps,
    seconds: t.exercise_record_longest_time,
    distance: t.exercise_record_longest_distance,
};

// bucketOf returns the start of the period time falls in: the time itself when grouping by
// workout, else the first of its month (local time).
const bucketOf = (time: number, groupBy: GroupBy): number => {
    if (groupBy !== GroupBy.Month) {
        return time;
    }
    const d = new Date(time);
    return new Date(d.getFullYear(), d.getMonth(), 1).getTime();
};

type ProgressSectionProps = {
    history: WorkoutLogWithSteps[];
    user: TblUser;
};

// ProgressSection charts one measure over the workouts in a time range, the best value per period.
function ProgressSection({history, user}: ProgressSectionProps) {
    const measureId = useId();
    const rangeId = useId();
    const available = ExerciseChartMeasures.filter((m) => ExerciseChartPointsOf(history, user, m).length > 0);
    const [chosen, setChosen] = useState<ExerciseChartMeasure | null>(null);
    const [rangeKey, setRangeKey] = useState<ChartRangeKey>('3m');

    if (available.length === 0) {
        return null;
    }
    const measure = chosen !== null && available.includes(chosen) ? chosen : available[0];
    const range = CHART_RANGES.find((r) => r.key === rangeKey) ?? CHART_RANGES[0];

    const from = range.days > 0 ? Date.now() - range.days * DAY_IN_MS : 0;

    // The best point of each period, oldest first.
    const buckets = new Map<number, ExerciseChartPoint>();
    for (const p of ExerciseChartPointsOf(history, user, measure)) {
        if (p.time < from) {
            continue;
        }
        const key = bucketOf(p.time, range.groupBy);
        const cur = buckets.get(key);
        if (cur === undefined || p.value > cur.value) {
            buckets.set(key, p);
        }
    }
    const keys = [...buckets.keys()].sort((a, b) => a - b);
    let rough = false;
    for (const k of keys) {
        rough = rough || (buckets.get(k)?.rough ?? false);
    }

    let unit = '';
    if (measure === 'heaviest' || measure === 'e1rm' || measure === 'volume') {
        unit = UnitLabel(user.weight_unit);
    } else if (measure === 'distance') {
        unit = UnitLabel(user.distance_unit);
    }
    const fmt = measure === 'seconds' ? (v: number) => FormatDuration(v * 1000) : formatNumber;

    const data: ChartData = {
        labels: [CHART_MEASURE_LABELS[measure]],
        colors: ['var(--color-c-primary)'],
        units: [unit],
        rows: keys.map((k) => ({x: k, y: new Float32Array([buckets.get(k)?.value ?? 0])})),
    };

    return (
        <section className="flex flex-col gap-4">
            <h2>{t.exercise_progress_heading}</h2>
            <div className="flex flex-wrap gap-4">
                <div className="flex flex-col gap-1">
                    <label htmlFor={measureId}>{t.exercise_chart_measure}</label>
                    <select
                        id={measureId}
                        value={measure}
                        onInput={(e) => setChosen(e.currentTarget.value as ExerciseChartMeasure)}
                    >
                        {available.map((m) => (
                            <option key={m} value={m}>
                                {CHART_MEASURE_LABELS[m]}
                            </option>
                        ))}
                    </select>
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor={rangeId}>{t.exercise_chart_range}</label>
                    <select id={rangeId} value={range.key} onInput={(e) => setRangeKey(e.currentTarget.value as ChartRangeKey)}>
                        {CHART_RANGES.map((r) => (
                            <option key={r.key} value={r.key}>
                                {CHART_RANGE_LABELS[r.key]}
                            </option>
                        ))}
                    </select>
                </div>
            </div>
            <LineChart data={data} groupBy={range.groupBy} fmt={fmt} showYAxis hideValueLabels={keys.length > 12} />
            {rough && <small>{t.exercise_chart_rough(E1RM_MAX_REPS)}</small>}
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
                            <ProgressSection history={history} user={user} />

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
