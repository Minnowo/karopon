// The structure of a training plan, and the targets each week of it gives a workout.
import {StepKind, TblUserPlan, TblUserWorkout, WorkoutLogWithSteps, WorkoutUnit} from '../../api/types';
import {ConvertUnit} from '../../utils/workout_units';
import {ParseStructure, StringifyStructure, WorkoutStep, WorkoutStructure} from './structure';
import {RowTargets} from './plan_templates';
import {
    LastRuleChange,
    PlanRule,
    ProjectRule,
    ReplayRule,
    RoundWeight,
    PlanRuleNote,
    RuleSession,
    RuleState,
    RuleWeight,
    RunsBefore,
    SessionHit,
} from './plan_rules';

// The values a plan week can change in one step. rounds is the rounds of the set holding the step.
export const PlanFields = ['rounds', 'seconds', 'reps', 'weight', 'distance'] as const;
export type PlanField = (typeof PlanFields)[number];

// PlanChange sets values of one step of a slot's workout for one week and the weeks after it, until
// a later change. The step is the nth step (counting from 1) of exercise_id in the workout, so it
// stays on the same exercise when other steps are added or moved. Missing values are not changed.
// weight_pct gives the weight as a percent of the exercise's training max instead of weight; a
// change has at most one of the two.
export type PlanChange = {week: number; exercise_id: number; nth: number; weight_pct?: number} & Partial<
    Record<PlanField, number>
>;

// PlanTM is the training max of one exercise in a plan. step is added to it once for each cycle a
// repeating plan has done.
export type PlanTM = {exercise_id: number; weight: number; unit: 'kg' | 'lb'; step?: number};

export type PlanSlot = {
    workout_id: number;
    changes: PlanChange[];
};

export type PlanStructure = {
    // How many times the slots are done in turn.
    weeks: number;
    // The plan's workouts in the order they are done each week.
    slots: PlanSlot[];
    // Training maxes that weights given as a percent are taken from, at most one per exercise.
    tms: PlanTM[];
    // Progression rules, at most one per exercise. See plan_rules.ts.
    rules: PlanRule[];
    // Starts the weeks over after the last one instead of finishing. The plan's week keeps
    // counting, so week weeks + 1 is the first week of the second cycle.
    repeat: boolean;
};

// PLAN_MAX_WEEK is the furthest week a repeating plan moves to. Matches the server.
const PLAN_MAX_WEEK = 10000;

export const PLAN_MAX_WEEKS = 52;

export const EmptyPlanStructure = (): PlanStructure => ({weeks: 4, slots: [], tms: [], rules: [], repeat: false});

// PLAN_MAX_WEIGHT_PCT caps a weight given as a percent of a training max. Matches the server.
export const PLAN_MAX_WEIGHT_PCT = 1000;

// PercentWeight returns pct percent of tm in unit, rounded; undefined without a training max.
export const PercentWeight = (tm: PlanTM | undefined, pct: number, unit: WorkoutUnit | ''): number | undefined =>
    tm === undefined ? undefined : RoundWeight(ConvertUnit((tm.weight * pct) / 100, tm.unit, unit), unit);

export const ParsePlanStructure = (s: string): PlanStructure => {
    try {
        const parsed = JSON.parse(s) as PlanStructure;
        if (parsed && Array.isArray(parsed.slots)) {
            return {
                weeks: Math.min(PLAN_MAX_WEEKS, Math.max(1, Math.round(parsed.weeks) || 1)),
                slots: parsed.slots.map((x) => ({
                    workout_id: x.workout_id,
                    changes: Array.isArray(x.changes) ? x.changes : [],
                })),
                tms: Array.isArray(parsed.tms) ? parsed.tms : [],
                rules: Array.isArray(parsed.rules) ? parsed.rules : [],
                repeat: parsed.repeat === true,
            };
        }
    } catch {
        // fall through
    }
    return EmptyPlanStructure();
};

