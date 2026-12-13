// Tests for the ingredient list the food builder puts in a new food's note. Run with: npm test
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {IngredientList} from '../src/pages/foodpage/ingredient_list.ts';

const row = (name, portion, unit) => ({name, portion, unit});

test('each ingredient is its name, portion and unit', () => {
    assert.deepEqual(IngredientList([row('oats', 50, 'g'), row('milk', 200, 'ml')]), ['oats 50 g', 'milk 200 ml']);
});

test('empty rows and rows with no portion are left out, like the totals', () => {
    assert.deepEqual(IngredientList([row('oats', 50, 'g'), row('', 0, ''), row('salt', 0, 'g'), row('  ', 3, 'g')]), [
        'oats 50 g',
    ]);
});

test('names are trimmed, portions lose float noise, and a missing unit leaves no gap', () => {
    assert.deepEqual(IngredientList([row(' egg ', 2, ''), row('butter', 0.1 + 0.2, 'g')]), ['egg 2', 'butter 0.3 g']);
});
