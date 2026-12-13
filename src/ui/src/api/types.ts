// Units a weighted or distance step can use; timed and reps steps have none ('').
export const WorkoutUnitValues = ['kg', 'lb', 'm', 'km', 'mi', 'yd'] as const;
export type WorkoutUnit = (typeof WorkoutUnitValues)[number];

export type TblUser = {
    id: number;
    name: string;
    created: string;

    // settings
    user_id: number;
    theme: string;
    show_diabetes: boolean;
    caloric_calc_method: string;
    insulin_sensitivity_factor: number;
    event_history_fetch_limit: number;
    target_blood_sugar: number;
    session_expire_time_seconds: number;
    time_format: string;
    date_format: string;
    event_log_trailing_rows: number;
    day_time_offset_seconds: number;
    fill_eventlog_from_last: boolean;
    timespan_history_fetch_limit: number;
    custom_css: string;
    misc_settings: string;
    // The UI language code, or empty to follow the browser. Changing it reloads the page.
    language: string;
    // The units new weighted and distance workout steps start with.
    weight_unit: WorkoutUnit;
    distance_unit: WorkoutUnit;
};

export type TblUpdateUser = {
    user: TblUser;
    new_password: string;
};

export type TblConfig = {
    version: string;
};

export type ServerTime = {
    time: number;
};

export type TblUserEvent = {
    id: number;
    user_id: number;
    name: string;
};

export type TblUserEventLog = {
    id: number;
    user_id: number;
    event_id: number;
    created: number;
    user_time: number;
    event: string;
    net_carbs: number;
    blood_glucose: number;
    blood_glucose_target: number;
    insulin_sensitivity_factor: number;
    insulin_to_carb_ratio: number;
    recommended_insulin_amount: number;
    actual_insulin_taken: number;
};

export type TblUserFood = {
    id: number;
    user_id: number;
    name: string;
    unit: string;
    note: string;
    portion: number;
    protein: number;
    carb: number;
    fibre: number;
    fat: number;
};

export type TblUserFoodLog = {
    id: number;
    user_id: number;
    eventlog_id: number;
    food_id: number | null;
    created: number;
    user_time: number;
    name: string;

    event: string;
    unit: string;

    portion: number;
    protein: number;
    carb: number;
    fibre: number;
    fat: number;
};

export type TblUserFoodLogWithKey = TblUserFoodLog & {
    key: number;
};

export type UserEventFoodLog = {
    eventlog: TblUserEventLog;
    foodlogs: TblUserFoodLog[];
    total_protein: number;
    total_carb: number;
    total_fibre: number;
    total_fat: number;
};

export type UpdateUserEventLog = {
    eventlog: TblUserEventLog;
    foodlogs: TblUserFoodLog[];
};

export type InsertUserFoodLog = {
    name: string;
    event: string;
    unit: string;
    portion: number;
    protein: number;
    carb: number;
    fibre: number;
    fat: number;
};

export type CreateUserEventLog = {
    event: TblUserEvent;
    foods: InsertUserFoodLog[];
    blood_glucose: number;
    blood_glucose_target: number;
    insulin_sensitivity_factor: number;
    insulin_to_carb_ratio: number;
    recommended_insulin_amount: number;
    actual_insulin_taken: number;
    created_time: number;
};

export type TblUserBodyLog = {
    id: number;
    user_id: number;
    created: number;
    user_time: number;
};

export type TblUserBodyMetric = {
    id: number;
    user_id: number;
    name: string;
    unit: string;
};

export type TblUserBodyLogMetric = {
    bodylog_id: number;
    body_metric_id: number;
    value: number;
};

export type UserBodyLog = {
    bodylog: TblUserBodyLog;
    metrics: TblUserBodyLogMetric[];
};

export type TblDataSource = {
    id: number;
    created: number;
    name: string;
    url: string;
    notes: string;
};
export type TblDataSourceFood = {
    id: number;
    data_source_id: number;
    created: number;

    name: string;
    unit: string;
    portion: number;
    protein: number;
    carb: number;
    fibre: number;
    fat: number;
    data_source_row_int_id: number;
};

export const GoalTargetColumnValues = [
    'CALORIES',
    'NET_CARBS',
    'FAT',
    'CARBS',
    'FIBRE',
    'PROTEIN',
    'BLOOD_SUGAR',
    'BODY_METRIC',
    'TIME',
] as const;
export type GoalTargetColumn = (typeof GoalTargetColumnValues)[number];

export const GoalAggregationTypeValues = ['SUM', 'AVG', 'MIN', 'MAX'] as const;
export type GoalAggregationType = (typeof GoalAggregationTypeValues)[number];

export const GoalComparisonTypeValues = [
    'EQUAL_TO',
    'LESS_THAN',
    'GREATER_THAN',
    'LESS_THAN_OR_EQUAL_TO',
    'GREATER_THAN_OR_EQUAL_TO',
] as const;
export type GoalComparisonType = (typeof GoalComparisonTypeValues)[number];

export const GoalTimeExprValues = ['HOURLY', 'DAILY', 'WEEKLY', 'MONTHLY', 'YEARLY'] as const;
export type GoalTimeExpr = (typeof GoalTimeExprValues)[number];

export type TblUserGoal = {
    id: number;
    user_id: number;
    created: number;
    name: string;
    target_value: number;
    target_col: GoalTargetColumn;
    target_metric: string;
    aggregation_type: GoalAggregationType;
    value_comparison: GoalComparisonType;
    time_expr: GoalTimeExpr;
};

export type TblUserTag = {
    namespace: string;
    name: string;
};

export type TblUserTimespan = {
    id: number;
    user_id: number;
    created: number;

    start_time: number;
    stop_time: number;

    note: string | null;
};