// StringifyPlanStructure drops changes for weeks the plan no longer has, which the server refuses,
// and training maxes and rules of exercises none of its workouts has any more.
export const StringifyPlanStructure = (s: PlanStructure, keep: (exerciseID: number) => boolean = () => true): string =>
    JSON.stringify({
        weeks: s.weeks,
        slots: s.slots.map((x) => ({workout_id: x.workout_id, changes: x.changes.filter((c) => c.week <= s.weeks)})),
        tms: s.tms.filter((x) => keep(x.exercise_id)),
        rules: s.rules.filter((x) => keep(x.exercise_id)),
        repeat: s.repeat,
    });

// PlanTMOf returns the plan's training max of an exercise.
export const PlanTMOf = (tms: PlanTM[], exerciseID: number): PlanTM | undefined => tms.find((x) => x.exercise_id === exerciseID);

// SetPlanTM returns tms with the training max of tm's exercise replaced by tm.
export const SetPlanTM = (tms: PlanTM[], tm: PlanTM): PlanTM[] => [...tms.filter((x) => x.exercise_id !== tm.exercise_id), tm];

// PlanDone reports whether every workout of the plan has been done. A repeating plan is never done.
export const PlanDone = (p: Pick<TblUserPlan, 'week'>, s: PlanStructure): boolean =>
    s.slots.length === 0 || (!s.repeat && p.week > s.weeks);

// PlanCycleWeek splits a plan's week into its cycle and its week in that cycle, both from 1. A plan
// that does not repeat has one cycle.
export const PlanCycleWeek = (s: PlanStructure, week: number): {cycle: number; week: number} =>
    s.repeat ? {cycle: Math.floor((week - 1) / s.weeks) + 1, week: ((week - 1) % s.weeks) + 1} : {cycle: 1, week};

// PlanTMsAt returns the training maxes of a cycle: each one's weight plus its step for every
// cycle before.
export const PlanTMsAt = (tms: PlanTM[], cycle: number): PlanTM[] =>
    tms.map((x) => ({...x, weight: x.weight + (cycle - 1) * (x.step ?? 0)}));

// NextPlanPosition returns the position after week and slot: the next slot, or the first slot of the
// next week after the last. A week past the plan's last means a plan that does not repeat is done.
// Matches the server.
export const NextPlanPosition = (s: PlanStructure, week: number, slot: number): {week: number; slot: number} => {
    const n = s.slots.length;
    if (n === 0) {
        return {week: s.weeks + 1, slot: 1};
    }
    if (!s.repeat) {
        if (week > s.weeks) {
            return {week: s.weeks + 1, slot: 1};
        }
        return slot + 1 <= n ? {week, slot: slot + 1} : {week: Math.min(week + 1, s.weeks + 1), slot: 1};
    }
    const w = Math.min(week, PLAN_MAX_WEEK);
    if (slot + 1 <= n) {
        return {week: w, slot: slot + 1};
    }
    return w >= PLAN_MAX_WEEK ? {week: w, slot: n} : {week: w + 1, slot: 1};
};

// PrevPlanPosition returns the position before week and slot, or the same one at the plan's start.
export const PrevPlanPosition = (s: PlanStructure, week: number, slot: number): {week: number; slot: number} => {
    const w = s.repeat ? week : Math.min(week, s.weeks + 1);
    if (!s.repeat && w > s.weeks) {
        return {week: s.weeks, slot: Math.max(1, s.slots.length)};
    }
    if (slot > 1) {
        return {week: w, slot: slot - 1};
    }
    if (w > 1) {
        return {week: w - 1, slot: Math.max(1, s.slots.length)};
    }
    return {week: 1, slot: 1};
};

// One step of a workout as a plan sees it: where it is, and which change key finds it.
export type PlanRow = {
    setIdx: number;
    stepIdx: number;
    exercise_id: number;
    nth: number;
    kind: StepKind;
};

// PlanRows lists the steps of a workout in order, each with its exercise and its count among the
// steps of that exercise.
export const PlanRows = (w: WorkoutStructure): PlanRow[] => {
    const seen = new Map<number, number>();
    const rows: PlanRow[] = [];
    w.sets.forEach((set, setIdx) =>
        set.steps.forEach((st, stepIdx) => {
            const nth = (seen.get(st.exercise_id) ?? 0) + 1;
            seen.set(st.exercise_id, nth);
            rows.push({setIdx, stepIdx, exercise_id: st.exercise_id, nth, kind: st.kind});
        })
    );
    return rows;
};

