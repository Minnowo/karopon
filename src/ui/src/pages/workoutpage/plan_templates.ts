// Templates that fill one plan row across its weeks. Pure and without imports, so the tests in
// tests/ can run this file in Node directly.

// RowTargets are the targets a template gives one row in one week; missing ones are left alone.
export type RowTargets = {reps?: number; weight?: number};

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
