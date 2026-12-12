// The structure of a training plan, and the targets each week of it gives a workout.
import {StepKind, TblUserPlan, TblUserWorkout} from '../../api/types';
import {ParseStructure, StringifyStructure, WorkoutStructure} from './structure';

// The values a plan week can change in one step. rounds is the rounds of the set holding the step.
export const PlanFields = ['rounds', 'seconds', 'reps', 'weight', 'distance'] as const;
export type PlanField = (typeof PlanFields)[number];

// PlanChange sets values of one step of a slot's workout for one week and the weeks after it, until
// a later change. The step is the nth step (counting from 1) of exercise_id in the workout, so it
// stays on the same exercise when other steps are added or moved. Missing values are not changed.
export type PlanChange = {week: number; exercise_id: number; nth: number} & Partial<Record<PlanField, number>>;

export type PlanSlot = {
    workout_id: number;
    changes: PlanChange[];
};

export type PlanStructure = {
    // How many times the slots are done in turn.
    weeks: number;
    // The plan's workouts in the order they are done each week.
    slots: PlanSlot[];
};

export const PLAN_MAX_WEEKS = 52;

export const EmptyPlanStructure = (): PlanStructure => ({weeks: 4, slots: []});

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
            };
        }
    } catch {
        // fall through
    }
    return EmptyPlanStructure();
};

// StringifyPlanStructure drops changes for weeks the plan no longer has, which the server refuses.
export const StringifyPlanStructure = (s: PlanStructure): string =>
    JSON.stringify({
        weeks: s.weeks,
        slots: s.slots.map((x) => ({workout_id: x.workout_id, changes: x.changes.filter((c) => c.week <= s.weeks)})),
    });

// PlanDone reports whether every workout of the plan has been done.
export const PlanDone = (p: Pick<TblUserPlan, 'week'>, s: PlanStructure): boolean => p.week > s.weeks || s.slots.length === 0;

// NextPlanPosition returns the position after week and slot: the next slot, or the first slot of the
// next week after the last. A week past the plan's last means it is done. Matches the server.
export const NextPlanPosition = (s: PlanStructure, week: number, slot: number): {week: number; slot: number} => {
    if (week > s.weeks || s.slots.length === 0) {
        return {week: s.weeks + 1, slot: 1};
    }
    if (slot + 1 <= s.slots.length) {
        return {week, slot: slot + 1};
    }
    return {week: Math.min(week + 1, s.weeks + 1), slot: 1};
};

// PrevPlanPosition returns the position before week and slot, or the same one at the plan's start.
export const PrevPlanPosition = (s: PlanStructure, week: number, slot: number): {week: number; slot: number} => {
    const w = Math.min(week, s.weeks + 1);
    if (w > s.weeks) {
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
// weeks winning. Week 0 (or less) is the workout as saved.
export const PlanStructureAt = (w: WorkoutStructure, slot: PlanSlot, week: number): WorkoutStructure => {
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

// SetPlanValue returns the slot with field of row set to value from week on. A value equal to the
// week before is not stored, so the week goes on following earlier weeks.
export const SetPlanValue = (
    w: WorkoutStructure,
    slot: PlanSlot,
    week: number,
    r: PlanRow,
    field: PlanField,
    value: number
): PlanSlot => {
    const key = keyRow(w, r, field);
    const inherited = PlanValue(PlanStructureAt(w, slot, week - 1), key, field);
    const others = slot.changes.filter((c) => !(c.week === week && sameRow(c, key)));
    const current = slot.changes.find((c) => c.week === week && sameRow(c, key));
    const next: PlanChange = {...(current ?? {week, exercise_id: key.exercise_id, nth: key.nth})};
    if (value === inherited) {
        delete next[field];
    } else {
        next[field] = value;
    }
    const kept = PlanFields.some((f) => next[f] !== undefined);
    return {...slot, changes: kept ? [...others, next] : others};
};

// PlanChanged reports whether week sets field of row itself, rather than following the week before.
export const PlanChanged = (w: WorkoutStructure, slot: PlanSlot, week: number, r: PlanRow, field: PlanField): boolean => {
    const key = keyRow(w, r, field);
    return slot.changes.some((c) => c.week === week && sameRow(c, key) && c[field] !== undefined);
};

// PlanWorkoutAt returns the workout with the targets of the plan's week, to run.
export const PlanWorkoutAt = (w: TblUserWorkout, slot: PlanSlot, week: number): TblUserWorkout => ({
    ...w,
    structure: StringifyStructure(PlanStructureAt(ParseStructure(w.structure), slot, week)),
});
