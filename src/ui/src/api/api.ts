import {GetCookieValue} from '../utils/cookies';
import {LocalGetServer, LocalGetServerToken, LocalStoreServer, LocalStoreServerToken} from '../utils/localstate';
import {
    TblUser,
    TblUserFood,
    CreateUserEventLog,
    TblUserEvent,
    TblUserEventLog,
    UserEventFoodLog,
    TblUpdateUser,
    UpdateUserEventLog,
    UserBodyLog,
    TblUserBodyLog,
    TblUserBodyMetric,
    TblDataSource,
    TblDataSourceFood,
    TblUserGoal,
    TblUserTag,
    TblUserTimespan,
    TaggedTimespan,
    UserSession,
    TblUserAccessToken,
    TblUserDashboard,
    TblUserTagColor,
    TblUserActivity,
    ActivityWithTag,
    NewUserActivityRequest,
    UpdateUserActivityRequest,
    TblUserReminder,
    ReminderWithActivities,
    NewUserReminder,
    SetUserReminderActivitiesRequest,
    TblUserExercise,
    TblUserWorkout,
    TblUserPlan,
    WorkoutLogWithSteps,
    NewWorkoutLog,
    TblUserWorkoutLog,
} from './types';
import {StatsTimeRequest, TimespanTagDurationPoint} from './types_stats_time';
import {BodyLogStatsTimeRequest, BodyLogMetricPoint} from './types_stats_bodylog';
import {ExerciseStatsRequest, ExercisePoint} from './types_stats_exercises';
import {MacronutrientPoint, MacroStatsRequest} from './types_stats_macros';
import {EventLogPoint, EventLogStatsRequest} from './types_stats_eventlogs';
import {Problem, ProblemContentType, ProblemTypeAlreadyExists, ProblemTypeValidation} from './types_problem';
import {ProblemText} from './problem_text';

export class ApiError extends Error {
    public readonly status: number;
    public readonly url: string;
    public readonly method: string;
    // The problem details body, or null when the response was not one (e.g. a proxy's error page).
    public readonly problem: Problem | null;

    constructor(status: number, statusText: string, url: string, method: string, problem: Problem | null = null) {
        const message = `[${method}] [${status}] [${url}] ${statusText.trim()}`;

        super(message);

        this.name = 'HttpRequestError';
        this.status = status;
        this.url = url;
        this.method = method;
        this.problem = problem;

        Object.setPrototypeOf(this, new.target.prototype);
    }

    public isUnauthorizedError(): boolean {
        return this.status === 401;
    }

    // The message for the user in the UI language (from the problem's code), else the server's
    // detail, or null if it sent neither.
    public userMessage(): string | null {
        if (this.problem === null) {
            return null;
        }
        const detail = typeof this.problem.detail === 'string' ? this.problem.detail : '';
        const text = ProblemText(this.problem.code, this.problem.params, detail);
        return text === '' ? null : text;
    }

    // Field messages keyed by JSON Pointer ("#/portion"); empty unless the problem type defines field errors.
    public fieldErrors(): Map<string, string> {
        const out = new Map<string, string>();
        if (this.problem === null || !Array.isArray(this.problem.errors)) {
            return out;
        }
        if (this.problem.type !== ProblemTypeValidation && this.problem.type !== ProblemTypeAlreadyExists) {
            return out;
        }
        for (const e of this.problem.errors) {
            if (typeof e === 'object' && e !== null && typeof e.pointer === 'string' && typeof e.detail === 'string') {
                out.set(e.pointer, ProblemText(e.code, e.params, e.detail));
            }
        }
        return out;
    }
}

let ApiBase = LocalGetServer() ?? '';
export const GetApiBase = () => ApiBase;
export const SetApiBase = (base: string) => {
    if (base.endsWith('/')) {
        base = base.substring(0, base.length - 1);
    }
    ApiBase = base;
    LocalStoreServer(base);
};

let authToken = LocalGetServerToken() ?? '';
export const GetAuthToken = () => authToken;
export const SetAuthToken = (base: string) => {
    authToken = base;
    LocalStoreServerToken(base);
};

const apiFetch = (path: string, args?: RequestInit) => {
    const headers = new Headers(args?.headers);
    if (authToken) {
        headers.set('Authorization', `Bearer ${authToken}`);
    }
    return fetch(path, {...args, headers});
};

