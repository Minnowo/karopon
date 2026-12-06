// Plain-text form of a goal and its progress, for "Copy as Text".
import {TblUserGoal} from '../../api/types';
import {SnakeCaseToTitle} from '../../utils/strings';
import {FormatDuration} from '../../utils/time';
import {DecodeGoalTags} from './goal_progress';

// GoalTargetLabel is what the goal measures, as the goal panel shows it.
export const GoalTargetLabel = (goal: TblUserGoal): string => {
    if (goal.target_col === 'BODY_METRIC') {
        return goal.target_metric;
    }
    if (goal.target_col === 'TIME') {
        return DecodeGoalTags(goal.target_metric).join(', ');
    }
    return SnakeCaseToTitle(goal.target_col);
};

// GoalText states the goal, and its progress when currentValue has loaded.
export const GoalText = (goal: TblUserGoal, currentValue: number | null, timeRemainingMs: number): string => {
    const unit = goal.target_col === 'TIME' ? 'h' : '';
    const lines = [
        goal.name,
        `Want ${GoalTargetLabel(goal)} to be ${SnakeCaseToTitle(goal.value_comparison)} ${goal.target_value.toFixed(1)}${unit}`,
    ];
    if (currentValue !== null) {
        lines.push(`Current: ${currentValue.toFixed(1)}${unit} / ${goal.target_value.toFixed(1)}${unit}`);
        lines.push(`Time remaining: ${FormatDuration(Math.max(0, timeRemainingMs))}`);
    }
    return lines.join('\n');
};
