// Tests for reading and writing access token scopes in the token form. Run with: npm test
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {AreaPermissions, BuildScopes, ChooseArea, CoveredBy, ParseScopes} from '../src/api/permissions.ts';

test('whole areas round trip', () => {
    const access = ParseScopes('food:read,workout:write');
    assert.equal(access.choices.food, 'read');
    assert.equal(access.choices.workout, 'write');
    assert.equal(access.choices.body, 'none');
    assert.equal(BuildScopes(access), 'food:read,workout:write');
});

test('single permissions make their area custom, with the area level checked too', () => {
    const access = ParseScopes('food:read,create_food,delete_plan');
    assert.equal(access.choices.food, 'custom');
    assert.equal(access.choices.workout, 'custom');
    assert.ok(access.checked.has('list_foods'), 'food:read still gives the reads');
    assert.ok(access.checked.has('create_food'));
    assert.ok(!access.checked.has('delete_food'));
    assert.equal(
        BuildScopes(access),
        'list_foods,list_events,get_event,list_event_logs,list_event_food_logs,list_data_sources,search_data_source,get_macro_stats,get_event_log_stats,create_food,delete_plan',
        'chosen permissions are written one by one'
    );
});

test('a custom area with everything checked is still written one by one', () => {
    const access = ParseScopes('');
    access.choices.goals = 'custom';
    for (const name of AreaPermissions('goals')) {
        access.checked.add(name);
    }
    assert.equal(
        BuildScopes(access),
        'list_goals,list_dashboards,create_goal,update_goal,delete_goal,create_dashboard,update_dashboard,delete_dashboard',
        'never goals:write, which would also give permissions added later'
    );
});

test('checked permissions of areas that are not custom are left out', () => {
    const access = ParseScopes('delete_plan');
    access.choices.workout = 'read';
    assert.equal(BuildScopes(access), 'workout:read');
});

test('unknown parts and empty scopes give nothing', () => {
    assert.equal(BuildScopes(ParseScopes('')), '');
    assert.equal(BuildScopes(ParseScopes('money:read,drop_tables,food:all')), '');
});

test('read covers only the reads of an area', () => {
    const reads = CoveredBy('goals', 'read');
    assert.deepEqual(reads, ['list_goals', 'list_dashboards']);
    assert.equal(CoveredBy('goals', 'write').length, AreaPermissions('goals').length);
    assert.deepEqual(CoveredBy('goals', 'custom'), []);
});

test('switching an area to chosen only starts from what it gave', () => {
    let access = ParseScopes('workout:read');
    access = ChooseArea(access, 'workout', 'custom');
    assert.ok(access.checked.has('list_plans'), 'the reads stay ticked');
    assert.ok(!access.checked.has('delete_plan'));
    assert.equal(BuildScopes(access).split(',').length, 6, 'the six reads, one by one');

    access = ChooseArea(access, 'workout', 'none');
    access = ChooseArea(access, 'workout', 'custom');
    assert.equal(access.checked.size, 0, 'from no access, nothing is ticked');
    assert.equal(BuildScopes(access), '');
});

test('switching away from chosen only drops the chosen permissions from the scopes', () => {
    let access = ParseScopes('delete_plan');
    access = ChooseArea(access, 'workout', 'write');
    assert.equal(BuildScopes(access), 'workout:write');
});