const throwFailureReason = async (r: Response, path: string, args?: RequestInit): Promise<never> => {
    const method = args?.method ?? 'GET';
    const reason = await r.text();

    const contentType = (r.headers.get('content-type') ?? '').trim().toLowerCase();
    if (!contentType.startsWith(ProblemContentType)) {
        throw new ApiError(r.status, reason, path, method);
    }

    let parsed: unknown;
    try {
        parsed = JSON.parse(reason);
    } catch {
        throw new ApiError(r.status, reason, path, method);
    }
    if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
        throw new ApiError(r.status, reason, path, method);
    }

    const problem = parsed as Problem;
    const detail = typeof problem.detail === 'string' ? problem.detail : undefined;
    const title = typeof problem.title === 'string' ? problem.title : '';
    throw new ApiError(r.status, detail ?? title, path, method, {...problem, detail, title});
};

const fetchNone = async (path: string, args?: RequestInit): Promise<void> => {
    const response = await apiFetch(path, args);

    if (response.status !== 200) {
        await throwFailureReason(response, path, args);
    }
};

const fetchJson = async <T>(path: string, args?: RequestInit): Promise<T> => {
    const response = await apiFetch(path, args);

    if (response.status !== 200) {
        await throwFailureReason(response, path, args);
    }

    return (await response.json()) as T;
};

export const HasAuth = () => {
    if (authToken) {
        return true;
    }
    return GetCookieValue('ponponpon') !== null;
};

export const IsCrossOrigin = (base: string) => {
    const apiUrl = new URL(base, window.location.origin);
    return apiUrl.origin !== window.location.origin;
};

export const ApiLogout = async (): Promise<boolean> => {
    return apiFetch(`${ApiBase}/api/logout`).then((r) => r.status === 200);
};

export const ApiWhoAmI = (): Promise<TblUser> => {
    return fetchJson(`${ApiBase}/api/whoami`);
};

export const ApiGetUserFoods = (): Promise<TblUserFood[]> => {
    return fetchJson(`${ApiBase}/api/foods`);
};

export const ApiGetUserEvents = (): Promise<TblUserEvent[]> => {
    return fetchJson(`${ApiBase}/api/events`);
};

export const ApiGetUserEventLog = (): Promise<TblUserEventLog[]> => {
    return fetchJson(`${ApiBase}/api/eventlogs`);
};

// n is the most to return (-1: all), newest first, after skipping offset.
export const ApiGetUserEventFoodLog = (n = -1, offset = 0): Promise<UserEventFoodLog[]> => {
    return fetchJson(`${ApiBase}/api/eventfoodlogs?n=${n}&offset=${offset}`);
};

export const ApiGetUserBodyLog = (): Promise<UserBodyLog[]> => {
    return fetchJson(`${ApiBase}/api/bodylog`);
};

export const ApiGetUserBodyMetrics = (): Promise<TblUserBodyMetric[]> => {
    return fetchJson(`${ApiBase}/api/bodymetrics`);
};

export const ApiGetUserGoals = (): Promise<TblUserGoal[]> => {
    return fetchJson(`${ApiBase}/api/goals`);
};

export const ApiGetUserTags = (): Promise<TblUserTag[]> => {
    return fetchJson(`${ApiBase}/api/tags`);
};

export const ApiGetUserNamespaces = (): Promise<string[]> => {
    return fetchJson(`${ApiBase}/api/tags/namespaces`);
};

export const ApiGetUserNamespacesTags = (namespace: string, search: string): Promise<TblUserTag[]> => {
    const encodedNamespace = encodeURIComponent(namespace);
    const encodedSearch = encodeURIComponent(search);
    return fetchJson(`${ApiBase}/api/tags/search?namespace=${encodedNamespace}&s=${encodedSearch}&limit=30`);
};

// n is the most to return (-1: all), newest first, after skipping offset.
export const ApiGetUserTimespans = (n = -1, offset = 0): Promise<TaggedTimespan[]> => {
    return fetchJson(`${ApiBase}/api/timespans/tagged?n=${n}&offset=${offset}`);
};

export const ApiGetDataSources = (): Promise<TblDataSource[]> => {
    return fetchJson(`${ApiBase}/api/datasources`);
};

export const ApiGetDataSourceFoods = (dataSourceID: number, search: string): Promise<TblDataSourceFood[]> => {
    const encodedSearch = encodeURIComponent(search);
    return fetchJson(`${ApiBase}/api/datasources/${dataSourceID}/${encodedSearch}`);
};

export const ApiUpdateUser = (user: TblUpdateUser): Promise<TblUser> => {
    return fetchJson(`${ApiBase}/api/user/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(user),
    });
};

export const ApiUpdateUserFood = (food: TblUserFood): Promise<void> => {
    return fetchNone(`${ApiBase}/api/food/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(food),
    });
};

