// Tests for updating loaded meals after a food's macros change, as the server does. Run with: npm test
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {RewriteFoodHistory} from '../src/pages/foodpage/rewrite_food_history.ts';

const log = (food_id, unit, portion, carb, fibre) => ({food_id, unit, portion, carb, fibre, protein: 0, fat: 0});
const meal = (foodlogs) => {
    const sum = (k) => foodlogs.reduce((a, f) => a + f[k], 0);
    return {
        eventlog: {net_carbs: sum('carb') - sum('fibre')},
        foodlogs,
        total_protein: sum('protein'),
        total_carb: sum('carb'),
        total_fibre: sum('fibre'),
        total_fat: sum('fat'),
    };
};

// Oats (id 1) per 1 g; milk is id 2.
const oats = {id: 1, name: 'Oats', unit: 'g', portion: 1, protein: 0.1, carb: 0.7, fibre: 0.2, fat: 0};

test('the food logs of the food in its unit take its macros, and the totals follow', () => {
    const [both, milkOnly] = RewriteFoodHistory(
        [meal([log(1, 'g', 50, 30, 5), log(2, 'ml', 100, 5, 0)]), meal([log(2, 'ml', 100, 5, 0)])],
        oats
    );

    assert.equal(both.foodlogs[0].carb, 35);
    assert.equal(both.foodlogs[0].fibre, 10);
    assert.equal(both.foodlogs[0].protein, 5);
    assert.equal(both.foodlogs[1].carb, 5, 'other foods stay');
    assert.equal(both.total_carb, 40);
    assert.equal(both.total_fibre, 10);
    assert.equal(both.total_protein, 5);
    assert.equal(both.eventlog.net_carbs, 30);
    assert.equal(milkOnly.eventlog.net_carbs, 5);
});

test('a food given for a portion other than 1 is scaled', () => {
    const [m] = RewriteFoodHistory([meal([log(1, 'g', 50, 30, 5)])], {...oats, portion: 2, carb: 1.4, fibre: 0.4, protein: 0.2});
    assert.equal(m.foodlogs[0].carb, 35);
    assert.equal(m.eventlog.net_carbs, 25);
});

test('food logs in another unit stay', () => {
    const [m] = RewriteFoodHistory([meal([log(1, 'cup', 1, 60, 8)])], oats);
    assert.equal(m.foodlogs[0].carb, 60);
});

test('meals without the food are the same objects, so they do not re-render', () => {
    const milk = meal([log(2, 'ml', 100, 5, 0)]);
    assert.equal(RewriteFoodHistory([milk], oats)[0], milk);
});

test('no loaded history stays null', () => {
    assert.equal(RewriteFoodHistory(null, oats), null);
});

test('the food logs of the food in its unit take its name; those in another unit keep theirs', () => {
    const named = (f, name) => ({...f, name});
    const [m] = RewriteFoodHistory(
        [
            meal([
                named(log(1, 'g', 50, 30, 5), 'Oats'),
                named(log(1, 'cup', 1, 60, 8), 'Oats'),
                named(log(2, 'ml', 100, 5, 0), 'Milk'),
            ]),
        ],
        {...oats, name: 'Rolled oats'}
    );
    assert.deepEqual(
        m.foodlogs.map((f) => f.name),
        ['Rolled oats', 'Oats', 'Milk']
    );
    assert.equal(m.foodlogs[1].carb, 60, 'the macros in another unit stay too');
});
