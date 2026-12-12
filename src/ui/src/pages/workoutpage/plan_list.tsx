import {useMemo, useState} from 'preact/hooks';
import {TblUserExercise, TblUserPlan, TblUserWorkout} from '../../api/types';
import {DropdownButton} from '../../components/drop_down_button';
import {PlanBuilderPanel} from './plan_builder_panel';
import {NextPlanPosition, ParsePlanStructure, PlanCycleWeek, PlanDone, PrevPlanPosition} from './plan';
import {messages as t} from '@i18n';

type PlanPanelProps = {
    plan: TblUserPlan;
    workouts: TblUserWorkout[];
    exercises: TblUserExercise[];
    updatePlan: (p: TblUserPlan) => Promise<void>;
    deletePlan: (p: TblUserPlan) => void;
    // Moves the plan's next workout to week and slot.
    setPosition: (p: TblUserPlan, week: number, slot: number) => void;
    // Runs the plan's next workout.
    startPlan: (p: TblUserPlan) => void;
    // The slots, counting from 1, with a loaded log in the plan's current week.
    loggedSlots: Set<number>;
};

export function PlanPanel(p: PlanPanelProps) {
    const [showEdit, setShowEdit] = useState(false);

    const plan = p.plan;
    const structure = useMemo(() => ParsePlanStructure(plan.structure), [plan.structure]);
    const workoutMap = useMemo(() => new Map(p.workouts.map((w) => [w.id, w])), [p.workouts]);
    const done = PlanDone(plan, structure);
    const workoutName = (id: number) => workoutMap.get(id)?.name ?? t.plan_deleted_workout;
    const next = done ? null : structure.slots[plan.slot - 1];
    const at = PlanCycleWeek(structure, plan.week);
    const positionText = structure.repeat
        ? t.plan_cycle_position(at.cycle, at.week, structure.weeks)
        : t.plan_position(plan.week, structure.weeks);

    const actions = [
        {label: t.common_edit, onClick: () => setShowEdit(true)},
        ...(done
            ? []
            : [
                  {
                      label: t.plan_skip,
                      onClick: () => {
                          const n = NextPlanPosition(structure, plan.week, plan.slot);
                          p.setPosition(plan, n.week, n.slot);
                      },
                  },
              ]),
        ...(plan.week === 1 && plan.slot === 1
            ? []
            : [
                  {
                      label: t.plan_back,
                      onClick: () => {
                          const n = PrevPlanPosition(structure, plan.week, plan.slot);
                          p.setPosition(plan, n.week, n.slot);
                      },
                  },
                  {label: t.plan_restart, onClick: () => p.setPosition(plan, 1, 1)},
              ]),
        {label: t.common_delete, dangerous: true, onClick: () => p.deletePlan(plan)},
    ];

    return (
        <>
            <div className="w-full surface-1 flex flex-col gap-2">
                <div className="flex items-center gap-2">
                    <div className="flex-1 min-w-0 flex flex-col gap-1">
                        <h2 className="word-break-word">{plan.name}</h2>
                        <small className="word-break-word">
                            {done ? t.plan_finished : positionText}
                            {next ? ` - ${t.plan_next(workoutName(next.workout_id))}` : ''}
                            {plan.note ? ` - ${plan.note}` : ''}
                        </small>
                    </div>
                    {!done && (
                        <button className="btn-success" onClick={() => p.startPlan(plan)}>
                            {t.workout_start}
                        </button>
                    )}
                    <DropdownButton ariaLabel={t.common_actions_for(plan.name)} actions={actions} />
                </div>
                {!done && structure.slots.length > 1 && (
                    <div className="flex flex-col gap-1">
                        <small>{t.plan_this_week}</small>
                        <ol className="flex flex-col gap-1">
                            {structure.slots.map((slot, i) => {
                                const name = workoutName(slot.workout_id);
                                const text =
                                    i + 1 < plan.slot
                                        ? p.loggedSlots.has(i + 1)
                                            ? t.plan_slot_done(name)
                                            : t.plan_slot_skipped(name)
                                        : i + 1 === plan.slot
                                          ? t.plan_slot_next(name)
                                          : name;
                                return (
                                    <li key={i} className="word-break-word">
                                        {i + 1 === plan.slot ? <strong>{text}</strong> : text}
                                    </li>
                                );
                            })}
                        </ol>
                    </div>
                )}
            </div>
            {showEdit && (
                <PlanBuilderPanel
                    workouts={p.workouts}
                    exercises={p.exercises}
                    title={t.plan_edit_title}
                    submitLabel={t.common_save}
                    initial={plan}
                    onSubmit={(x) => p.updatePlan(x).then(() => setShowEdit(false))}
                    onCancel={() => setShowEdit(false)}
                />
            )}
        </>
    );
}
