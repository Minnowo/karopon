// Updating a saved food also updates the meals logged with it (see UpdateUserFood on the
// server). This does the same to the meals the page has loaded, so they need no refetch.
import type {TblUserFood, UserEventFoodLog} from '../../api/types';

type FoodMacros = Pick<TblUserFood, 'id' | 'name' | 'unit' | 'portion' | 'protein' | 'carb' | 'fibre' | 'fat'>;

// RewriteFoodHistory gives the food logs of food, in its unit, the food's name and its macros
// for their portion, and recomputes their meals' totals and net carbs. Other meals are returned
// as is.
// The loaded list is null when the server sent an empty history.
export const RewriteFoodHistory = <T extends UserEventFoodLog[] | null>(eventlogs: T, food: FoodMacros): T => {
    if (eventlogs === null) {
        return eventlogs;
    }
    const per = food.portion > 0 ? food.portion : 1;
    const isFood = (f: {food_id: number | null; unit: string}) => f.food_id === food.id && f.unit === food.unit;

    return eventlogs.map((m: UserEventFoodLog) => {
        if (!m.foodlogs.some(isFood)) {
            return m;
        }
        const foodlogs = m.foodlogs.map((f) => {
            if (!isFood(f)) {
                return f;
            }
            return {
                ...f,
                name: food.name,
                protein: f.portion * (food.protein / per),
                carb: f.portion * (food.carb / per),
                fibre: f.portion * (food.fibre / per),
                fat: f.portion * (food.fat / per),
            };
        });
        const sum = (k: 'protein' | 'carb' | 'fibre' | 'fat') => foodlogs.reduce((a, f) => a + f[k], 0);
        return {
            ...m,
            eventlog: {...m.eventlog, net_carbs: sum('carb') - sum('fibre')},
            foodlogs,
            total_protein: sum('protein'),
            total_carb: sum('carb'),
            total_fibre: sum('fibre'),
            total_fat: sum('fat'),
        };
    }) as T;
};
