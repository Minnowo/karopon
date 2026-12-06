import {ApiNewUserExercise, ApiNewUserWorkout} from '../../api/api';
import {TblUserExercise, TblUserWorkout} from '../../api/types';
import {DEFAULT_CUES, StringifyStructure, WorkoutStructure} from './structure';
import {messages as t} from '@i18n';

// The sample data is created in the UI language; once saved it is the user's own data.

export const REST_EXERCISE: TblUserExercise = {id: 0, user_id: 0, name: t.workout_preset_rest, note: ''};

const JUMPING_JACKS: TblUserExercise = {id: 0, user_id: 0, name: t.workout_preset_jumping_jacks, note: ''};

const findByName = (exercises: TblUserExercise[], name: string) =>
    exercises.find((e) => e.name.toLowerCase() === name.toLowerCase());

export const HasRestExercise = (exercises: TblUserExercise[]) => findByName(exercises, REST_EXERCISE.name) !== undefined;

// Returns the existing exercise with the same name, or creates it.
const ensureExercise = async (exercises: TblUserExercise[], preset: TblUserExercise): Promise<TblUserExercise> =>
    findByName(exercises, preset.name) ?? (await ApiNewUserExercise(preset));

export const AddRestExercise = (exercises: TblUserExercise[]): Promise<TblUserExercise> =>
    ensureExercise(exercises, REST_EXERCISE);

// Returns every exercise the sample uses, including ones that already existed.
export const AddSampleWorkout = async (
    exercises: TblUserExercise[]
): Promise<{exercises: TblUserExercise[]; workout: TblUserWorkout}> => {
    const rest = await ensureExercise(exercises, REST_EXERCISE);
    const jacks = await ensureExercise(exercises, JUMPING_JACKS);

    const structure: WorkoutStructure = {
        v: 1,
        sets: [
            {
                name: t.workout_preset_tabata_set,
                rounds: 8,
                betweenRoundsSeconds: 0,
                steps: [
                    {exercise_id: jacks.id, kind: 'timed', seconds: 20, reps: 0, weight: 0, distance: 0, unit: ''},
                    {exercise_id: rest.id, kind: 'timed', seconds: 10, reps: 0, weight: 0, distance: 0, unit: ''},
                ],
            },
        ],
        cues: {...DEFAULT_CUES},
    };

    const workout = await ApiNewUserWorkout({
        id: 0,
        user_id: 0,
        name: t.workout_preset_tabata_name,
        note: t.workout_preset_tabata_note,
        structure: StringifyStructure(structure),
    });

    return {exercises: [rest, jacks], workout};
};
