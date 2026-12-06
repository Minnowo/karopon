import {useEffect, useState} from 'preact/hooks';
import {TblUserGoal} from '../../api/types';
import {DropdownButton} from '../../components/drop_down_button';
import {GetGoalCurrentValue, GoalTargetTimeRemaining} from './goal_progress';
import {CopyText} from '../../utils/clipboard';
import {GoalCurrentText, GoalText, GoalTimeRemainingText, GoalWantText} from './goal_text';
import {messages as t} from '@i18n';

type GoalPanelProps = {
    goal: TblUserGoal;
    dayOffsetSeconds: number;
    editGoal: (goal: TblUserGoal) => void;
    deleteGoal: (goal: TblUserGoal) => void;
};
export const GoalPanel = ({goal, dayOffsetSeconds, editGoal, deleteGoal}: GoalPanelProps) => {
    const [currentValue, setCurrentValue] = useState<number | null>(null);

    useEffect(() => {
        setCurrentValue(null);
        GetGoalCurrentValue(goal).then(setCurrentValue);
    }, [goal]);

    const timeRemaining = GoalTargetTimeRemaining(goal, dayOffsetSeconds);

    const barColor = (() => {
        switch (goal.target_col) {
            case 'CALORIES':
            case 'NET_CARBS':
            case 'CARBS':
                return 'bg-c-yellow';
            case 'FAT':
                return 'bg-c-pink';
            case 'FIBRE':
                return 'bg-c-blue';
            case 'PROTEIN':
                return 'bg-c-green';
            case 'TIME':
                return 'bg-c-l-blue';
            default:
                return 'bg-c-red';
        }
    })();

    return (
        <div className="surface-1">
            <div className="flex flex-row justify-between">
                <h2>{goal.name}</h2>
                <DropdownButton
                    ariaLabel={t.common_actions_for(goal.name)}
                    actions={[
                        {
                            label: t.common_edit,
                            onClick: () => editGoal(goal),
                        },
                        {
                            label: t.common_copy_as_text,
                            onClick: () => void CopyText(GoalText(goal, currentValue, timeRemaining)),
                        },
                        {
                            label: t.common_delete,
                            dangerous: true,
                            onClick: () => deleteGoal(goal),
                        },
                    ]}
                />
            </div>
            <p className="text-sm">{GoalWantText(goal)}</p>
            {currentValue !== null ? (
                <>
                    <p>{GoalCurrentText(goal, currentValue)}</p>
                    <p className="text-xs">{GoalTimeRemainingText(timeRemaining)}</p>
                    <div className="w-full h-2 rounded mt-2 bg-c-surface-container-4">
                        <div
                            className={`${barColor} h-2 rounded`}
                            style={{
                                width: `${Math.min(100, (currentValue / goal.target_value) * 100)}%`,
                            }}
                        />
                    </div>
                </>
            ) : (
                <p className="text-sm">{t.goal_loading}</p>
            )}
        </div>
    );
};
