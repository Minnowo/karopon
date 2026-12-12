// Tests for replaying a plan's progression rules over its past sessions. Run with: npm test
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {
    LastRuleChange,
    ProjectRule,
    ReplayRule,
    RuleWeight,
    RunsBefore,
    SessionHit,
} from '../src/pages/workoutpage/plan_rules.ts';

const linear = {exercise_id: 5, kind: 'linear', step: 2.5, unit: 'kg'};
const double = {exercise_id: 5, kind: 'double', step: 5, unit: 'kg', min_reps: 8, max_reps: 10};

const set = (target_reps, actual_reps, done = true) => ({target_reps, actual_reps, target_weight: 100, actual_weight: 100, done});
const hit = (top_weight = 100) => ({hit: true, top_weight});
const miss = (top_weight = 100) => ({hit: false, top_weight});

test('a session is a hit when every set was done with its target reps and weight', () => {
    assert.equal(SessionHit([set(5, 5), set(5, 6)]), true);
    assert.equal(SessionHit([set(5, 5), set(5, 4)]), false);
    assert.equal(SessionHit([set(5, 5), set(5, 5, false)]), false);
    assert.equal(SessionHit([{...set(5, 5), actual_weight: 95}]), false);
    assert.equal(SessionHit([]), false);
});

test('linear with no sessions changes nothing', () => {
    assert.deepEqual(ReplayRule(linear, []), {weight_offset: 0});
});

test('linear adds the step after every hit', () => {
    assert.deepEqual(ReplayRule(linear, [hit(), hit(), hit()]), {weight_offset: 7.5});
});

test('linear keeps the weight after a miss', () => {
    assert.deepEqual(ReplayRule(linear, [hit(), miss(102.5)]), {weight_offset: 2.5});
});

test('linear drops 10% after three misses in a row', () => {
    // 100 -> 102.5 -> 105 hit twice, then three misses at 105: 105 * 0.9 = 94.5, an offset of -5.5.
    const r = ReplayRule(linear, [hit(100), hit(102.5), miss(105), miss(105), miss(105)]);
    assert.ok(Math.abs(r.weight_offset - -5.5) < 1e-9);
});

test('linear counts misses again after a hit', () => {
    assert.deepEqual(ReplayRule(linear, [miss(), miss(), hit(), miss(102.5), miss(102.5)]), {weight_offset: 2.5});
});

test('double progression starts at the fewest reps', () => {
    assert.deepEqual(ReplayRule(double, []), {weight_offset: 0, reps: 8});
});

test('double progression adds a rep after a hit, then weight past the most reps', () => {
    assert.deepEqual(ReplayRule(double, [hit(), hit()]), {weight_offset: 0, reps: 10});
    assert.deepEqual(ReplayRule(double, [hit(), hit(), hit()]), {weight_offset: 5, reps: 8});
});

test('double progression stays put after a miss', () => {
    assert.deepEqual(ReplayRule(double, [hit(), miss(), miss(), miss()]), {weight_offset: 0, reps: 9});
});

test('a rule keeps the plan weight exact and rounds only what it adds', () => {
    assert.equal(RuleWeight(16, 0, 'kg'), 16);
    assert.equal(RuleWeight(16, 2.5, 'kg'), 18.5);
    assert.equal(RuleWeight(100, -5.5, 'kg'), 95);
    assert.equal(RuleWeight(135, 4.4, 'lb'), 140);
});

test('a rule never makes a weight negative', () => {
    assert.equal(RuleWeight(5, -10, 'kg'), 0);
});

test('runs before a workout count every earlier workout with the exercise, in order', () => {
    const has = [true, false, true];
    assert.equal(RunsBefore(has, 1, 0), 0);
    assert.equal(RunsBefore(has, 1, 1), 1);
    assert.equal(RunsBefore(has, 1, 2), 1);
    assert.equal(RunsBefore(has, 2, 0), 2);
    assert.equal(RunsBefore(has, 3, 2), 5);
});

test('a projected rule is the rule after that many hits', () => {
    assert.deepEqual(ProjectRule(linear, 0), {weight_offset: 0});
    assert.deepEqual(ProjectRule(linear, 4), {weight_offset: 10});
    assert.deepEqual(ProjectRule(double, 3), {weight_offset: 5, reps: 8});
});

test('no last change before the first session', () => {
    assert.equal(LastRuleChange(linear, []), null);
});

test('linear after a hit adds weight', () => {
    assert.deepEqual(LastRuleChange(linear, [miss(), hit()]), {kind: 'weight', misses: 0});
});

test('linear after misses keeps the weight and counts the misses in a row', () => {
    assert.deepEqual(LastRuleChange(linear, [hit(), miss()]), {kind: 'same', misses: 1});
    assert.deepEqual(LastRuleChange(linear, [miss(), miss()]), {kind: 'same', misses: 2});
});

test('linear after the third miss in a row deloads, then counts again', () => {
    assert.deepEqual(LastRuleChange(linear, [miss(), miss(), miss()]), {kind: 'deload', misses: 3});
    assert.deepEqual(LastRuleChange(linear, [miss(), miss(), miss(), miss()]), {kind: 'same', misses: 1});
});

test('double progression after a hit adds a rep, or weight past the most reps', () => {
    assert.deepEqual(LastRuleChange(double, [hit()]), {kind: 'reps', misses: 0});
    assert.deepEqual(LastRuleChange(double, [hit(), hit(), hit()]), {kind: 'reset', misses: 0});
    assert.deepEqual(LastRuleChange(double, [hit(), miss()]), {kind: 'same', misses: 1});
});