const sameRow = (c: PlanChange, r: PlanRow) => c.exercise_id === r.exercise_id && c.nth === r.nth;

// Rounds belong to a set, not a step, so a rounds change is kept on the set's first row. keyRow
// returns the row a change of field to r is kept on.
const keyRow = (w: WorkoutStructure, r: PlanRow, field: PlanField): PlanRow =>
    field === 'rounds' ? (PlanRows(w).find((x) => x.setIdx === r.setIdx) ?? r) : r;

// PlanStructureAt returns the workout's structure with the slot's changes up to week applied, later
// weeks winning. Week 0 (or less) is the workout as saved. A weight given as a percent is taken from
// tms; without a training max for the exercise the step keeps the weight it had before.
export const PlanStructureAt = (w: WorkoutStructure, slot: PlanSlot, week: number, tms: PlanTM[]): WorkoutStructure => {
    const out = structuredClone(w);
    const changes = slot.changes.filter((c) => c.week <= week).sort((a, b) => a.week - b.week);
    for (const r of PlanRows(w)) {
        const set = out.sets[r.setIdx];
        const st = set.steps[r.stepIdx];
        for (const c of changes) {
            if (!sameRow(c, r)) {
                continue;
            }
            if (c.rounds !== undefined) {
                set.rounds = c.rounds;
            }
            if (c.seconds !== undefined) {
                st.seconds = c.seconds;
            }
            if (c.reps !== undefined) {
                st.reps = c.reps;
            }
            if (c.weight !== undefined) {
                st.weight = c.weight;
            }
            if (c.weight_pct !== undefined) {
                st.weight = PercentWeight(PlanTMOf(tms, r.exercise_id), c.weight_pct, st.unit) ?? st.weight;
            }
            if (c.distance !== undefined) {
                st.distance = c.distance;
            }
        }
    }
    return out;
};

// PlanValue returns a field of a row in a structure from PlanStructureAt.
export const PlanValue = (s: WorkoutStructure, r: PlanRow, field: PlanField): number => {
    const set = s.sets[r.setIdx];
    return field === 'rounds' ? set.rounds : set.steps[r.stepIdx][field];
};

// PlanWeightPct returns the percent of the training max a row's weight is in week, following earlier
// weeks; undefined when the weight is given as a number.
export const PlanWeightPct = (slot: PlanSlot, week: number, r: PlanRow): number | undefined => {
    let pct: number | undefined;
    for (const c of slot.changes.filter((x) => x.week <= week && sameRow(x, r)).sort((a, b) => a.week - b.week)) {
        if (c.weight !== undefined) {
            pct = undefined;
        }
        if (c.weight_pct !== undefined) {
            pct = c.weight_pct;
        }
    }
    return pct;
};

// withChange returns the slot with week's change of row replaced by what edit makes of it, dropped
// when it no longer sets anything.
const withChange = (slot: PlanSlot, week: number, key: PlanRow, edit: (c: PlanChange) => void): PlanSlot => {
    const others = slot.changes.filter((c) => !(c.week === week && sameRow(c, key)));
    const current = slot.changes.find((c) => c.week === week && sameRow(c, key));
    const next: PlanChange = {...(current ?? {week, exercise_id: key.exercise_id, nth: key.nth})};
    edit(next);
    const kept = next.weight_pct !== undefined || PlanFields.some((f) => next[f] !== undefined);
    return {...slot, changes: kept ? [...others, next] : others};
};

