import {TblUser, UserEventFoodLog} from '../api/types';
import {CalculateCalories, Str2CalorieFormula} from './calories';
import {FormatFullTimestamp} from './date_utils';
import {messages as t} from '@i18n';

// Labels of the copied table are padded to this width so the values line up.
const LABEL_WIDTH = 24;

/**
 * Trigger a download of any Blob data with the specified filename.
 * @param data Blob object to download
 * @param filename Name of the file to save as
 */
export function DownloadData(data: Blob, filename: string) {
    const url = URL.createObjectURL(data);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    a.click();
    URL.revokeObjectURL(url);
    a.remove();
}

export const GenerateEventTableText = (user: TblUser, events: UserEventFoodLog[]): string => {
    return events
        .map((eventItem) => {
            const {eventlog, foodlogs, total_protein, total_carb, total_fibre, total_fat} = eventItem;

            const separator = ['----', '-------', '----', '-------', '----', '-----', '---', '-------'];
            const foodRows: string[][] = [];
            foodRows.push([
                t.common_name,
                t.common_portion,
                t.common_unit,
                t.common_fat,
                t.common_carb,
                t.common_fibre,
                t.common_protein,
                t.export_text_col_net_carb,
            ]);
            foodRows.push(separator);
            foodRows.push([
                t.export_text_totals,
                '-',
                '-',
                total_fat.toFixed(1),
                total_carb.toFixed(1),
                total_fibre.toFixed(1),
                total_protein.toFixed(1),
                (total_carb - total_fibre).toFixed(1),
            ]);
            foodRows.push(separator);
            for (const food of foodlogs) {
                foodRows.push([
                    food.name,
                    food.portion.toFixed(1),
                    food.unit,
                    food.fat.toFixed(1),
                    food.carb.toFixed(1),
                    food.fibre.toFixed(1),
                    food.protein.toFixed(1),
                    (food.carb - food.fibre).toFixed(1),
                ]);
            }

            const foodColWidths = foodRows[0].map((h: string, i: number) => {
                return Math.max(h.length, ...foodRows.map((row) => row[i].length));
            });

            const maxLen = ' | '.length * foodRows[0].length + foodColWidths.reduce((sum: number, w: number) => sum + w, 0);

            return [
                '-'.repeat(maxLen),
                `${t.export_text_time.padEnd(LABEL_WIDTH)}${FormatFullTimestamp(eventlog.user_time)}`,
                `${t.export_text_event_title.padEnd(LABEL_WIDTH)}${eventlog.event}`,
                user.show_diabetes
                    ? [
                          `${t.export_text_blood_sugar.padEnd(LABEL_WIDTH)}${eventlog.blood_glucose.toFixed(2)}`,
                          `${t.export_text_blood_sugar_target.padEnd(LABEL_WIDTH)}${eventlog.blood_glucose_target.toFixed(2)}`,
                          `${t.export_text_insulin_sensitivity.padEnd(LABEL_WIDTH)}${eventlog.insulin_sensitivity_factor.toFixed(2)}`,
                          `${t.export_text_insulin_to_carb_ratio.padEnd(LABEL_WIDTH)}${eventlog.insulin_to_carb_ratio.toFixed(2)}`,
                          `${t.export_text_insulin_rec.padEnd(LABEL_WIDTH)}${eventlog.recommended_insulin_amount.toFixed(2)}`,
                          `${t.export_text_insulin_taken.padEnd(LABEL_WIDTH)}${eventlog.actual_insulin_taken.toFixed(2)}`,
                      ].join('\n')
                    : null,
                `${t.export_text_calories.padEnd(LABEL_WIDTH)}${CalculateCalories(
                    total_protein,
                    total_carb - total_fibre,
                    total_fibre,
                    total_fat,
                    Str2CalorieFormula(user.caloric_calc_method)
                ).toFixed(2)}`,
                '-'.repeat(maxLen),
                foodRows.map((row) => row.map((v, i) => v.padEnd(foodColWidths[i], ' ')).join(' | ')).join('\n'),
                '-'.repeat(maxLen),
            ]
                .filter((x) => x !== null)
                .join('\n');
        })
        .join('\n\n\n\n');
};
