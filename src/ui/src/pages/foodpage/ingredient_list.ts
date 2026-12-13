// The ingredients of a built food as short text, for the new food's note.
// Kept free of i18n so it can be tested on its own.

type IngredientRow = {name: string; portion: number; unit: string};

// Up to 3 decimals, without trailing zeros or float noise.
const num = (x: number): string => String(Number(x.toFixed(3)));

// IngredientList gives "name portion unit" for each row that counts towards the totals.
export const IngredientList = (rows: IngredientRow[]): string[] =>
    rows
        .filter((r) => r.name.trim() !== '' && r.portion !== 0)
        .map((r) => [r.name.trim(), num(r.portion), r.unit.trim()].filter((x) => x !== '').join(' '));
