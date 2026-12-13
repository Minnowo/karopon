// What a personal access token may do: one permission per thing the API can do, grouped by area.
// Matches database.Permissions on the server, in the same order (a Go test checks it). Pure and
// without imports, so the tests in tests/ can run this file in Node directly.

// The areas of a user's data, in the order the server writes scopes.
export const ACCESS_AREAS = ['food', 'body', 'workout', 'time', 'goals'] as const;
export type AccessArea = (typeof ACCESS_AREAS)[number];

export const PERMISSIONS = [
    {name: 'list_foods', area: 'food', write: false},
    {name: 'list_events', area: 'food', write: false},
    {name: 'get_event', area: 'food', write: false},
    {name: 'list_event_logs', area: 'food', write: false},
    {name: 'list_event_food_logs', area: 'food', write: false},
    {name: 'list_data_sources', area: 'food', write: false},
    {name: 'search_data_source', area: 'food', write: false},
    {name: 'get_macro_stats', area: 'food', write: false},
    {name: 'get_event_log_stats', area: 'food', write: false},
    {name: 'create_food', area: 'food', write: true},
    {name: 'update_food', area: 'food', write: true},
    {name: 'delete_food', area: 'food', write: true},
    {name: 'create_event_log', area: 'food', write: true},
    {name: 'delete_event_log', area: 'food', write: true},
    {name: 'update_event_food_log', area: 'food', write: true},
    {name: 'list_body_logs', area: 'body', write: false},
    {name: 'list_body_metrics', area: 'body', write: false},
    {name: 'get_body_log_stats', area: 'body', write: false},
    {name: 'create_body_log', area: 'body', write: true},
    {name: 'update_body_log', area: 'body', write: true},
    {name: 'delete_body_log', area: 'body', write: true},
    {name: 'create_body_metric', area: 'body', write: true},
    {name: 'delete_body_metric', area: 'body', write: true},
    {name: 'list_exercises', area: 'workout', write: false},
    {name: 'get_exercise_history', area: 'workout', write: false},
    {name: 'list_workouts', area: 'workout', write: false},
    {name: 'list_plans', area: 'workout', write: false},
    {name: 'list_workout_runs', area: 'workout', write: false},
    {name: 'get_exercise_stats', area: 'workout', write: false},
    {name: 'create_exercise', area: 'workout', write: true},
    {name: 'update_exercise', area: 'workout', write: true},
    {name: 'delete_exercise', area: 'workout', write: true},
    {name: 'create_workout', area: 'workout', write: true},
    {name: 'update_workout', area: 'workout', write: true},
    {name: 'delete_workout', area: 'workout', write: true},
    {name: 'create_plan', area: 'workout', write: true},
    {name: 'update_plan', area: 'workout', write: true},
    {name: 'delete_plan', area: 'workout', write: true},
    {name: 'set_plan_position', area: 'workout', write: true},
    {name: 'create_workout_run', area: 'workout', write: true},
    {name: 'update_workout_run', area: 'workout', write: true},
    {name: 'delete_workout_run', area: 'workout', write: true},
    {name: 'list_tags', area: 'time', write: false},
    {name: 'list_tag_namespaces', area: 'time', write: false},
    {name: 'search_tags', area: 'time', write: false},
    {name: 'list_timespans', area: 'time', write: false},
    {name: 'list_tagged_timespans', area: 'time', write: false},
    {name: 'list_tag_colors', area: 'time', write: false},
    {name: 'list_activities', area: 'time', write: false},
    {name: 'list_reminders', area: 'time', write: false},
    {name: 'get_time_stats', area: 'time', write: false},
    {name: 'create_tag', area: 'time', write: true},
    {name: 'update_tag', area: 'time', write: true},
    {name: 'delete_tag', area: 'time', write: true},
    {name: 'create_timespan', area: 'time', write: true},
    {name: 'update_timespan', area: 'time', write: true},
    {name: 'set_timespan_tags', area: 'time', write: true},
    {name: 'delete_timespan', area: 'time', write: true},
    {name: 'create_activity', area: 'time', write: true},
    {name: 'update_activity', area: 'time', write: true},
    {name: 'delete_activity', area: 'time', write: true},
    {name: 'create_reminder', area: 'time', write: true},
    {name: 'update_reminder', area: 'time', write: true},
    {name: 'set_reminder_activities', area: 'time', write: true},
    {name: 'delete_reminder', area: 'time', write: true},
    {name: 'set_tag_color', area: 'time', write: true},
    {name: 'delete_tag_color', area: 'time', write: true},
    {name: 'list_goals', area: 'goals', write: false},
    {name: 'list_dashboards', area: 'goals', write: false},
    {name: 'create_goal', area: 'goals', write: true},
    {name: 'update_goal', area: 'goals', write: true},
    {name: 'delete_goal', area: 'goals', write: true},
    {name: 'create_dashboard', area: 'goals', write: true},
    {name: 'update_dashboard', area: 'goals', write: true},
    {name: 'delete_dashboard', area: 'goals', write: true},
] as const;

