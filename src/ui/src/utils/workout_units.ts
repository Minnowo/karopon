// Units of workout steps: which ones each step kind can use, the default for a new step,
// and how a unit is shown and spoken.
import {StepKind, TblUser, WorkoutUnit} from '../api/types';
import {messages as t} from '@i18n';

const WEIGHT_UNITS: readonly WorkoutUnit[] = ['kg', 'lb'];
const DISTANCE_UNITS: readonly WorkoutUnit[] = ['km', 'm', 'mi', 'yd'];

const LABELS: Record<WorkoutUnit, string> = {
    kg: t.workout_unit_kg,
    lb: t.workout_unit_lb,
    m: t.workout_unit_m,
    km: t.workout_unit_km,
    mi: t.workout_unit_mi,
    yd: t.workout_unit_yd,
};

const SPOKEN: Record<WorkoutUnit, (n: number) => string> = {
    kg: t.workout_unit_spoken_kg,
    lb: t.workout_unit_spoken_lb,
    m: t.workout_unit_spoken_m,
    km: t.workout_unit_spoken_km,
    mi: t.workout_unit_spoken_mi,
    yd: t.workout_unit_spoken_yd,
};

// UnitsFor lists the units a step of this kind can use; empty for kinds without a unit.
export const UnitsFor = (kind: StepKind): readonly WorkoutUnit[] => {
    switch (kind) {
        case 'weighted':
            return WEIGHT_UNITS;
        case 'distance':
            return DISTANCE_UNITS;
        case 'timed':
        case 'reps':
            return [];
    }
};

// DefaultUnit is the unit a step gets when it becomes this kind: the user's preferred weight or
// distance unit from the settings, '' for kinds without a unit.
export const DefaultUnit = (kind: StepKind, user: Pick<TblUser, 'weight_unit' | 'distance_unit'>): WorkoutUnit | '' => {
    switch (kind) {
        case 'weighted':
            return user.weight_unit;
        case 'distance':
            return user.distance_unit;
        case 'timed':
        case 'reps':
            return '';
    }
};

// UnitLabel is the short form shown on screen, e.g. "lb"; '' for no unit.
export const UnitLabel = (u: WorkoutUnit | ''): string => (u === '' ? '' : LABELS[u]);

// SpokenUnit is the unit as text to speech should say it after the number n, e.g. "pounds".
export const SpokenUnit = (u: WorkoutUnit | '', n: number): string => (u === '' ? '' : SPOKEN[u](n));

// GuessUnit maps a unit typed as free text, before units were a fixed list, to a valid unit for
// kind. Temporary: it only converts workout runs a browser saved before that change, so remove it
// (and FixRunUnits in the workout page) once no such run can be left, a release or two later.
// It is the same rough rule as the database migration that converted saved workouts and logs:
// weights with a "p" are pounds, else with a "k" kilograms, else pounds; distances with "mi" are
// miles, else "y" yards, else "k" kilometres, else "m" metres, else kilometres. A valid unit maps
// to itself.
export const GuessUnit = (kind: StepKind, text: string): WorkoutUnit | '' => {
    const s = text.toLowerCase();
    switch (kind) {
        case 'weighted':
            if (s.includes('p')) {
                return 'lb';
            }
            return s.includes('k') ? 'kg' : 'lb';
        case 'distance':
            if (s.includes('mi')) {
                return 'mi';
            }
            if (s.includes('y')) {
                return 'yd';
            }
            if (s.includes('k')) {
                return 'km';
            }
            return s.includes('m') ? 'm' : 'km';
        case 'timed':
        case 'reps':
            return '';
    }
};

const KILOGRAMS: Record<'kg' | 'lb', number> = {kg: 1, lb: 0.45359237};
const METERS: Record<'m' | 'km' | 'mi' | 'yd', number> = {m: 1, km: 1000, mi: 1609.344, yd: 0.9144};

// ConvertUnit returns value, given in unit from, in unit to. Both must be weight units or both
// distance units; otherwise, or when either is '', value is returned unchanged.
export const ConvertUnit = (value: number, from: WorkoutUnit | '', to: WorkoutUnit | ''): number => {
    if (from === to) {
        return value;
    }
    if ((from === 'kg' || from === 'lb') && (to === 'kg' || to === 'lb')) {
        return (value * KILOGRAMS[from]) / KILOGRAMS[to];
    }
    if ((from === 'm' || from === 'km' || from === 'mi' || from === 'yd') && (to === 'm' || to === 'km' || to === 'mi' || to === 'yd')) {
        return (value * METERS[from]) / METERS[to];
    }
    return value;
};
