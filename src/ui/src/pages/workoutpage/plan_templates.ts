// Templates that fill one plan row across its weeks. Pure and without imports, so the tests in
// tests/ can run this file in Node directly.

// RowTargets are the targets a template gives one row in one week; missing ones are left alone.
// weight_pct is a percent of the exercise's training max, given instead of weight.
export type RowTargets = {reps?: number; weight?: number; weight_pct?: number};

// LinearWeights starts at start and adds step every week, for weeks weeks.
export const LinearWeights = (start: number, step: number, weeks: number): RowTargets[] =>
    Array.from({length: Math.max(0, weeks)}, (_, i) => ({weight: start + i * step}));

// DoubleProgression starts at minReps with start weight and adds a rep every week. The week after
// maxReps adds step to the weight and starts again at minReps. It assumes every week goes to plan.
export const DoubleProgression = (start: number, step: number, minReps: number, maxReps: number, weeks: number): RowTargets[] => {
    const lo = Math.min(minReps, maxReps);
    const span = Math.max(minReps, maxReps) - lo + 1;
    return Array.from({length: Math.max(0, weeks)}, (_, i) => ({
        reps: lo + (i % span),
        weight: start + Math.floor(i / span) * step,
    }));
};

// The 4 weeks of 5/3/1, each 3 sets of reps at a percent of the training max: 5s, 3s, 5-3-1, and
// an easy week. The last set of the first 3 weeks is done for as many reps as possible.
const FIVE_THREE_ONE: ReadonlyArray<ReadonlyArray<{reps: number; weight_pct: number}>> = [
    [
        {reps: 5, weight_pct: 65},
        {reps: 5, weight_pct: 75},
        {reps: 5, weight_pct: 85},
    ],
    [
        {reps: 3, weight_pct: 70},
        {reps: 3, weight_pct: 80},
        {reps: 3, weight_pct: 90},
    ],
    [
        {reps: 5, weight_pct: 75},
        {reps: 3, weight_pct: 85},
        {reps: 1, weight_pct: 95},
    ],
    [
        {reps: 5, weight_pct: 40},
        {reps: 5, weight_pct: 50},
        {reps: 5, weight_pct: 60},
    ],
];

// FIVE_THREE_ONE_SETS is how many steps of an exercise 5/3/1 fills.
export const FIVE_THREE_ONE_SETS = 3;

// FiveThreeOne returns, for weeks weeks, the targets of the 3 sets of each week of 5/3/1,
// starting its 4 weeks over after week 4.
export const FiveThreeOne = (weeks: number): RowTargets[][] =>
    Array.from({length: Math.max(0, weeks)}, (_, i) => FIVE_THREE_ONE[i % FIVE_THREE_ONE.length].map((x) => ({...x})));
