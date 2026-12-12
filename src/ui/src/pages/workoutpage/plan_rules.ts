// Progression rules of a plan: how an exercise's weight and reps move on from the plan's own past
// sessions. Nothing is stored; the state is worked out again from the logs when a run starts, so
// deleting a log undoes what it did. Pure and without imports, so the tests in tests/ can run
// this file in Node directly.

export type PlanRuleKind = 'linear' | 'double';

// PlanRule is the rule of one exercise in a plan. step is the weight added, in unit. A double
// progression rule climbs from min_reps to max_reps.
export type PlanRule = {
    exercise_id: number;
    kind: PlanRuleKind;
    step: number;
    unit: 'kg' | 'lb';
    min_reps?: number;
    max_reps?: number;
};

// A linear rule drops the weight by LINEAR_DELOAD after LINEAR_MISSES_BEFORE_DELOAD misses in a row.
export const LINEAR_MISSES_BEFORE_DELOAD = 3;
const LINEAR_DELOAD = 0.1;

// RuleSet is one logged set of the exercise. done is false for a skipped set.
export type RuleSet = {
    target_reps: number;
    actual_reps: number;
    target_weight: number;
    actual_weight: number;
    done: boolean;
};

// SessionHit reports whether every set of a session was done with at least its target reps and
// weight. A session without sets is not a hit.
export const SessionHit = (sets: RuleSet[]): boolean =>
    sets.length > 0 && sets.every((x) => x.done && x.actual_reps >= x.target_reps && x.actual_weight >= x.target_weight);

// RuleSession is one past session of the exercise in the plan: whether it was a hit, and its
// heaviest target weight in the rule's unit.
export type RuleSession = {hit: boolean; top_weight: number};

// RuleState is what a rule adds to the plan's targets: weight_offset, in the rule's unit, is added
// to every weight of the exercise, and reps, for double progression, replaces its reps.
export type RuleState = {weight_offset: number; reps?: number};

// ReplayRule works out a rule's state from the plan's past sessions of the exercise, oldest first.
// Linear adds step after a hit and keeps the weight after a miss; after enough misses in a row it
// drops the weight of the last session by 10%. Double progression adds a rep after a hit, and past
// max_reps adds step and starts again at min_reps; a miss keeps both.
export const ReplayRule = (rule: PlanRule, sessions: RuleSession[]): RuleState => {
    if (rule.kind === 'double') {
        const lo = Math.max(1, Math.min(rule.min_reps ?? 1, rule.max_reps ?? 1));
        const hi = Math.max(lo, rule.max_reps ?? lo, rule.min_reps ?? lo);
        let reps = lo;
        let offset = 0;
        for (const s of sessions) {
            if (!s.hit) {
                continue;
            }
            if (reps < hi) {
                reps++;
            } else {
                reps = lo;
                offset += rule.step;
            }
        }
        return {weight_offset: offset, reps};
    }

    let offset = 0;
    let misses = 0;
    for (const s of sessions) {
        if (s.hit) {
            offset += rule.step;
            misses = 0;
            continue;
        }
        misses++;
        if (misses >= LINEAR_MISSES_BEFORE_DELOAD) {
            offset -= s.top_weight * LINEAR_DELOAD;
            misses = 0;
        }
    }
    return {weight_offset: offset};
};

// Weights a plan works out are rounded to what plates can make.
const WEIGHT_ROUNDING: Record<string, number> = {kg: 2.5, lb: 5};

// RoundWeight rounds a weight in unit to the nearest 2.5 kg or 5 lb; other units are unchanged.
export const RoundWeight = (v: number, unit: string): number => {
    const step = WEIGHT_ROUNDING[unit] ?? 0;
    return step > 0 ? Math.round(v / step) * step : v;
};

// RuleWeight returns weight moved on by a rule's offset, both in unit. Only the offset is rounded,
// so a weight the plan gives stays as typed; the result is never below 0.
export const RuleWeight = (weight: number, offset: number, unit: string): number =>
    Math.max(0, weight + RoundWeight(offset, unit));

// RunsBefore counts the runs of an exercise before workout slotIdx of week, when the plan's
// workouts are run in order from week 1. slotHas[i] tells whether workout i has the exercise.
export const RunsBefore = (slotHas: boolean[], week: number, slotIdx: number): number =>
    (week - 1) * slotHas.filter(Boolean).length + slotHas.slice(0, slotIdx).filter(Boolean).length;

// ProjectRule is a rule's state after hits runs that all hit their targets, for previewing a plan.
export const ProjectRule = (rule: PlanRule, hits: number): RuleState =>
    ReplayRule(
        rule,
        Array.from({length: hits}, () => ({hit: true, top_weight: 0}))
    );

// RuleChangeKind is what a rule did after the last session: added weight, added a rep, added
// weight and started reps over, kept everything, or dropped the weight after misses in a row.
export type RuleChangeKind = 'weight' | 'reps' | 'reset' | 'same' | 'deload';

// RuleChange is what a rule did after the last session; misses counts the misses in a row that
// the rule has seen since its last hit or drop.
export type RuleChange = {kind: RuleChangeKind; misses: number};

// LastRuleChange works out what a rule did after the last of sessions, oldest first, so a run
// can say why its weight moved. Null before the first session.
export const LastRuleChange = (rule: PlanRule, sessions: RuleSession[]): RuleChange | null => {
    const last = sessions[sessions.length - 1] as RuleSession | undefined;
    if (last === undefined) {
        return null;
    }
    if (last.hit) {
        if (rule.kind === 'linear') {
            return {kind: 'weight', misses: 0};
        }
        const before = ReplayRule(rule, sessions.slice(0, -1));
        const after = ReplayRule(rule, sessions);
        return {kind: after.weight_offset > before.weight_offset ? 'reset' : 'reps', misses: 0};
    }
    let inRow = 0;
    for (let i = sessions.length - 1; i >= 0 && !sessions[i].hit; i--) {
        inRow++;
    }
    if (rule.kind === 'double') {
        return {kind: 'same', misses: inRow};
    }
    const misses = inRow % LINEAR_MISSES_BEFORE_DELOAD;
    return misses === 0 ? {kind: 'deload', misses: LINEAR_MISSES_BEFORE_DELOAD} : {kind: 'same', misses};
};

// PlanRuleNote is what an exercise's rule did after the plan's last session of it, shown in a run.
export type PlanRuleNote = {exercise_id: number; rule: PlanRule; change: RuleChange};
