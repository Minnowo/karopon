// Personal records of one exercise, worked out from its history.
import {TblUser, WorkoutLogWithSteps} from '../../api/types';
import {ConvertUnit} from '../../utils/workout_units';

// Estimates from sets of more reps than this are often far off, so they are only used when no
// set has this many reps or fewer, and are then shown as rough.
export const E1RM_MAX_REPS = 12;

// The Brzycki formula divides by 37 - reps, so it has no answer from 37 reps on.
const BRZYCKI_LIMIT_REPS = 36;

// One record: its value and the set or session it came from. reps and weight are 0 when the
// record is not about one weighted set.
export type ExerciseRecord = {
    value: number;
    reps: number;
    weight: number;
    time: number;
};

export type ExerciseRecords = {
    heaviest: ExerciseRecord | null;
    e1rm: ExerciseRecord | null;
    // True when e1rm comes from a set of more than E1RM_MAX_REPS reps, as no set had fewer.
    e1rmRough: boolean;
    setVolume: ExerciseRecord | null;
    sessionVolume: ExerciseRecord | null;
    // Heaviest weight done for each number of reps, fewest reps first; value is the weight.
    repMaxes: ExerciseRecord[];
    // Most reps in one set of a reps step (not weighted).
    mostReps: ExerciseRecord | null;
    // Longest timed step, in seconds.
    longestSeconds: ExerciseRecord | null;
    longestDistance: ExerciseRecord | null;
};

// Brzycki returns the estimated one rep max of a set of reps at weight (Brzycki formula), or
// null for reps the formula has no answer for (under 1, or 37 and more).
export const Brzycki = (weight: number, reps: number): number | null => {
    if (reps < 1 || reps > BRZYCKI_LIMIT_REPS) {
        return null;
    }
    return (weight * 36) / (37 - reps);
};

// better returns candidate when it beats current: a higher value, or for an equal value an
// earlier time, so a record belongs to the first time it was reached.
const better = (current: ExerciseRecord | null, candidate: ExerciseRecord): ExerciseRecord => {
    if (current === null || candidate.value > current.value) {
        return candidate;
    }
    if (candidate.value === current.value && candidate.time < current.time) {
        return candidate;
    }
    return current;
};

// ExerciseRecordsOf works out the records in history in the user's preferred units.
export const ExerciseRecordsOf = (
    history: WorkoutLogWithSteps[],
    user: Pick<TblUser, 'weight_unit' | 'distance_unit'>
): ExerciseRecords => {
    let heaviest: ExerciseRecord | null = null;
    let e1rm: ExerciseRecord | null = null;
    let e1rmHighReps: ExerciseRecord | null = null;
    let setVolume: ExerciseRecord | null = null;
    let sessionVolume: ExerciseRecord | null = null;
    let mostReps: ExerciseRecord | null = null;
    let longestSeconds: ExerciseRecord | null = null;
    let longestDistance: ExerciseRecord | null = null;
    const repMaxes = new Map<number, ExerciseRecord>();

    for (const log of history) {
        const time = log.workoutlog.start_time;
        let volume = 0;
        let weightedSets = 0;

        for (const st of log.steps) {
            if (st.actual_seconds <= 0) {
                continue;
            }
            switch (st.kind) {
                case 'weighted': {
                    const weight = ConvertUnit(st.actual_weight, st.unit, user.weight_unit);
                    const reps = st.actual_reps;
                    if (reps <= 0) {
                        break;
                    }
                    weightedSets++;
                    volume += weight * reps;
                    heaviest = better(heaviest, {value: weight, reps, weight, time});
                    setVolume = better(setVolume, {value: weight * reps, reps, weight, time});
                    repMaxes.set(reps, better(repMaxes.get(reps) ?? null, {value: weight, reps, weight, time}));
                    const est = Brzycki(weight, reps);
                    if (est === null) {
                        break;
                    }
                    if (reps <= E1RM_MAX_REPS) {
                        e1rm = better(e1rm, {value: est, reps, weight, time});
                    } else {
                        e1rmHighReps = better(e1rmHighReps, {value: est, reps, weight, time});
                    }
                    break;
                }
                case 'reps':
                    if (st.actual_reps > 0) {
                        mostReps = better(mostReps, {value: st.actual_reps, reps: st.actual_reps, weight: 0, time});
                    }
                    break;
                case 'distance': {
                    const distance = ConvertUnit(st.actual_distance, st.unit, user.distance_unit);
                    longestDistance = better(longestDistance, {value: distance, reps: 0, weight: 0, time});
                    break;
                }
                case 'timed':
                    longestSeconds = better(longestSeconds, {value: st.actual_seconds, reps: 0, weight: 0, time});
                    break;
            }
        }

        if (weightedSets > 0) {
            sessionVolume = better(sessionVolume, {value: volume, reps: 0, weight: 0, time});
        }
    }

    const maxes = [...repMaxes.values()].sort((a, b) => a.reps - b.reps);

    const e1rmRough = e1rm === null && e1rmHighReps !== null;
    if (e1rmRough) {
        e1rm = e1rmHighReps;
    }

    return {heaviest, e1rm, e1rmRough, setVolume, sessionVolume, repMaxes: maxes, mostReps, longestSeconds, longestDistance};
};

