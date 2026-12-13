import {CueSettings, StepKind, TblUserExercise, TblUserWorkout, WorkoutSet, WorkoutStep, WorkoutStructure} from '../../api/types';
import {UnitLabel} from '../../utils/workout_units';
import {messages as t} from '@i18n';

export type {CueSettings, WorkoutSet, WorkoutStep, WorkoutStructure} from '../../api/types';

export const DEFAULT_CUES: CueSettings = {
    beeps: true,
    sayStep: true,
    sayNext: true,
    nextSeconds: 5,
    sayCountdown: true,
    saySetStart: false,
    saySetEnd: false,
    sayDone: false,
    betweenSetsSeconds: 0,
};

export const EmptyStructure = (): WorkoutStructure => ({v: 1, sets: [], cues: {...DEFAULT_CUES}});

export const STEP_KIND_LABELS: Record<StepKind, string> = {
    timed: t.workout_kind_timed,
    reps: t.workout_reps,
    weighted: t.workout_kind_weighted,
    distance: t.workout_distance,
};

export const NewWorkoutStep = (exerciseID: number): WorkoutStep => ({
    exercise_id: exerciseID,
    kind: 'timed',
    seconds: 30,
    reps: 10,
    weight: 0,
    distance: 0,
    unit: '',
});

export const NewWorkoutSet = (): WorkoutSet => ({name: '', rounds: 1, betweenRoundsSeconds: 0, steps: []});

// Short text for a step target, e.g. "20s", "10 reps", "8 x 60 kg", "5 km".
export const TargetText = (kind: StepKind, v: Pick<WorkoutStep, 'seconds' | 'reps' | 'weight' | 'distance' | 'unit'>): string => {
    switch (kind) {
        case 'timed':
            return `${v.seconds}s`;
        case 'reps':
            return t.workout_target_reps(v.reps);
        case 'weighted':
            return `${v.reps} x ${v.weight} ${UnitLabel(v.unit)}`.trim();
        case 'distance':
            return `${v.distance} ${UnitLabel(v.unit)}`.trim();
    }
};

export const ExerciseText = (exercise: TblUserExercise): string =>
    [exercise.name, exercise.note ? t.exercise_text_note(exercise.note) : null].filter((x) => x !== null).join('\n');

export const WorkoutText = (workout: TblUserWorkout, exercises: TblUserExercise[]): string => {
    const exMap = new Map(exercises.map((e) => [e.id, e]));
    const s = workout.structure;

    const lines = [workout.name, workout.note ? t.workout_text_note(workout.note) : null].filter((x) => x !== null);

    s.sets.forEach((set, i) => {
        lines.push('', `${set.name || t.workout_set_default(i + 1)}${set.rounds > 1 ? ` (x${set.rounds})` : ''}`);
        for (const st of set.steps) {
            const ex = exMap.get(st.exercise_id);
            lines.push(`  ${ex ? ex.name : t.workout_deleted_exercise} - ${TargetText(st.kind, st)}`);
        }
    });

    return lines.join('\n');
};