// SetPlanValue returns the slot with field of row set to value from week on. A value equal to the
// week before is not stored, so the week goes on following earlier weeks. A weight replaces a
// percent of the training max.
export const SetPlanValue = (
    w: WorkoutStructure,
    slot: PlanSlot,
    week: number,
    r: PlanRow,
    field: PlanField,
    value: number,
    tms: PlanTM[]
): PlanSlot => {
    const key = keyRow(w, r, field);
    const inherited = PlanValue(PlanStructureAt(w, slot, week - 1, tms), key, field);
    const inheritedPct = field === 'weight' ? PlanWeightPct(slot, week - 1, key) : undefined;
    return withChange(slot, week, key, (next) => {
        if (field === 'weight') {
            delete next.weight_pct;
        }
        if (value === inherited && inheritedPct === undefined) {
            delete next[field];
        } else {
            next[field] = value;
        }
    });
};

// SetPlanWeightPct returns the slot with the weight of row given as pct percent of the training max
// from week on. A percent equal to the week before is not stored.
export const SetPlanWeightPct = (slot: PlanSlot, week: number, r: PlanRow, pct: number): PlanSlot =>
    withChange(slot, week, r, (next) => {
        delete next.weight;
        if (pct === PlanWeightPct(slot, week - 1, r)) {
            delete next.weight_pct;
        } else {
            next.weight_pct = pct;
        }
    });

// FillPlanRow returns the slot with the reps and weight (or percent) of row set from targets, one per week
// from week from on. The row's reps, weight and percent changes from that week on are dropped
// first, so earlier weeks stay as they were, and a week equal to the week before stores nothing.
export const FillPlanRow = (
    w: WorkoutStructure,
    slot: PlanSlot,
    r: PlanRow,
    targets: RowTargets[],
    tms: PlanTM[],
    from = 1
): PlanSlot => {
    const changes = slot.changes
        .map((c) => {
            if (!sameRow(c, r) || c.week < from) {
                return c;
            }
            const next = {...c};
            delete next.reps;
            delete next.weight;
            delete next.weight_pct;
            return next;
        })
        .filter((c) => c.weight_pct !== undefined || PlanFields.some((f) => c[f] !== undefined));
    let out: PlanSlot = {...slot, changes};
    targets.forEach((x, i) => {
        const week = from + i;
        if (x.reps !== undefined) {
            out = SetPlanValue(w, out, week, r, 'reps', x.reps, tms);
        }
        if (x.weight !== undefined) {
            out = SetPlanValue(w, out, week, r, 'weight', x.weight, tms);
        }
        if (x.weight_pct !== undefined) {
            out = SetPlanWeightPct(out, week, r, x.weight_pct);
        }
    });
    return out;
};

// PlanChanged reports whether week sets field of row itself, rather than following the week before.
export const PlanChanged = (w: WorkoutStructure, slot: PlanSlot, week: number, r: PlanRow, field: PlanField): boolean => {
    const key = keyRow(w, r, field);
    return slot.changes.some(
        (c) =>
            c.week === week && sameRow(c, key) && (c[field] !== undefined || (field === 'weight' && c.weight_pct !== undefined))
    );
};

// PlanWeightedExercises lists, in order of first appearance, the exercises with a weighted step in
// the plan's workouts, each with the unit of its first weighted step.
export const PlanWeightedExercises = (
    plan: PlanStructure,
    workouts: Map<number, TblUserWorkout>
): Array<{exercise_id: number; unit: WorkoutStep['unit']}> => {
    const out = new Map<number, WorkoutStep['unit']>();
    for (const slot of plan.slots) {
        const w = workouts.get(slot.workout_id);
        if (!w) {
            continue;
        }
        for (const set of ParseStructure(w.structure).sets) {
            for (const st of set.steps) {
                if (st.kind === 'weighted' && !out.has(st.exercise_id)) {
                    out.set(st.exercise_id, st.unit);
                }
            }
        }
    }
    return [...out].map(([exercise_id, unit]) => ({exercise_id, unit}));
};

// SetPlanRule returns rules with the rule of an exercise replaced by rule, or removed without one.
export const SetPlanRule = (rules: PlanRule[], exerciseID: number, rule: PlanRule | undefined): PlanRule[] => [
    ...rules.filter((x) => x.exercise_id !== exerciseID),
    ...(rule ? [rule] : []),
];