// What the exercise page's chart can show, one point per workout.
export const ExerciseChartMeasures = ['heaviest', 'e1rm', 'volume', 'reps', 'seconds', 'distance'] as const;
export type ExerciseChartMeasure = (typeof ExerciseChartMeasures)[number];

// One workout's value for a chart measure. rough is set for an e1rm from a set of more than
// E1RM_MAX_REPS reps, used because the workout had no set with fewer.
export type ExerciseChartPoint = {
    time: number;
    value: number;
    rough: boolean;
};

// ExerciseChartPointsOf returns each workout's value for measure, oldest first, in the user's
// preferred units. Workouts without a value for it (no weighted set for heaviest, say) are left out.
// heaviest is the heaviest weight, e1rm the best estimated one rep max, volume the workout's
// weight x reps, reps the most reps in a set of a reps step, seconds the longest timed step and
// distance the longest distance.
export const ExerciseChartPointsOf = (
    history: WorkoutLogWithSteps[],
    user: Pick<TblUser, 'weight_unit' | 'distance_unit'>,
    measure: ExerciseChartMeasure
): ExerciseChartPoint[] => {
    const points: ExerciseChartPoint[] = [];

    for (const log of history) {
        let best: number | null = null;
        // An e1rm from a high rep set, kept apart so a low rep set in the same workout wins.
        let roughBest: number | null = null;

        for (const st of log.steps) {
            if (st.actual_seconds <= 0) {
                continue;
            }
            let value: number | null = null;
            switch (measure) {
                case 'heaviest':
                case 'e1rm':
                case 'volume': {
                    if (st.kind !== 'weighted' || st.actual_reps <= 0) {
                        break;
                    }
                    const weight = ConvertUnit(st.actual_weight, st.unit, user.weight_unit);
                    if (measure === 'heaviest') {
                        value = weight;
                    } else if (measure === 'volume') {
                        // The workout's total, not a best, so it adds up here.
                        best = (best ?? 0) + weight * st.actual_reps;
                    } else {
                        const est = Brzycki(weight, st.actual_reps);
                        if (est !== null && st.actual_reps > E1RM_MAX_REPS) {
                            roughBest = Math.max(roughBest ?? est, est);
                        } else {
                            value = est;
                        }
                    }
                    break;
                }
                case 'reps':
                    if (st.kind === 'reps' && st.actual_reps > 0) {
                        value = st.actual_reps;
                    }
                    break;
                case 'seconds':
                    if (st.kind === 'timed') {
                        value = st.actual_seconds;
                    }
                    break;
                case 'distance':
                    if (st.kind === 'distance') {
                        value = ConvertUnit(st.actual_distance, st.unit, user.distance_unit);
                    }
                    break;
            }
            if (value !== null) {
                best = Math.max(best ?? value, value);
            }
        }

        const time = log.workoutlog.start_time;
        if (best !== null) {
            points.push({time, value: best, rough: false});
        } else if (roughBest !== null) {
            points.push({time, value: roughBest, rough: true});
        }
    }

    // History comes newest first; charts read left to right from the oldest.
    points.sort((a, b) => a.time - b.time);
    return points;
};
