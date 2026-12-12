import {Dispatch, StateUpdater, useCallback, useEffect, useRef, useState} from 'preact/hooks';
import {BaseState} from '../../state/basestate';
import {
    ApiDeleteUserExercise,
    ApiDeleteUserPlan,
    ApiError,
    ApiDeleteUserWorkout,
    ApiDeleteUserWorkoutLog,
    ApiGetExerciseHistory,
    ApiGetUserExercises,
    ApiGetUserPlans,
    ApiGetUserWorkoutLogs,
    ApiGetUserWorkouts,
    ApiNewUserExercise,
    ApiNewUserPlan,
    ApiNewUserWorkout,
    ApiNewUserWorkoutLog,
    ApiSetUserPlanPosition,
    ApiUpdateUserExercise,
    ApiUpdateUserPlan,
    ApiUpdateUserWorkout,
    ApiUpdateUserWorkoutLog,
} from '../../api/api';
import {
    NewWorkoutLog,
    TblUserExercise,
    TblUserPlan,
    TblUserWorkout,
    TblUserWorkoutStepLog,
    UserTimeFormat,
    WorkoutLogWithSteps,
} from '../../api/types';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {GetErrorHandler, RefreshOnUnauthorized} from '../../utils/error';
import {AddExercisePanel, ExerciseEditPanel} from './exercise_panel';
import {WorkoutBuilderPanel} from './workout_builder_panel';
import {WorkoutEditPanel} from './workout_list';
import {AddRestExercise, AddSampleWorkout, HasRestExercise} from './presets';
import {ParseStructure} from './structure';
import {FixRunUnits, RunState, StartRun} from './run_state';
import {Runner} from './runner';
import {WorkoutLogPanel} from './history_panel';
import {ExercisePage} from './exercise_page';
import {PlanBuilderPanel} from './plan_builder_panel';
import {PlanPanel} from './plan_list';
import {ParsePlanStructure, PlanCycleWeek, PlanRuleNotes, PlanRuleStates, PlanTMsAt, PlanWorkoutAt} from './plan';
import {LocalClearWorkoutRun, LocalGetWorkoutRun, LocalStoreWorkoutRun} from '../../utils/localstate';
import {Tabs} from '../../components/tabs';
import {LIST_PAGE_SIZE, LoadMore, useListPaging} from '../../components/load_more';
import {messages as t} from '@i18n';

// How many runs the app loads at login: one page, so each Load more fetches the next runs.
export const WORKOUT_HISTORY_FETCH_SIZE = LIST_PAGE_SIZE;

export const WORKOUT_ROUTE = '#workout';
export const WORKOUT_EXERCISES_ROUTE = '#workout/exercises';
export const WORKOUT_HISTORY_ROUTE = '#workout/history';
export const WORKOUT_PLANS_ROUTE = '#workout/plans';

// ExerciseRoute is the route of one exercise's page.
export const ExerciseRoute = (id: number) => `${WORKOUT_EXERCISES_ROUTE}/${id}`;

// ExerciseIDFromRoute returns the exercise id of an exercise page route, or null for any other route.
export const ExerciseIDFromRoute = (route: string): number | null => {
    const m = /^#workout\/exercises\/(\d+)$/.exec(route);
    if (m === null) {
        return null;
    }
    const id = Number(m[1]);
    return Number.isSafeInteger(id) && id > 0 ? id : null;
};

const WORKOUT_TABS = [
    {href: WORKOUT_ROUTE, label: t.workout_tab_workouts},
    {href: WORKOUT_PLANS_ROUTE, label: t.workout_tab_plans},
    {href: WORKOUT_EXERCISES_ROUTE, label: t.workout_tab_exercises},
    {href: WORKOUT_HISTORY_ROUTE, label: t.workout_tab_history},
];

type WorkoutPageProps = BaseState & {
    // The hash route that opened the page; picks the tab.
    route: string;
    // The runs loaded so far, newest first. Held by the app so leaving the page keeps what Load
    // more fetched, like the food log.
    workoutLogs: WorkoutLogWithSteps[];
    setWorkoutLogs: Dispatch<StateUpdater<WorkoutLogWithSteps[]>>;
};

