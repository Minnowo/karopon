import {StepKind, TblUserExercise, TblUserWorkout} from '../../api/types';

export type WorkoutStep = {
    exercise_id: number;
    kind: StepKind;
    seconds: number;
    reps: number;
    weight: number;
    distance: number;
    unit: string;
};

export type WorkoutSet = {
    name: string;
    rounds: number;
    betweenRoundsSeconds: number;
    steps: WorkoutStep[];
};

// What the runner plays for this workout.
export type CueSettings = {
    beeps: boolean;
    sayStep: boolean;
    sayNext: boolean;
    nextSeconds: number;
    sayCountdown: boolean;
    saySetStart: boolean;
    saySetEnd: boolean;
    sayDone: boolean;
    // Wait between sets, 0 for none.
    betweenSetsSeconds: number;
};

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

export type WorkoutStructure = {
    v: 1;
    sets: WorkoutSet[];
    cues: CueSettings;
};

export const EmptyStructure = (): WorkoutStructure => ({v: 1, sets: [], cues: {...DEFAULT_CUES}});

export const STEP_KIND_LABELS: Record<StepKind, string> = {
    timed: 'Timed',
    reps: 'Reps',
    weighted: 'Weighted reps',
    distance: 'Distance',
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

export const ParseStructure = (s: string): WorkoutStructure => {
    try {
        const parsed = JSON.parse(s) as WorkoutStructure;
        if (parsed && Array.isArray(parsed.sets)) {
            return {
                ...parsed,
                // Copies only the known fields, so ones from older versions (set tags) are dropped on the next save.
                sets: parsed.sets.map((b) => {
                    const set = {...NewWorkoutSet(), ...b};
                    return {name: set.name, rounds: set.rounds, betweenRoundsSeconds: set.betweenRoundsSeconds, steps: set.steps};
                }),
                cues: {...DEFAULT_CUES, ...parsed.cues},
            };
        }
    } catch {
        // fall through
    }
    return EmptyStructure();
};

export const StringifyStructure = (s: WorkoutStructure): string => JSON.stringify(s);

// Short text for a step target, e.g. "20s", "10 reps", "8 x 60 kg", "5 km".
export const TargetText = (kind: StepKind, t: Pick<WorkoutStep, 'seconds' | 'reps' | 'weight' | 'distance' | 'unit'>): string => {
    switch (kind) {
        case 'timed':
            return `${t.seconds}s`;
        case 'reps':
            return `${t.reps} reps`;
        case 'weighted':
            return `${t.reps} x ${t.weight} ${t.unit}`.trim();
        case 'distance':
            return `${t.distance} ${t.unit}`.trim();
    }
};

export const ExerciseText = (exercise: TblUserExercise): string =>
    [exercise.name, exercise.note ? `Note: ${exercise.note}` : null].filter((x) => x !== null).join('\n');

export const WorkoutText = (workout: TblUserWorkout, exercises: TblUserExercise[]): string => {
    const exMap = new Map(exercises.map((e) => [e.id, e]));
    const s = ParseStructure(workout.structure);

    const lines = [workout.name, workout.note ? `Note: ${workout.note}` : null].filter((x) => x !== null);

    s.sets.forEach((set, i) => {
        lines.push('', `${set.name || `Set ${i + 1}`}${set.rounds > 1 ? ` (x${set.rounds})` : ''}`);
        for (const st of set.steps) {
            const ex = exMap.get(st.exercise_id);
            lines.push(`  ${ex ? ex.name : '(deleted exercise)'} - ${TargetText(st.kind, st)}`);
        }
    });

    return lines.join('\n');
};