export type TaggedTimespan = {
    timespan: TblUserTimespan;
    tags: TblUserTag[];
};

export type TblUserActivity = {
    id: number;
    name: string;
    duration: number;
    note: string;
};

export type ActivityWithTag = {
    activity: TblUserActivity;
    tag: TblUserTag;
};

export type NewUserActivityRequest = {
    name: string;
    tag_namespace: string;
    tag_name: string;
    duration: number;
    note: string;
};

export type UpdateUserActivityRequest = {
    id: number;
    name: string;
    tag_namespace: string;
    tag_name: string;
    duration: number;
    note: string;
};

// "random" suggests one linked activity at random when a reminder fires; "all" shows
// every linked activity at once.
export type ReminderActivityMode = 'random' | 'all';

export type ReminderAlarmMode = 'reminder' | 'alarm';

export type TblUserReminder = {
    id: number;
    name: string;
    enabled: boolean;
    interval_minutes: number;
    last_activity_at: number;
    activity_mode: ReminderActivityMode;
    sound: string;
    alarm_mode: ReminderAlarmMode;
    // Minimal cron-like schedule string: "D:HHMM-HHMM" windows (day 0=Sun..6=Sat)
    // joined by the ASCII Unit Separator - see utils/reminder_schedule.ts, which
    // mirrors goalspage/goal_progress.ts's tag encoding. Empty string means the
    // reminder never fires.
    cron: string;
    // JSON object mapping activity ID -> the currently running timespan ID for that
    // activity, e.g. '{"3":41}'. Lets a start/stop timer survive a page reload or a
    // different device. See utils/active_timers.ts for parse/stringify helpers.
    active_timers: string;
};

export type ReminderWithActivities = {
    reminder: TblUserReminder;
    activities: ActivityWithTag[];
};

export type NewUserReminder = {
    reminder: TblUserReminder;
    activity_ids: number[];
};

export type SetUserReminderActivitiesRequest = {
    reminder_id: number;
    activity_ids: number[];
};

// A personal access token, without its secret. scopes reads like "food:read,workout:write,create_goal";
// expires and last_used are 0 for never.
export type TblUserAccessToken = {
    id: number;
    user_id: number;
    created: number;
    name: string;
    scopes: string;
    expires: number;
    last_used: number;
};

export type UserSession = {
    created: number;
    expires: number;
    user_agent: string;
    token_id: string;
    is_current: boolean;
};

export type TblUserDashboard = {
    id: number;
    user_id: number;
    name: string;
    data: string;
};

export type TblUserTagColor = {
    user_id: number;
    namespace: string;
    color: string;
};

export enum UserTimeFormat {
    Auto = '24-hour',
    Hour24 = '24-hour',
    Hour12 = '12-hour',
}

export const StepKindValues = ['timed', 'reps', 'weighted', 'distance'] as const;
export type StepKind = (typeof StepKindValues)[number];

export type TblUserExercise = {
    id: number;
    user_id: number;
    name: string;
    note: string;
};

// A workout's structure as the API sends it: its sets of steps, and what the runner plays.
export type WorkoutStep = {
    exercise_id: number;
    kind: StepKind;
    seconds: number;
    reps: number;
    weight: number;
    distance: number;
    // '' for timed and reps steps.
    unit: WorkoutUnit | '';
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

export type WorkoutStructure = {
    v: 1;
    sets: WorkoutSet[];
    cues: CueSettings;
};

export type TblUserWorkout = {
    id: number;
    user_id: number;
    name: string;
    note: string;
    // The workout's sets and steps, and what the runner plays.
    structure: WorkoutStructure;
};

// A plan's structure as the API sends it.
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

// A training plan: workouts done in turn for a number of weeks.
export type TblUserPlan = {
    id: number;
    user_id: number;
    name: string;
    note: string;
    // The plan's weeks, workouts, week changes, training maxes and rules.
    structure: PlanStructure;
    // The next workout to do, counting from 1. A week past the plan's last week means it is done.
    week: number;
    slot: number;
};

export type TblUserWorkoutLog = {
    id: number;
    user_id: number;
    workout_id: number | null;
    created: number;
    name: string;
    start_time: number;
    stop_time: number;
    // Time spent paused, in ms.
    paused_ms: number;
    completed: boolean;
    note: string;
    // The plan workout the log was run as. plan_week and plan_slot count from 1 and are 0 for a
    // log run outside a plan. Deleting the plan sets plan_id to null and keeps them.
    plan_id: number | null;
    plan_week: number;
    plan_slot: number;
};

export type TblUserWorkoutStepLog = {
    id: number;
    user_id: number;
    workoutlog_id: number;
    exercise_id: number | null;

    name: string;
    kind: StepKind;
    // Where the step was in the workout when it ran, all counting from 1.
    set: number;
    round: number;
    step: number;

    target_seconds: number;
    target_reps: number;
    target_weight: number;
    target_distance: number;
    actual_reps: number;
    actual_weight: number;
    actual_distance: number;
    // Unit for weight or distance, e.g. kg or km.
    unit: WorkoutUnit | '';
    // Seconds spent on the step, not counting pauses. 0 means it was skipped.
    actual_seconds: number;
};

export type TimeSegment = {
    start_time: number;
    stop_time: number;
};

export type WorkoutLogWithSteps = {
    workoutlog: TblUserWorkoutLog;
    steps: TblUserWorkoutStepLog[];
};

export type NewWorkoutLogStep = {
    step: TblUserWorkoutStepLog;
    // In the order they happened. They set the step's actual_seconds and are not stored.
    segments: TimeSegment[];
};

export type NewWorkoutLog = {
    workoutlog: TblUserWorkoutLog;
    steps: NewWorkoutLogStep[];
};