export const ApiUpdateUserTimespanTags = (ts: TaggedTimespan): Promise<void> => {
    return fetchNone(`${ApiBase}/api/timespan/update/tags`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(ts),
    });
};

export const ApiNewUserFood = (food: TblUserFood): Promise<TblUserFood> => {
    return fetchJson(`${ApiBase}/api/food/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(food),
    });
};

export const ApiNewUserBodyLog = (log: UserBodyLog): Promise<UserBodyLog> => {
    return fetchJson(`${ApiBase}/api/bodylog/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(log),
    });
};

export const ApiNewUserBodyMetric = (metric: TblUserBodyMetric): Promise<TblUserBodyMetric> => {
    return fetchJson(`${ApiBase}/api/bodymetric/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(metric),
    });
};

export const ApiDeleteUserBodyMetric = (metric: TblUserBodyMetric): Promise<void> => {
    return fetchNone(`${ApiBase}/api/bodymetric/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(metric),
    });
};

export const ApiNewUserGoal = (goal: TblUserGoal): Promise<TblUserGoal> => {
    return fetchJson(`${ApiBase}/api/goal/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(goal),
    });
};
export const ApiUpdateUserGoal = (goal: TblUserGoal): Promise<TblUserGoal> => {
    return fetchJson(`${ApiBase}/api/goal/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(goal),
    });
};
export const ApiNewUserTag = (tag: TblUserTag): Promise<TblUserTag> => {
    return fetchJson(`${ApiBase}/api/tag/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(tag),
    });
};

export const ApiDeleteUserTag = (tag: TblUserTag): Promise<void> => {
    return fetchNone(`${ApiBase}/api/tag/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(tag),
    });
};

export const ApiUpdateUserTag = (tag: TblUserTag, newNamespace: string, newName: string, merge = false): Promise<void> => {
    return fetchNone(`${ApiBase}/api/tag/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify({
            namespace: tag.namespace,
            name: tag.name,
            new_namespace: newNamespace,
            new_name: newName,
            merge,
        }),
    });
};

export const ApiNewUserTimespan = (tag: TaggedTimespan): Promise<TaggedTimespan> => {
    return fetchJson(`${ApiBase}/api/timespan/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(tag),
    });
};

export const ApiUpdateUserTimespan = (tag: TblUserTimespan): Promise<void> => {
    return fetchNone(`${ApiBase}/api/timespan/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(tag),
    });
};

export const ApiDeleteUserGoal = (goal: TblUserGoal): Promise<void> => {
    return fetchNone(`${ApiBase}/api/goal/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(goal),
    });
};

export const ApiUpdateUserBodyLog = (log: UserBodyLog): Promise<UserBodyLog> => {
    return fetchJson(`${ApiBase}/api/bodylog/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(log),
    });
};

export const ApiDeleteUserBodyLog = (log: TblUserBodyLog): Promise<void> => {
    return fetchNone(`${ApiBase}/api/bodylog/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(log),
    });
};

export const ApiDeleteUserFood = (food: TblUserFood): Promise<void> => {
    return fetchNone(`${ApiBase}/api/food/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(food),
    });
};

export const ApiDeleteUserTimespan = (ts: TblUserTimespan): Promise<void> => {
    return fetchNone(`${ApiBase}/api/timespan/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(ts),
    });
};

export const ApiGetUserActivities = (): Promise<ActivityWithTag[]> => {
    return fetchJson(`${ApiBase}/api/activities`);
};

export const ApiNewUserActivity = (req: NewUserActivityRequest): Promise<TblUserActivity> => {
    return fetchJson(`${ApiBase}/api/activity/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(req),
    });
};

export const ApiUpdateUserActivity = (req: UpdateUserActivityRequest): Promise<void> => {
    return fetchNone(`${ApiBase}/api/activity/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(req),
    });
};

export const ApiDeleteUserActivity = (activity: TblUserActivity): Promise<void> => {
    return fetchNone(`${ApiBase}/api/activity/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(activity),
    });
};

export const ApiGetUserReminders = (): Promise<ReminderWithActivities[]> => {
    return fetchJson(`${ApiBase}/api/reminders`);
};

export const ApiNewUserReminder = (req: NewUserReminder): Promise<TblUserReminder> => {
    return fetchJson(`${ApiBase}/api/reminder/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(req),
    });
};

