import {AggregationFunc, GroupBy} from '../../api/types_stats';
import {ExerciseMeasure} from '../../api/types_stats_exercises';
import {messages as t} from '@i18n';

export type DataRow = {
    x: number;
    y: Float32Array;
};

export type ChartData = {
    // labels maps the label to the index in DataRow.y and the colors array.
    // for example:
    // labels = [ "cat", "dog" ]
    // rows.y[0] = cat value
    // rows.y[1] = dog value
    // colors[0] = cat color
    // colors[1] = dog color
    labels: string[];
    colors: string[];
    // names[i] is the text shown for labels[i], when the label is a key (a macro, a blood glucose
    // series). Without names, labels[i] is shown.
    names?: string[];
    // units[i] is the unit for labels[i], '' when unknown.
    units?: string[];
    rows: DataRow[];
};

export const MacroTypeKeys = ['fat', 'carbs', 'net_carbs', 'fibre', 'protein', 'calorie'] as const;
export type MacroType = (typeof MacroTypeKeys)[number];

export const EventLogTypeKeys = ['blood_glucose', 'recommended_insulin_amount', 'actual_insulin_taken'] as const;
export type EventLogType = (typeof EventLogTypeKeys)[number];

export type ChartType = 'macros' | 'eventlogs' | 'bodylog' | 'time' | 'exercise';

export const GraphStyleKeys = ['line', 'bar', 'table', 'pie'] as const;
export type GraphStyle = (typeof GraphStyleKeys)[number];

export type TimeUnit = 'hours' | 'minutes' | 'days' | 'mixed';

export const MACRO_NAMES: Record<MacroType, string> = {
    fat: t.common_fat,
    carbs: t.common_carbs,
    net_carbs: t.goal_target_net_carbs,
    fibre: t.common_fibre,
    protein: t.common_protein,
    calorie: t.goal_target_calories,
};

export const EVENTLOG_NAMES: Record<EventLogType, string> = {
    blood_glucose: t.stats_eventlog_blood_glucose,
    recommended_insulin_amount: t.stats_eventlog_recommended_insulin,
    actual_insulin_taken: t.stats_eventlog_actual_insulin,
};

export const GROUP_BY_LABELS: Record<GroupBy, string> = {
    [GroupBy.Second]: t.stats_group_by_second,
    [GroupBy.Minute]: t.stats_group_by_minute,
    [GroupBy.Hour]: t.stats_group_by_hour,
    [GroupBy.Day]: t.stats_group_by_day,
    [GroupBy.Week]: t.stats_group_by_week,
    [GroupBy.Month]: t.stats_group_by_month,
    [GroupBy.Year]: t.stats_group_by_year,
    [GroupBy.One]: t.stats_group_by_one,
};

export type TimeRange = {
    name: string;
    rangeStart: string;
    rangeEnd: string;
    groupBy: GroupBy;
    aggregationFunc: AggregationFunc;
};

export type DashboardCard = {
    id: number;
    type: ChartType;
    title: string;
    visibleMacros: MacroType[];
    visibleEventLogs: EventLogType[];
    selectedTags: string[];
    selectedMetrics?: string[];
    // Exercise charts: exercise IDs, one series each, and what to show for them.
    selectedExercises?: number[];
    exerciseMeasure?: ExerciseMeasure;
    graphStyle?: GraphStyle;

    hiddenLabels: string[];
    timeRanges: TimeRange[];
    curTimeRange: number;
    useNetwork: boolean;
    hideZeroValues?: boolean;
    hideValueLabels?: boolean;
    showYAxis?: boolean;
    timeUnit?: TimeUnit;
};

export type UserDashboard = {
    id: number;
    name: string;
    cards: DashboardCard[];
};

export const CommonRanges: TimeRange[] = [
    {
        name: t.chart_range_24_hours,
        rangeStart: 'now-24h',
        rangeEnd: 'now+24h',
        groupBy: GroupBy.Minute,
        aggregationFunc: AggregationFunc.Sum,
    },
    {
        name: t.chart_range_7_days,
        rangeStart: 'now-7d',
        rangeEnd: 'now+1d',
        groupBy: GroupBy.Day,
        aggregationFunc: AggregationFunc.Sum,
    },
    {
        name: t.chart_range_28_days,
        rangeStart: 'now-28d',
        rangeEnd: 'now+1d',
        groupBy: GroupBy.Day,
        aggregationFunc: AggregationFunc.Sum,
    },
];

export const CHART_LABELS: Record<ChartType, string> = {
    macros: t.stats_section_macros,
    eventlogs: t.stats_section_eventlogs,
    bodylog: t.stats_section_body_metrics,
    time: t.chart_type_time,
    exercise: t.chart_type_exercise,
};

// ShowsTime is true for cards whose values are durations, which the card's time unit scales.
export const ShowsTime = (card: DashboardCard): boolean =>
    card.type === 'time' || (card.type === 'exercise' && (card.exerciseMeasure ?? 'TIME') === 'TIME');

// CardTimeUnit is the card's time unit, or the default for its type: hours for tags, minutes for
// exercises, since a single exercise rarely runs for hours.
export const CardTimeUnit = (card: DashboardCard): TimeUnit => card.timeUnit ?? (card.type === 'exercise' ? 'minutes' : 'hours');

export const EXERCISE_MEASURE_LABELS: Record<ExerciseMeasure, string> = {
    TIME: t.chart_measure_time,
    REPS: t.workout_reps,
    WEIGHT: t.workout_weight,
    VOLUME: t.chart_measure_volume,
};

// A new chart starts with its type's usual series selected, otherwise it renders
// blank until the user edits it - the data builders bail out on an empty series
// list. Tags and body metrics have no sensible default, so those start empty.
const DEFAULT_MACROS: MacroType[] = ['fat', 'net_carbs', 'fibre', 'protein'];
const DEFAULT_EVENTLOGS: EventLogType[] = ['blood_glucose', 'actual_insulin_taken'];

export const NewDashboardCard = (type: ChartType): DashboardCard => ({
    id: 0,
    type,
    title: CHART_LABELS[type],
    visibleMacros: type === 'macros' ? DEFAULT_MACROS : [],
    visibleEventLogs: type === 'eventlogs' ? DEFAULT_EVENTLOGS : [],
    selectedTags: [],
    selectedMetrics: [],
    selectedExercises: [],
    exerciseMeasure: 'TIME',
    timeRanges: CommonRanges,
    curTimeRange: 0,
    hiddenLabels: [],
    useNetwork: false,
});

export const DEFAULT_DASHBOARD: UserDashboard = {
    id: -1,
    name: t.chart_default_dashboard_name,
    cards: [
        {
            id: 0,
            type: 'macros',
            title: t.chart_default_macros_title,
            visibleMacros: ['fat', 'net_carbs', 'fibre', 'protein'],
            visibleEventLogs: [],
            selectedTags: [],
            timeRanges: CommonRanges,
            curTimeRange: 0,
            hiddenLabels: [],
            useNetwork: false,
        },
        {
            id: 1,
            type: 'eventlogs',
            title: t.chart_default_eventlogs_title,
            visibleMacros: [],
            visibleEventLogs: ['blood_glucose', 'actual_insulin_taken'],
            selectedTags: [],
            timeRanges: CommonRanges,
            curTimeRange: 0,
            hiddenLabels: [],
            useNetwork: false,
        },
    ],
};
