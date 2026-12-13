// Plain-text form of a saved food, for "Copy as Text".
import {TblUser, TblUserFood} from '../../api/types';
import {CalculateCalories, Str2CalorieFormula} from '../../utils/calories';
import {messages as t} from '@i18n';

// Up to 3 decimals like the food panel, without trailing zeros.
const num = (x: number): string => String(Number(x.toFixed(3)));

// FoodText describes food at the given portion; food's macros are per 1 unit.
export const FoodText = (user: TblUser, food: TblUserFood, portion: number): string => {
    const fat = food.fat * portion;
    const carb = food.carb * portion;
    const fibre = food.fibre * portion;
    const protein = food.protein * portion;
    const kcal = CalculateCalories(protein, carb - fibre, fibre, fat, Str2CalorieFormula(user.caloric_calc_method));
    return [
        `${food.name} (${food.unit})`,
        t.food_text_per_portion({
            portion: num(portion),
            unit: food.unit,
            fat: num(fat),
            carb: num(carb),
            fibre: num(fibre),
            protein: num(protein),
            netCarb: num(carb - fibre),
            kcal: kcal.toFixed(1),
        }),
        ...(food.note ? [t.food_text_note(food.note)] : []),
    ].join('\n');
};