export const ApiUpdateUserReminder = (reminder: TblUserReminder): Promise<void> => {
    return fetchNone(`${ApiBase}/api/reminder/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(reminder),
    });
};

export const ApiUpdateUserReminderActivities = (req: SetUserReminderActivitiesRequest): Promise<void> => {
    return fetchNone(`${ApiBase}/api/reminder/update/activities`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(req),
    });
};

export const ApiDeleteUserReminder = (reminder: TblUserReminder): Promise<void> => {
    return fetchNone(`${ApiBase}/api/reminder/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(reminder),
    });
};

export const ApiUpdateUserEventLog = (eventlog: UpdateUserEventLog): Promise<UserEventFoodLog> => {
    return fetchJson(`${ApiBase}/api/eventfoodlog/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(eventlog),
    });
};

export const ApiDeleteUserEventLog = (eventlog: TblUserEventLog): Promise<void> => {
    return fetchNone(`${ApiBase}/api/eventlog/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(eventlog),
    });
};

export const ApiGetUserSessions = (): Promise<UserSession[]> => {
    return fetchJson(`${ApiBase}/api/sessions`);
};

export const ApiDeleteUserSession = (session: UserSession): Promise<void> => {
    return fetchNone(`${ApiBase}/api/session/delete`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({token_id: session.token_id}),
    });
};

export const ApiUpdateUserSession = (session: UserSession, userAgent: string): Promise<void> => {
    return fetchNone(`${ApiBase}/api/session/update`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({token_id: session.token_id, user_agent: userAgent}),
    });
};

export const ApiGetAccessTokens = (): Promise<TblUserAccessToken[]> => {
    return fetchJson(`${ApiBase}/api/accesstokens`);
};

// ApiNewAccessToken makes a token; secret is the token itself, returned only this once.
export const ApiNewAccessToken = (
    name: string,
    scopes: string,
    expires: number
): Promise<{token: TblUserAccessToken; secret: string}> => {
    return fetchJson(`${ApiBase}/api/accesstoken/new`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({name, scopes, expires}),
    });
};

// ApiUpdateAccessToken changes a token's name, scopes and expiry; the token itself stays the same.
export const ApiUpdateAccessToken = (id: number, name: string, scopes: string, expires: number): Promise<void> => {
    return fetchNone(`${ApiBase}/api/accesstoken/update`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({id, name, scopes, expires}),
    });
};

export const ApiDeleteAccessToken = (id: number): Promise<void> => {
    return fetchNone(`${ApiBase}/api/accesstoken/delete`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({id}),
    });
};

export const ApiGetDashboards = (): Promise<TblUserDashboard[]> => {
    return fetchJson(`${ApiBase}/api/dashboards`);
};

export const ApiNewDashboard = (name: string, data: string): Promise<TblUserDashboard> => {
    return fetchJson(`${ApiBase}/api/dashboard/new`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({name, data}),
    });
};

export const ApiUpdateDashboard = (id: number, name: string, data: string): Promise<void> => {
    return fetchNone(`${ApiBase}/api/dashboard/update`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({id, name, data}),
    });
};

export const ApiDeleteDashboard = (id: number): Promise<void> => {
    return fetchNone(`${ApiBase}/api/dashboard/delete`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({id}),
    });
};

export const ApiGetUserTagColors = (): Promise<TblUserTagColor[]> => fetchJson(`${ApiBase}/api/tag/colors`);

export const ApiSetUserTagColors = (colors: TblUserTagColor[]): Promise<void> =>
    fetchNone(`${ApiBase}/api/tag/color/set`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({colors}),
    });

export const ApiDeleteUserTagColors = (namespace: string[]): Promise<void> =>
    fetchNone(`${ApiBase}/api/tag/color/delete`, {
        headers: {'content-type': 'application/json'},
        method: 'POST',
        body: JSON.stringify({namespace}),
    });

