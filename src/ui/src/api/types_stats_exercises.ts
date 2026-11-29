import {AggregationFunc, GroupBy} from './types_stats';

// What an exercise chart shows for each step of a saved workout run, see ExerciseMeasure in
// src/database/stats_exercise.go.
export const ExerciseMeasureValues = ['TIME', 'REPS', 'WEIGHT', 'VOLUME'] as const;
export type ExerciseMeasure = (typeof ExerciseMeasureValues)[number];

export type ExerciseStatsRequest = {
    // Exercise IDs, one series each.
    exercises: number[];
    measure: ExerciseMeasure;
    start: string;
    end: string;
    groupby: GroupBy;
    aggregate: AggregationFunc;
    timezone: string;
};

export type ExercisePoint = {
    exercise_id: number;
    bucket: number; // this is a timestamp
    // Seconds for TIME.
    value: number;
};
