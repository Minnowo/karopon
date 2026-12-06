import {useState} from 'preact/hooks';
import {TblUser, TblUserFoodLog, UserEventFoodLog} from '../../api/types';
import {DropdownButton, DropdownButtonAction} from '../../components/drop_down_button';
import {FormatSmartTimestamp} from '../../utils/date_utils';
import {Fragment} from 'preact/jsx-runtime';
import {CalculateCalories, Str2CalorieFormula} from '../../utils/calories';
import {messages as t} from '@i18n';

type EventPanelState = {
    user: TblUser;
    foodGroup: UserEventFoodLog;
    actions: DropdownButtonAction[];
};
export const EventPanel = ({user, foodGroup, actions}: EventPanelState) => {
    const [curRow, setCurRow] = useState<number>(-1);

    return (
        <div className="surface-1 flex flex-col gap-2">
            <div className="flex flex-wrap justify-between items-center gap-2">
                <h2>{foodGroup.eventlog.event}</h2>
                <small>{FormatSmartTimestamp(foodGroup.eventlog.user_time)}</small>
                <DropdownButton ariaLabel={t.common_actions_for(foodGroup.eventlog.event)} actions={actions} />
            </div>

            {user.show_diabetes && (
                <div className="flex flex-wrap w-full justify-evenly gap-2">
                    <span title={t.event_bgl_title}>{t.event_bgl(foodGroup.eventlog.blood_glucose.toFixed(1))}</span>
                    <span title={t.event_itcr_title}>{t.event_itcr(foodGroup.eventlog.insulin_to_carb_ratio.toFixed(1))}</span>
                    <span title={t.event_ins_rec_title}>
                        {t.event_ins_rec(foodGroup.eventlog.recommended_insulin_amount.toFixed(1))}
                    </span>
                    <span title={t.event_insulin_taken}>
                        {t.event_ins_taken(foodGroup.eventlog.actual_insulin_taken.toFixed(1))}
                    </span>
                </div>
            )}

            {foodGroup.foodlogs.length > 0 && (
                <div className="w-full overflow-x-scroll">
                    <table className="w-full text-sm border-collapse">
                        <thead>
                            <tr className="text-xs text-right">
                                <th className="text-left py-1">
                                    <span className="sr-only">{t.event_col_food}</span>
                                </th>
                                <th className="py-1 pr-2" title={t.event_col_amount_title}>
                                    {t.event_col_amount}
                                </th>
                                <th className="py-1 pr-2" title={t.common_fat}>
                                    {t.common_fat}
                                </th>
                                <th className="py-1 pr-2" title={t.common_carbs}>
                                    {t.common_carb}
                                </th>
                                <th className="py-1 pr-2" title={t.common_fibre}>
                                    {t.event_col_fibre}
                                </th>
                                <th className="py-1 pr-2" title={t.common_protein}>
                                    {t.event_col_protein}
                                </th>
                                <th className="py-1 pr-2" title={t.event_col_net_title}>
                                    {t.event_col_net}
                                </th>
                                <th className="py-1" title={t.event_calories}>
                                    {t.event_col_calories}
                                </th>
                            </tr>
                        </thead>

                        <tbody>
                            {foodGroup.foodlogs.length > 1 && (
                                <tr>
                                    <td className="wsnw">{t.event_total}</td>
                                    <td className="text-center">-</td>
                                    <td className="text-right pr-2">{foodGroup.total_fat.toFixed(1)}</td>
                                    <td className="text-right pr-2">{foodGroup.total_carb.toFixed(1)}</td>
                                    <td className="text-right pr-2">{foodGroup.total_fibre.toFixed(1)}</td>
                                    <td className="text-right pr-2">{foodGroup.total_protein.toFixed(1)}</td>
                                    <th className="text-right pr-2">
                                        {(foodGroup.total_carb - foodGroup.total_fibre).toFixed(1)}
                                    </th>
                                    <td className="text-right">
                                        {CalculateCalories(
                                            foodGroup.total_protein,
                                            foodGroup.total_carb - foodGroup.total_fibre,
                                            foodGroup.total_fibre,
                                            foodGroup.total_fat,
                                            Str2CalorieFormula(user.caloric_calc_method)
                                        ).toFixed(0)}
                                    </td>
                                </tr>
                            )}
                            {foodGroup.foodlogs.map((food: TblUserFoodLog, i: number) => {
                                const shown = i === curRow;
                                const toggle = () => setCurRow(shown ? -1 : i);
                                return (
                                    <Fragment key={food.id}>
                                        {shown && (
                                            <tr className="cursor-pointer" onClick={toggle}>
                                                <td
                                                    className="border-c-primary border-t-2 border-l-2 border-r-2 border-b-0"
                                                    colSpan={8}
                                                >
                                                    <div className="mx-1">{food.name}</div>
                                                </td>
                                            </tr>
                                        )}
                                        <tr onClick={toggle} className="cursor-pointer">
                                            <td
                                                className={`wsnw max-w-[100px] sm:w-full pr-2 ${shown ? 'border-b-2 border-l-2 border-r-0 border-t-0 border-c-primary' : ''} `}
                                            >
                                                {!shown ? (
                                                    <div className="overflow-x-hidden">{food.name}</div>
                                                ) : (
                                                    <div className="w-full no-drag">&nbsp;</div>
                                                )}
                                            </td>
                                            <td
                                                className={`text-right pr-2 wsnw ${shown ? 'border-b-2 border-x-0 border-t-0 border-c-primary' : ''}`}
                                            >
                                                {food.portion} {food.unit}{' '}
                                            </td>
                                            <td
                                                className={`text-right pr-2 ${shown ? 'border-b-2 border-x-0 border-t-0 border-c-primary' : ''}`}
                                            >
                                                {food.fat.toFixed(1)}
                                            </td>
                                            <td
                                                className={`text-right pr-2 ${shown ? 'border-b-2 border-x-0 border-t-0 border-c-primary' : ''}`}
                                            >
                                                {food.carb.toFixed(1)}
                                            </td>
                                            <td
                                                className={`text-right pr-2 ${shown ? 'border-b-2 border-x-0 border-t-0 border-c-primary' : ''}`}
                                            >
                                                {food.fibre.toFixed(1)}
                                            </td>
                                            <td
                                                className={`text-right pr-2 ${shown ? 'border-b-2 border-x-0 border-t-0 border-c-primary' : ''}`}
                                            >
                                                {food.protein.toFixed(1)}
                                            </td>
                                            <td
                                                className={`text-right pr-2 ${shown ? 'border-b-2 border-x-0 border-t-0 border-c-primary' : ''}`}
                                            >
                                                {(food.carb - food.fibre).toFixed(1)}
                                            </td>
                                            <td
                                                className={`text-right ${shown ? 'border-b-2 border-l-0 border-r-2 border-t-0 border-c-primary' : ''}`}
                                            >
                                                {CalculateCalories(
                                                    food.protein,
                                                    food.carb - food.fibre,
                                                    food.fibre,
                                                    food.fat,
                                                    Str2CalorieFormula(user.caloric_calc_method)
                                                ).toFixed(0)}
                                            </td>
                                        </tr>
                                    </Fragment>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            )}
        </div>
    );
};