// PlanRuleSessions turns an exercise's history into the plan's past sessions of it, oldest first,
// for ReplayRule. Only logs run as part of planID count, and only their weighted steps.
export const PlanRuleSessions = (history: WorkoutLogWithSteps[], planID: number, rule: PlanRule): RuleSession[] =>
    history
        .filter((l) => l.workoutlog.plan_id === planID)
        .sort((a, b) => a.workoutlog.start_time - b.workoutlog.start_time)
        .map((l) => l.steps.filter((st) => st.exercise_id === rule.exercise_id && st.kind === 'weighted'))
        .filter((steps) => steps.length > 0)
        .map((steps) => ({
            hit: SessionHit(
                steps.map((st) => ({
                    target_reps: st.target_reps,
                    actual_reps: st.actual_reps,
                    target_weight: st.target_weight,
                    actual_weight: st.actual_weight,
                    done: st.actual_seconds > 0,
                }))
            ),
            top_weight: Math.max(...steps.map((st) => ConvertUnit(st.target_weight, st.unit, rule.unit))),
        }));

// PlanRuleStates replays each rule over its exercise's history, keyed by exercise id.
export const PlanRuleStates = (
    rules: PlanRule[],
    planID: number,
    histories: Map<number, WorkoutLogWithSteps[]>
): Map<number, {rule: PlanRule; state: RuleState}> =>
    new Map(
        rules.map((rule) => [
            rule.exercise_id,
            {rule, state: ReplayRule(rule, PlanRuleSessions(histories.get(rule.exercise_id) ?? [], planID, rule))},
        ])
    );

// PlanRuleNotes returns a note for each rule whose exercise has a past session in the plan.
export const PlanRuleNotes = (rules: PlanRule[], planID: number, histories: Map<number, WorkoutLogWithSteps[]>): PlanRuleNote[] =>
    rules.flatMap((rule) => {
        const change = LastRuleChange(rule, PlanRuleSessions(histories.get(rule.exercise_id) ?? [], planID, rule));
        return change === null ? [] : [{exercise_id: rule.exercise_id, rule, change}];
    });

// ApplyPlanRules returns the structure with each ruled exercise's weighted steps moved on by its
// rule's state: the weight offset added (see RuleWeight) and, for double progression, its reps set.
export const ApplyPlanRules = (
    w: WorkoutStructure,
    states: Map<number, {rule: PlanRule; state: RuleState}>
): WorkoutStructure => {
    const out = structuredClone(w);
    for (const set of out.sets) {
        for (const st of set.steps) {
            const x = states.get(st.exercise_id);
            if (st.kind !== 'weighted' || x === undefined) {
                continue;
            }
            st.weight = RuleWeight(st.weight, ConvertUnit(x.state.weight_offset, x.rule.unit, st.unit), st.unit);
            if (x.state.reps !== undefined) {
                st.reps = x.state.reps;
            }
        }
    }
    return out;
};

// PlanRuleProjection returns the rule states of workout slotIdx in week as if every earlier run of
// the plan hit its targets, for previewing. slotExercises[i] holds the weighted exercises of workout i.
export const PlanRuleProjection = (
    rules: PlanRule[],
    slotExercises: Array<Set<number>>,
    week: number,
    slotIdx: number
): Map<number, {rule: PlanRule; state: RuleState}> =>
    new Map(
        rules.map((rule) => [
            rule.exercise_id,
            {
                rule,
                state: ProjectRule(
                    rule,
                    RunsBefore(
                        slotExercises.map((x) => x.has(rule.exercise_id)),
                        week,
                        slotIdx
                    )
                ),
            },
        ])
    );

// PlanWorkoutAt returns the workout with the targets of the plan's week, moved on by its rules'
// states, to run.
export const PlanWorkoutAt = (
    w: TblUserWorkout,
    slot: PlanSlot,
    week: number,
    tms: PlanTM[],
    rules: Map<number, {rule: PlanRule; state: RuleState}> = new Map()
): TblUserWorkout => ({
    ...w,
    structure: StringifyStructure(ApplyPlanRules(PlanStructureAt(ParseStructure(w.structure), slot, week, tms), rules)),
});
