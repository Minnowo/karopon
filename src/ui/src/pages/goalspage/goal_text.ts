// Labels for the goal's enum values, and the plain-text form of a goal for "Copy as Text".
// The API values never change; only what the user reads does.
import {GoalAggregationType, GoalComparisonType, GoalTargetColumn, GoalTimeExpr, TblUserGoal} from '../../api/types';
import {FormatDuration} from '../../utils/time';
import {DecodeGoalTags} from './goal_progress';
import {messages as t} from '@i18n';

export const GoalTimeExprLabel: Record<GoalTimeExpr, string> = {
    HOURLY: t.goal_time_hourly,
    DAILY: t.goal_time_daily,
    WEEKLY: t.goal_time_weekly,
    MONTHLY: t.goal_time_monthly,
    YEARLY: t.goal_time_yearly,
};

export const GoalAggregationLabel: Record<GoalAggregationType, string> = {
    SUM: t.goal_agg_sum,
    AVG: t.goal_agg_avg,
    MIN: t.goal_agg_min,
    MAX: t.goal_agg_max,
};

export const GoalComparisonLabel: Record<GoalComparisonType, string> = {
    EQUAL_TO: t.goal_comparison_equal_to,
    LESS_THAN: t.goal_comparison_less_than,
    GREATER_THAN: t.goal_comparison_greater_than,
    LESS_THAN_OR_EQUAL_TO: t.goal_comparison_less_than_or_equal_to,
    GREATER_THAN_OR_EQUAL_TO: t.goal_comparison_greater_than_or_equal_to,
};

export const GoalTargetColumnLabel: Record<GoalTargetColumn, string> = {
    CALORIES: t.goal_target_calories,
    NET_CARBS: t.goal_target_net_carbs,
    FAT: t.common_fat,
    CARBS: t.common_carbs,
    FIBRE: t.common_fibre,
    PROTEIN: t.common_protein,
    BLOOD_SUGAR: t.goal_target_blood_sugar,
    BODY_METRIC: t.goal_target_body_metric,
    TIME: t.goal_target_time,
};

// GoalTargetLabel is what the goal measures, as the goal panel shows it.
export const GoalTargetLabel = (goal: TblUserGoal): string => {
    if (goal.target_col === 'BODY_METRIC') {
        return goal.target_metric;
    }
    if (goal.target_col === 'TIME') {
        return DecodeGoalTags(goal.target_metric).join(', ');
    }
    return GoalTargetColumnLabel[goal.target_col];
};

// GoalWantText states the goal's target value, as the goal panel shows it.
export const GoalWantText = (goal: TblUserGoal): string => {
    const unit = goal.target_col === 'TIME' ? 'h' : '';
    return t.goal_want({
        target: GoalTargetLabel(goal),
        comparison: GoalComparisonLabel[goal.value_comparison],
        value: `${goal.target_value.toFixed(1)}${unit}`,
    });
};

// GoalCurrentText states the progress so far against the target value.
export const GoalCurrentText = (goal: TblUserGoal, currentValue: number): string => {
    const unit = goal.target_col === 'TIME' ? 'h' : '';
    return t.goal_current({
        value: `${currentValue.toFixed(1)}${unit}`,
        target: `${goal.target_value.toFixed(1)}${unit}`,
    });
};

export const GoalTimeRemainingText = (timeRemainingMs: number): string =>
    t.goal_time_remaining(FormatDuration(Math.max(0, timeRemainingMs)));

// GoalText states the goal, and its progress when currentValue has loaded.
export const GoalText = (goal: TblUserGoal, currentValue: number | null, timeRemainingMs: number): string => {
    const lines = [goal.name, GoalWantText(goal)];
    if (currentValue !== null) {
        lines.push(GoalCurrentText(goal, currentValue));
        lines.push(GoalTimeRemainingText(timeRemainingMs));
    }
    return lines.join('\n');
};
