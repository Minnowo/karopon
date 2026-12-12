// Tests for the plan row templates. Run with: npm test
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {DoubleProgression, FiveThreeOne, LinearWeights} from '../src/pages/workoutpage/plan_templates.ts';

test('linear adds the step every week from the start weight', () => {
    assert.deepEqual(LinearWeights(60, 2.5, 4), [{weight: 60}, {weight: 62.5}, {weight: 65}, {weight: 67.5}]);
});

test('linear with no weeks is empty', () => {
    assert.deepEqual(LinearWeights(60, 2.5, 0), []);
});

test('double progression climbs reps, then adds weight and starts reps over', () => {
    assert.deepEqual(DoubleProgression(50, 5, 8, 10, 7), [
        {reps: 8, weight: 50},
        {reps: 9, weight: 50},
        {reps: 10, weight: 50},
        {reps: 8, weight: 55},
        {reps: 9, weight: 55},
        {reps: 10, weight: 55},
        {reps: 8, weight: 60},
    ]);
});

test('double progression with one rep count adds weight every week', () => {
    assert.deepEqual(DoubleProgression(50, 5, 8, 8, 3), [
        {reps: 8, weight: 50},
        {reps: 8, weight: 55},
        {reps: 8, weight: 60},
    ]);
});

test('double progression swaps a range given the wrong way round', () => {
    assert.deepEqual(DoubleProgression(50, 5, 10, 9, 3), [
        {reps: 9, weight: 50},
        {reps: 10, weight: 50},
        {reps: 9, weight: 55},
    ]);
});

test('5/3/1 gives each of the three sets its reps and percent, week by week', () => {
    const weeks = FiveThreeOne(4);
    assert.deepEqual(weeks[0], [
        {reps: 5, weight_pct: 65},
        {reps: 5, weight_pct: 75},
        {reps: 5, weight_pct: 85},
    ]);
    assert.deepEqual(weeks[2], [
        {reps: 5, weight_pct: 75},
        {reps: 3, weight_pct: 85},
        {reps: 1, weight_pct: 95},
    ]);
    assert.deepEqual(weeks[3], [
        {reps: 5, weight_pct: 40},
        {reps: 5, weight_pct: 50},
        {reps: 5, weight_pct: 60},
    ]);
});

test('5/3/1 starts its 4 weeks over in a longer plan', () => {
    const weeks = FiveThreeOne(6);
    assert.equal(weeks.length, 6);
    assert.deepEqual(weeks[4], weeks[0]);
    assert.deepEqual(weeks[5], weeks[1]);
});