export type PermissionName = (typeof PERMISSIONS)[number]['name'];

// How a token reaches one area: not at all, the whole area read or written, or chosen permissions.
export type AreaChoice = 'none' | 'read' | 'write' | 'custom';

// TokenAccess is a token's scopes as the form shows them. checked holds the chosen permissions of
// the areas set to custom; it may hold others, which are ignored.
export type TokenAccess = {
    choices: Record<AccessArea, AreaChoice>;
    checked: Set<PermissionName>;
};

// AreaPermissions lists an area's permissions, reads first.
export const AreaPermissions = (area: AccessArea): PermissionName[] => {
    const out: PermissionName[] = [];
    for (const p of PERMISSIONS) {
        if (p.area === area) {
            out.push(p.name);
        }
    }
    return out;
};

// CoveredBy lists the permissions of an area a choice gives: reads for read, all for write. For
// custom and none it is empty; custom keeps its own list.
export const CoveredBy = (area: AccessArea, choice: AreaChoice): PermissionName[] => {
    const out: PermissionName[] = [];
    for (const p of PERMISSIONS) {
        if (p.area !== area) {
            continue;
        }
        if (choice === 'write' || (choice === 'read' && !p.write)) {
            out.push(p.name);
        }
    }
    return out;
};

// ChooseArea sets an area's choice. Switching to custom starts from what the area gave before, so
// it takes nothing away until a box is unticked.
export const ChooseArea = (access: TokenAccess, area: AccessArea, choice: AreaChoice): TokenAccess => {
    const checked = new Set(access.checked);
    if (choice === 'custom') {
        for (const perm of AreaPermissions(area)) {
            checked.delete(perm);
        }
        for (const perm of CoveredBy(area, access.choices[area])) {
            checked.add(perm);
        }
    }
    return {choices: {...access.choices, [area]: choice}, checked};
};

// ParseScopes reads a token's scopes, e.g. "food:read,create_plan". An area with single
// permissions is custom, with the ones its area level gives checked as well. Unknown parts are
// skipped; the server never stores them.
export const ParseScopes = (scopes: string): TokenAccess => {
    const levels: Record<AccessArea, AreaChoice> = {food: 'none', body: 'none', workout: 'none', time: 'none', goals: 'none'};
    const single = new Set<PermissionName>();

    for (const part of scopes.split(',')) {
        const [area, level] = part.split(':');
        const isArea = (ACCESS_AREAS as readonly string[]).includes(area);
        if (isArea && (level === 'read' || level === 'write')) {
            levels[area as AccessArea] = level;
            continue;
        }
        for (const p of PERMISSIONS) {
            if (p.name === part) {
                single.add(p.name);
            }
        }
    }

    const choices = {...levels};
    const checked = new Set<PermissionName>();
    for (const area of ACCESS_AREAS) {
        const own = AreaPermissions(area).filter((name) => single.has(name));
        if (own.length === 0) {
            continue;
        }
        choices[area] = 'custom';
        for (const name of [...own, ...CoveredBy(area, levels[area])]) {
            checked.add(name);
        }
    }
    return {choices, checked};
};

// customLevel is the area level a custom area's checked permissions add up to: write when all are
// checked, read when every read is, else none.
const customLevel = (area: AccessArea, checked: Set<PermissionName>): AreaChoice => {
    const all = AreaPermissions(area);
    if (all.every((name) => checked.has(name))) {
        return 'write';
    }
    if (CoveredBy(area, 'read').every((name) => checked.has(name))) {
        return 'read';
    }
    return 'none';
};

// BuildScopes writes the form's access as the server reads it: whole areas first, then single
// permissions, each in catalog order, so it matches what the server stores. A custom area with
// every permission, or every read, checked is written as the area, so it keeps covering
// permissions added to the area later.
export const BuildScopes = (access: TokenAccess): string => {
    const areas: string[] = [];
    const single: PermissionName[] = [];

    for (const area of ACCESS_AREAS) {
        let level = access.choices[area];
        if (level === 'custom') {
            level = customLevel(area, access.checked);
        }
        if (level === 'read' || level === 'write') {
            areas.push(`${area}:${level}`);
        }
        if (access.choices[area] !== 'custom' || level === 'write') {
            continue;
        }
        const covered = CoveredBy(area, level);
        for (const name of AreaPermissions(area)) {
            if (access.checked.has(name) && !covered.includes(name)) {
                single.push(name);
            }
        }
    }
    return [...areas, ...single].join(',');
};