export const ApiNewEventLog = (food: CreateUserEventLog): Promise<UserEventFoodLog> => {
    return fetchJson(`${ApiBase}/api/eventlog/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(food),
    });
};

export const ApiGetStatsTime = (query: StatsTimeRequest): Promise<TimespanTagDurationPoint[]> => {
    return fetchJson(`${ApiBase}/api/stats/time`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(query),
    });
};

export const ApiGetBodyLogStatsTime = (query: BodyLogStatsTimeRequest): Promise<BodyLogMetricPoint[]> => {
    return fetchJson(`${ApiBase}/api/stats/bodylog`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(query),
    });
};
export const ApiGetExerciseStats = (query: ExerciseStatsRequest): Promise<ExercisePoint[]> => {
    return fetchJson(`${ApiBase}/api/stats/exercises`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(query),
    });
};
export const ApiGetStatsMacro = (query: MacroStatsRequest): Promise<MacronutrientPoint[]> => {
    return fetchJson(`${ApiBase}/api/stats/macros`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(query),
    });
};

export const ApiGetStatsEventLog = (query: EventLogStatsRequest): Promise<EventLogPoint[]> => {
    return fetchJson(`${ApiBase}/api/stats/eventlogs`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(query),
    });
};

export const ApiGetUserExercises = (): Promise<TblUserExercise[]> => {
    return fetchJson(`${ApiBase}/api/exercises`);
};

export const ApiNewUserExercise = (e: TblUserExercise): Promise<TblUserExercise> => {
    return fetchJson(`${ApiBase}/api/exercise/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(e),
    });
};

export const ApiUpdateUserExercise = (e: TblUserExercise): Promise<void> => {
    return fetchNone(`${ApiBase}/api/exercise/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(e),
    });
};

export const ApiDeleteUserExercise = (e: TblUserExercise): Promise<void> => {
    return fetchNone(`${ApiBase}/api/exercise/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(e),
    });
};

export const ApiGetUserWorkouts = (): Promise<TblUserWorkout[]> => {
    return fetchJson(`${ApiBase}/api/workouts`);
};

export const ApiNewUserWorkout = (w: TblUserWorkout): Promise<TblUserWorkout> => {
    return fetchJson(`${ApiBase}/api/workout/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(w),
    });
};

export const ApiUpdateUserWorkout = (w: TblUserWorkout): Promise<void> => {
    return fetchNone(`${ApiBase}/api/workout/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(w),
    });
};

export const ApiDeleteUserWorkout = (w: TblUserWorkout): Promise<void> => {
    return fetchNone(`${ApiBase}/api/workout/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(w),
    });
};

export const ApiGetUserPlans = (): Promise<TblUserPlan[]> => {
    return fetchJson(`${ApiBase}/api/plans`);
};

export const ApiNewUserPlan = (p: TblUserPlan): Promise<TblUserPlan> => {
    return fetchJson(`${ApiBase}/api/plan/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(p),
    });
};

// ApiUpdateUserPlan saves the plan's name, note and structure. The server moves the plan's next
// workout into the new structure, so reload the plans to see where it ended up.
export const ApiUpdateUserPlan = (p: TblUserPlan): Promise<void> => {
    return fetchNone(`${ApiBase}/api/plan/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(p),
    });
};

export const ApiDeleteUserPlan = (p: TblUserPlan): Promise<void> => {
    return fetchNone(`${ApiBase}/api/plan/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(p),
    });
};

// ApiSetUserPlanPosition sets the plan's next workout. The server moves a position past a week's
// last workout or the plan's last week into the plan, so reload the plans to see where it ended up.
export const ApiSetUserPlanPosition = (id: number, week: number, slot: number): Promise<void> => {
    return fetchNone(`${ApiBase}/api/plan/position`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify({id, week, slot}),
    });
};

// ApiGetExerciseHistory loads the newest n workout logs (all for n < 1) with a done step of the
// exercise, newest first, each holding only that exercise's steps.
export const ApiGetExerciseHistory = (exerciseID: number, n = -1): Promise<WorkoutLogWithSteps[]> => {
    const query = n > 0 ? `?n=${n}` : '';
    return fetchJson(`${ApiBase}/api/exercises/${exerciseID}/history${query}`);
};

export const ApiGetUserWorkoutLogs = (n = -1, offset = 0): Promise<WorkoutLogWithSteps[]> => {
    return fetchJson(`${ApiBase}/api/workoutlogs?n=${n}&offset=${offset}`);
};

export const ApiNewUserWorkoutLog = (req: NewWorkoutLog): Promise<WorkoutLogWithSteps> => {
    return fetchJson(`${ApiBase}/api/workoutlog/new`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(req),
    });
};

export const ApiUpdateUserWorkoutLog = (log: WorkoutLogWithSteps): Promise<WorkoutLogWithSteps> => {
    return fetchJson(`${ApiBase}/api/workoutlog/update`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(log),
    });
};

export const ApiDeleteUserWorkoutLog = (log: TblUserWorkoutLog): Promise<void> => {
    return fetchNone(`${ApiBase}/api/workoutlog/delete`, {
        headers: {
            'content-type': 'application/json',
        },
        method: 'POST',
        body: JSON.stringify(log),
    });
};
