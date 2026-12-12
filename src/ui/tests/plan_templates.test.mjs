// Tests for the plan row templates. Run with: npm test
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {DoubleProgression, LinearWeights} from '../src/pages/workoutpage/plan_templates.ts';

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