const sortExercises = (e: TblUserExercise[]) => [...e].sort((a, b) => a.name.localeCompare(b.name));
const sortWorkouts = (w: TblUserWorkout[]) => [...w].sort((a, b) => a.name.localeCompare(b.name));
const sortPlans = (p: TblUserPlan[]) => [...p].sort((a, b) => a.name.localeCompare(b.name));

export function WorkoutPage({route, workoutLogs: logs, setWorkoutLogs: setLogs, ...state}: WorkoutPageProps) {
    const tab = WORKOUT_TABS.some((x) => x.href === route) ? route : WORKOUT_ROUTE;
    const [exercises, setExercises] = useState<TblUserExercise[]>([]);
    const [exercisesLoaded, setExercisesLoaded] = useState<boolean>(false);
    const [workouts, setWorkouts] = useState<TblUserWorkout[]>([]);
    const [plans, setPlans] = useState<TblUserPlan[]>([]);
    const [run, setRunState] = useState<RunState | null>(() => FixRunUnits(LocalGetWorkoutRun()));
    const [showAddPanel, setShowAddPanel] = useState<boolean>(false);
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);

    // A panel opened on one tab does not follow to another.
    useEffect(() => setShowAddPanel(false), [tab]);

    // eslint-disable-next-line react-hooks/exhaustive-deps
    const handleErr = useCallback(GetErrorHandler(setErrorMsg, state.doRefresh), [state.doRefresh]);

    // The steps each exercise of the run had the last time it was done, for the runner's hint.
    const [lastTime, setLastTime] = useState<Map<number, TblUserWorkoutStepLog[]>>(new Map());
    const runKey = run === null ? null : run.started_at;
    // The run the hints being loaded are for, so a fetch from an earlier run cannot add to them.
    const hintRunKey = useRef<number | null>(null);
    useEffect(() => {
        hintRunKey.current = runKey;
        setLastTime(new Map());
        if (run === null) {
            return;
        }
        // Timed steps (rest, planks) have nothing to beat but time, so they get no hint.
        const ids = new Set<number>();
        for (const st of run.steps) {
            if (!st.between && st.exercise_id > 0 && st.kind !== 'timed') {
                ids.add(st.exercise_id);
            }
        }
        for (const id of ids) {
            ApiGetExerciseHistory(id, 1)
                .then((last) => {
                    if (hintRunKey.current === runKey) {
                        setLastTime((m) => new Map(m).set(id, last.length > 0 ? last[0].steps : []));
                    }
                })
                .catch((e: unknown) => {
                    // The hint is optional, so a failed load only leaves it out, without an error
                    // over the running workout. An ended session still goes back to the login.
                    if (e instanceof ApiError && e.isUnauthorizedError()) {
                        state.doRefresh();
                    }
                });
        }
        // Loaded once per run: runKey changes only when a new run starts.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [runKey]);

    const paging = useListPaging({
        total: logs.length,
        firstFetchSize: WORKOUT_HISTORY_FETCH_SIZE,
        onUnauthorized: state.doRefresh,
        fetchOlder: (n: number) =>
            ApiGetUserWorkoutLogs(n, logs.length).then((older: WorkoutLogWithSteps[]) => {
                setLogs((ls) => {
                    const have = new Set(ls.map((x) => x.workoutlog.id));
                    return [...ls, ...older.filter((x) => !have.has(x.workoutlog.id))];
                });
                return older.length;
            }),
    });

    useEffect(() => {
        Promise.all([ApiGetUserExercises(), ApiGetUserWorkouts(), ApiGetUserPlans()])
            .then(([e, w, pl]) => {
                setExercises(sortExercises(e));
                setExercisesLoaded(true);
                setWorkouts(sortWorkouts(w));
                setPlans(sortPlans(pl));
            })
            .catch(handleErr);
    }, [handleErr]);

    // The server moves a plan's next workout on saves and runs, so plans are read back after them.
    const reloadPlans = () =>
        ApiGetUserPlans()
            .then((pl) => setPlans(sortPlans(pl)))
            .catch(handleErr);

    // The add and update saves reject with the API error so the form can show it.
    const addExercise = (e: TblUserExercise): Promise<void> => {
        return ApiNewUserExercise(e)
            .then((created) => {
                setExercises((xs) => sortExercises([...xs, created]));
                setShowAddPanel(false);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const updateExercise = (e: TblUserExercise): Promise<void> => {
        return ApiUpdateUserExercise(e)
            .then(() => setExercises((xs) => sortExercises(xs.map((x) => (x.id === e.id ? e : x)))))
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const deleteExercise = (e: TblUserExercise) => {
        const usedIn = workouts.filter((w) =>
            ParseStructure(w.structure).sets.some((b) => b.steps.some((s) => s.exercise_id === e.id))
        ).length;
        if (!confirm(t.workout_delete_exercise_confirm(e.name, usedIn))) {
            return;
        }
        ApiDeleteUserExercise(e)
            .then(() => setExercises((xs) => xs.filter((x) => x.id !== e.id)))
            .catch(handleErr);
    };

    const addWorkout = (w: TblUserWorkout): Promise<void> => {
        return ApiNewUserWorkout(w)
            .then((created) => {
                setWorkouts((ws) => sortWorkouts([...ws, created]));
                setShowAddPanel(false);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const updateWorkout = (w: TblUserWorkout): Promise<void> => {
        return ApiUpdateUserWorkout(w)
            .then(() => setWorkouts((ws) => sortWorkouts(ws.map((x) => (x.id === w.id ? w : x)))))
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const deleteWorkout = (w: TblUserWorkout) => {
        if (!confirm(t.workout_delete_confirm(w.name))) {
            return;
        }
        ApiDeleteUserWorkout(w)
            .then(() => setWorkouts((ws) => ws.filter((x) => x.id !== w.id)))
            .catch(handleErr);
    };

    const addPlan = (pl: TblUserPlan): Promise<void> => {
        return ApiNewUserPlan(pl)
            .then((created) => {
                setPlans((ps) => sortPlans([...ps, created]));
                setShowAddPanel(false);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const updatePlan = (pl: TblUserPlan): Promise<void> => {
        return ApiUpdateUserPlan(pl)
            .then(() => {
                setPlans((ps) => sortPlans(ps.map((x) => (x.id === pl.id ? pl : x))));
                void reloadPlans();
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const deletePlan = (pl: TblUserPlan) => {
        if (!confirm(t.plan_delete_confirm(pl.name))) {
            return;
        }
        ApiDeleteUserPlan(pl)
            .then(() => setPlans((ps) => ps.filter((x) => x.id !== pl.id)))
            .catch(handleErr);
    };

    const setPlanPosition = (pl: TblUserPlan, week: number, slot: number) => {
        ApiSetUserPlanPosition(pl.id, week, slot).then(reloadPlans).catch(handleErr);
    };

    const mergeExercises = (added: TblUserExercise[]) =>
        setExercises((xs) => {
            const ids = new Set(xs.map((x) => x.id));
            return sortExercises([...xs, ...added.filter((a) => !ids.has(a.id))]);
        });

    const addRest = () => {
        AddRestExercise(exercises)
            .then((rest) => mergeExercises([rest]))
            .catch(handleErr);
    };

    const addSample = () => {
        AddSampleWorkout(exercises)
            .then((r) => {
                mergeExercises(r.exercises);
                setWorkouts((ws) => sortWorkouts([...ws, r.workout]));
            })
            .catch(handleErr);
    };

    const setRun = (s: RunState) => {
        LocalStoreWorkoutRun(s);
        setRunState(s);
    };

    const endRun = () => {
        LocalClearWorkoutRun();
        setRunState(null);
        setErrorMsg(null);
    };

    const startWorkout = (w: TblUserWorkout) => {
        const s = StartRun(w, exercises, Date.now());
        if (!s) {
            setErrorMsg(t.workout_no_steps_error);
            return;
        }
        setErrorMsg(null);
        setRun(s);
    };

    // planLabel names the plan and week a log was run as; undefined outside a plan or once the plan
    // is deleted.
    const planLabel = (l: WorkoutLogWithSteps): string | undefined => {
        const pl = plans.find((x) => x.id === l.workoutlog.plan_id);
        if (pl === undefined) {
            return undefined;
        }
        const s = ParsePlanStructure(pl.structure);
        const at = PlanCycleWeek(s, l.workoutlog.plan_week);
        return s.repeat ? t.plan_log_label_cycle(pl.name, at.cycle, at.week) : t.plan_log_label(pl.name, l.workoutlog.plan_week);
    };

    // startPlan runs the plan's next workout with that week's targets, moved on by the plan's rules
    // from the history of each ruled exercise in the workout.
    const startPlan = (pl: TblUserPlan) => {
        const plan = ParsePlanStructure(pl.structure);
        const slot = plan.slots[pl.slot - 1];
        const w = slot === undefined ? undefined : workouts.find((x) => x.id === slot.workout_id);
        if (slot === undefined || w === undefined) {
            setErrorMsg(t.plan_missing_workout_error);
            return;
        }
        const inWorkout = new Set(ParseStructure(w.structure).sets.flatMap((x) => x.steps.map((st) => st.exercise_id)));
        const rules = plan.rules.filter((r) => inWorkout.has(r.exercise_id));
        Promise.all(rules.map((r) => ApiGetExerciseHistory(r.exercise_id).then((h) => [r.exercise_id, h] as const)))
            .then((histories) => {
                const at = PlanCycleWeek(plan, pl.week);
                const byExercise = new Map(histories);
                const states = PlanRuleStates(rules, pl.id, byExercise);
                const s = StartRun(PlanWorkoutAt(w, slot, at.week, PlanTMsAt(plan.tms, at.cycle), states), exercises, Date.now());
                if (!s) {
                    setErrorMsg(t.workout_no_steps_error);
                    return;
                }
                setErrorMsg(null);
                const notes = PlanRuleNotes(rules, pl.id, byExercise);
                setRun({...s, plan: {id: pl.id, week: pl.week, slot: pl.slot, notes}});
            })
            .catch(handleErr);
    };

    // saveRun rejects with the API error so the run summary can show it next to Save.
    const saveRun = (log: NewWorkoutLog): Promise<void> => {
        return ApiNewUserWorkoutLog(log)
            .then((created) => {
                setLogs((ls) => [created, ...ls]);
                if (log.workoutlog.plan_id !== null) {
                    void reloadPlans();
                }
                endRun();
                window.location.hash = WORKOUT_HISTORY_ROUTE;
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const updateLog = (log: WorkoutLogWithSteps) => {
        ApiUpdateUserWorkoutLog(log)
            .then((updated) => setLogs((ls) => ls.map((x) => (x.workoutlog.id === updated.workoutlog.id ? updated : x))))
            .catch(handleErr);
    };

    const deleteLog = (log: WorkoutLogWithSteps) => {
        if (!confirm(t.workout_log_delete_confirm(log.workoutlog.name))) {
            return;
        }
        ApiDeleteUserWorkoutLog(log.workoutlog)
            .then(() => setLogs((ls) => ls.filter((x) => x.workoutlog.id !== log.workoutlog.id)))
            .catch(handleErr);
    };

    if (run) {
        return (
            <div className="my-4">
                <ErrorDiv errorMsg={errorMsg} />
                <Runner run={run} lastTime={lastTime} setRun={setRun} onSave={saveRun} onDiscard={endRun} />
            </div>
        );
    }

    const exerciseID = ExerciseIDFromRoute(route);
    if (exerciseID !== null) {
        return (
            <div className="pt-4">
                <ErrorDiv errorMsg={errorMsg} />
                {exercisesLoaded && (
                    <ExercisePage
                        // A new page per exercise, so nothing of the last one (history, errors, paging) stays.
                        key={exerciseID}
                        exercise={exercises.find((e) => e.id === exerciseID)}
                        exerciseID={exerciseID}
                        user={state.user}
                        backHref={WORKOUT_EXERCISES_ROUTE}
                        onUnauthorized={state.doRefresh}
                    />
                )}
            </div>
        );
    }

    return (
        <div className="pt-4">
            <Tabs label={t.workout_tabs_label} tabs={WORKOUT_TABS} selected={tab}>
                <ErrorDiv errorMsg={errorMsg} />

                {tab === WORKOUT_ROUTE && (
                    <>
                        <div className="flex justify-evenly mb-4">
                            <button onClick={() => setShowAddPanel(true)}>{t.workout_new_workout}</button>
                        </div>

                        {showAddPanel && (
                            <WorkoutBuilderPanel
                                exercises={exercises}
                                user={state.user}
                                title={t.workout_new_workout}
                                submitLabel={t.common_create}
                                onSubmit={addWorkout}
                                onCancel={() => setShowAddPanel(false)}
                            />
                        )}

                        <div className="flex flex-col gap-4">
                            {workouts.length === 0 ? (
                                <div className="flex flex-col items-start gap-2">
                                    <p>{t.workout_no_workouts_yet}</p>
                                    <button onClick={addSample}>{t.workout_add_sample}</button>
                                </div>
                            ) : (
                                workouts.map((w) => (
                                    <WorkoutEditPanel
                                        key={w.id}
                                        exercises={exercises}
                                        user={state.user}
                                        workout={w}
                                        addWorkout={addWorkout}
                                        updateWorkout={updateWorkout}
                                        deleteWorkout={deleteWorkout}
                                        startWorkout={startWorkout}
                                    />
                                ))
                            )}
                        </div>
                    </>
                )}

                {tab === WORKOUT_PLANS_ROUTE && (
                    <>
                        {workouts.length > 0 && (
                            <div className="flex justify-evenly mb-4">
                                <button onClick={() => setShowAddPanel(true)}>{t.plan_new}</button>
                            </div>
                        )}

                        {showAddPanel && (
                            <PlanBuilderPanel
                                workouts={workouts}
                                exercises={exercises}
                                title={t.plan_new}
                                submitLabel={t.common_create}
                                onSubmit={addPlan}
                                onCancel={() => setShowAddPanel(false)}
                            />
                        )}

                        <div className="flex flex-col gap-4">
                            {plans.length === 0 ? (
                                <p>{workouts.length === 0 ? t.plan_needs_workouts : t.plan_no_plans_yet}</p>
                            ) : (
                                plans.map((pl) => (
                                    <PlanPanel
                                        key={pl.id}
                                        plan={pl}
                                        workouts={workouts}
                                        exercises={exercises}
                                        updatePlan={updatePlan}
                                        deletePlan={deletePlan}
                                        setPosition={setPlanPosition}
                                        startPlan={startPlan}
                                        loggedSlots={
                                            new Set(
                                                logs
                                                    .filter(
                                                        (l) =>
                                                            l.workoutlog.plan_id === pl.id && l.workoutlog.plan_week === pl.week
                                                    )
                                                    .map((l) => l.workoutlog.plan_slot)
                                            )
                                        }
                                    />
                                ))
                            )}
                        </div>
                    </>
                )}

                {tab === WORKOUT_EXERCISES_ROUTE && (
                    <>
                        <div className="flex justify-evenly mb-4">
                            <button onClick={() => setShowAddPanel(true)}>{t.workout_new_exercise}</button>
                            {!HasRestExercise(exercises) && <button onClick={addRest}>{t.workout_add_rest_exercise}</button>}
                        </div>

                        {showAddPanel && (
                            <AddExercisePanel
                                title={t.workout_new_exercise}
                                submitLabel={t.common_create}
                                onSubmit={addExercise}
                                onCancel={() => setShowAddPanel(false)}
                            />
                        )}

                        <div className="flex flex-col gap-4">
                            {exercises.length === 0 ? (
                                <p>{t.workout_no_exercises_yet}</p>
                            ) : (
                                exercises.map((e) => (
                                    <ExerciseEditPanel
                                        key={e.id}
                                        exercise={e}
                                        href={ExerciseRoute(e.id)}
                                        updateExercise={updateExercise}
                                        deleteExercise={deleteExercise}
                                    />
                                ))
                            )}
                        </div>
                    </>
                )}

                {tab === WORKOUT_HISTORY_ROUTE && (
                    <div className="flex flex-col gap-4">
                        {logs.length === 0 ? (
                            <p>{t.workout_no_history_yet}</p>
                        ) : (
                            <div ref={paging.listRef} className="contents">
                                {logs.slice(0, paging.shown).map((l) => (
                                    <WorkoutLogPanel
                                        key={l.workoutlog.id}
                                        log={l}
                                        planLabel={planLabel(l)}
                                        hour12={state.user.time_format === UserTimeFormat.Hour12}
                                        updateLog={updateLog}
                                        deleteLog={deleteLog}
                                    />
                                ))}
                            </div>
                        )}
                        <LoadMore paging={paging} itemsName={t.workout_items} />
                    </div>
                )}
            </Tabs>
        </div>
    );
}
