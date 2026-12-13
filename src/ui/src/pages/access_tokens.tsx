// Personal access tokens: made, edited, listed and revoked here, with a login. A token may do only
// what it is given: whole areas of data, read or read and change, or single permissions.
import {useEffect, useId, useState} from 'preact/hooks';
import {TblUserAccessToken} from '../api/types';
import {
    ApiDeleteAccessToken,
    ApiError,
    ApiGetAccessTokens,
    ApiNewAccessToken,
    ApiUpdateAccessToken,
    GetApiBase,
} from '../api/api';
import {
    ACCESS_AREAS,
    AccessArea,
    AreaChoice,
    AreaPermissions,
    BuildScopes,
    ChooseArea,
    ParseScopes,
    PermissionName,
    TokenAccess,
} from '../api/permissions';
import {ErrorDiv, ErrorDivMsg} from '../components/error_div';
import {FieldError} from '../components/field_error';
import {DropdownButton} from '../components/drop_down_button';
import {FormatSmartTimestamp} from '../utils/date_utils';
import {CopyText} from '../utils/clipboard';
import {EditorDialog} from '../components/editor_dialog';
import {messages as t} from '@i18n';

const AREA_LABELS: Record<AccessArea, string> = {
    food: t.tokens_area_food,
    body: t.tokens_area_body,
    workout: t.tokens_area_workout,
    time: t.tokens_area_time,
    goals: t.tokens_area_goals,
};

const CHOICE_LABELS: Record<AreaChoice, string> = {
    none: t.tokens_level_none,
    read: t.tokens_level_read,
    write: t.tokens_level_write,
    custom: t.tokens_level_custom,
};

const PERMISSION_LABELS: Record<PermissionName, string> = {
    list_foods: t.tokens_perm_list_foods,
    list_events: t.tokens_perm_list_events,
    get_event: t.tokens_perm_get_event,
    list_event_logs: t.tokens_perm_list_event_logs,
    list_event_food_logs: t.tokens_perm_list_event_food_logs,
    list_data_sources: t.tokens_perm_list_data_sources,
    search_data_source: t.tokens_perm_search_data_source,
    get_macro_stats: t.tokens_perm_get_macro_stats,
    get_event_log_stats: t.tokens_perm_get_event_log_stats,
    create_food: t.tokens_perm_create_food,
    update_food: t.tokens_perm_update_food,
    delete_food: t.tokens_perm_delete_food,
    create_event_log: t.tokens_perm_create_event_log,
    delete_event_log: t.tokens_perm_delete_event_log,
    update_event_food_log: t.tokens_perm_update_event_food_log,
    list_body_logs: t.tokens_perm_list_body_logs,
    list_body_metrics: t.tokens_perm_list_body_metrics,
    get_body_log_stats: t.tokens_perm_get_body_log_stats,
    create_body_log: t.tokens_perm_create_body_log,
    update_body_log: t.tokens_perm_update_body_log,
    delete_body_log: t.tokens_perm_delete_body_log,
    create_body_metric: t.tokens_perm_create_body_metric,
    delete_body_metric: t.tokens_perm_delete_body_metric,
    list_exercises: t.tokens_perm_list_exercises,
    get_exercise_history: t.tokens_perm_get_exercise_history,
    list_workouts: t.tokens_perm_list_workouts,
    list_plans: t.tokens_perm_list_plans,
    list_workout_runs: t.tokens_perm_list_workout_runs,
    get_exercise_stats: t.tokens_perm_get_exercise_stats,
    create_exercise: t.tokens_perm_create_exercise,
    update_exercise: t.tokens_perm_update_exercise,
    delete_exercise: t.tokens_perm_delete_exercise,
    create_workout: t.tokens_perm_create_workout,
    update_workout: t.tokens_perm_update_workout,
    delete_workout: t.tokens_perm_delete_workout,
    create_plan: t.tokens_perm_create_plan,
    update_plan: t.tokens_perm_update_plan,
    delete_plan: t.tokens_perm_delete_plan,
    set_plan_position: t.tokens_perm_set_plan_position,
    create_workout_run: t.tokens_perm_create_workout_run,
    update_workout_run: t.tokens_perm_update_workout_run,
    delete_workout_run: t.tokens_perm_delete_workout_run,
    list_tags: t.tokens_perm_list_tags,
    list_tag_namespaces: t.tokens_perm_list_tag_namespaces,
    search_tags: t.tokens_perm_search_tags,
    list_timespans: t.tokens_perm_list_timespans,
    list_tagged_timespans: t.tokens_perm_list_tagged_timespans,
    list_tag_colors: t.tokens_perm_list_tag_colors,
    list_activities: t.tokens_perm_list_activities,
    list_reminders: t.tokens_perm_list_reminders,
    get_time_stats: t.tokens_perm_get_time_stats,
    create_tag: t.tokens_perm_create_tag,
    update_tag: t.tokens_perm_update_tag,
    delete_tag: t.tokens_perm_delete_tag,
    create_timespan: t.tokens_perm_create_timespan,
    update_timespan: t.tokens_perm_update_timespan,
    set_timespan_tags: t.tokens_perm_set_timespan_tags,
    delete_timespan: t.tokens_perm_delete_timespan,
    create_activity: t.tokens_perm_create_activity,
    update_activity: t.tokens_perm_update_activity,
    delete_activity: t.tokens_perm_delete_activity,
    create_reminder: t.tokens_perm_create_reminder,
    update_reminder: t.tokens_perm_update_reminder,
    set_reminder_activities: t.tokens_perm_set_reminder_activities,
    delete_reminder: t.tokens_perm_delete_reminder,
    set_tag_color: t.tokens_perm_set_tag_color,
    delete_tag_color: t.tokens_perm_delete_tag_color,
    list_goals: t.tokens_perm_list_goals,
    list_dashboards: t.tokens_perm_list_dashboards,
    create_goal: t.tokens_perm_create_goal,
    update_goal: t.tokens_perm_update_goal,
    delete_goal: t.tokens_perm_delete_goal,
    create_dashboard: t.tokens_perm_create_dashboard,
    update_dashboard: t.tokens_perm_update_dashboard,
    delete_dashboard: t.tokens_perm_delete_dashboard,
};

// What each permission gives, in a sentence, so it is clear what ticking it hands over.
const PERMISSION_DESCRIPTIONS: Record<PermissionName, string> = {
    list_foods: t.tokens_perm_desc_list_foods,
    list_events: t.tokens_perm_desc_list_events,
    get_event: t.tokens_perm_desc_get_event,
    list_event_logs: t.tokens_perm_desc_list_event_logs,
    list_event_food_logs: t.tokens_perm_desc_list_event_food_logs,
    list_data_sources: t.tokens_perm_desc_list_data_sources,
    search_data_source: t.tokens_perm_desc_search_data_source,
    get_macro_stats: t.tokens_perm_desc_get_macro_stats,
    get_event_log_stats: t.tokens_perm_desc_get_event_log_stats,
    create_food: t.tokens_perm_desc_create_food,
    update_food: t.tokens_perm_desc_update_food,
    delete_food: t.tokens_perm_desc_delete_food,
    create_event_log: t.tokens_perm_desc_create_event_log,
    delete_event_log: t.tokens_perm_desc_delete_event_log,
    update_event_food_log: t.tokens_perm_desc_update_event_food_log,
    list_body_logs: t.tokens_perm_desc_list_body_logs,
    list_body_metrics: t.tokens_perm_desc_list_body_metrics,
    get_body_log_stats: t.tokens_perm_desc_get_body_log_stats,
    create_body_log: t.tokens_perm_desc_create_body_log,
    update_body_log: t.tokens_perm_desc_update_body_log,
    delete_body_log: t.tokens_perm_desc_delete_body_log,
    create_body_metric: t.tokens_perm_desc_create_body_metric,
    delete_body_metric: t.tokens_perm_desc_delete_body_metric,
    list_exercises: t.tokens_perm_desc_list_exercises,
    get_exercise_history: t.tokens_perm_desc_get_exercise_history,
    list_workouts: t.tokens_perm_desc_list_workouts,
    list_plans: t.tokens_perm_desc_list_plans,
    list_workout_runs: t.tokens_perm_desc_list_workout_runs,
    get_exercise_stats: t.tokens_perm_desc_get_exercise_stats,
    create_exercise: t.tokens_perm_desc_create_exercise,
    update_exercise: t.tokens_perm_desc_update_exercise,
    delete_exercise: t.tokens_perm_desc_delete_exercise,
    create_workout: t.tokens_perm_desc_create_workout,
    update_workout: t.tokens_perm_desc_update_workout,
    delete_workout: t.tokens_perm_desc_delete_workout,
    create_plan: t.tokens_perm_desc_create_plan,
    update_plan: t.tokens_perm_desc_update_plan,
    delete_plan: t.tokens_perm_desc_delete_plan,
    set_plan_position: t.tokens_perm_desc_set_plan_position,
    create_workout_run: t.tokens_perm_desc_create_workout_run,
    update_workout_run: t.tokens_perm_desc_update_workout_run,
    delete_workout_run: t.tokens_perm_desc_delete_workout_run,
    list_tags: t.tokens_perm_desc_list_tags,
    list_tag_namespaces: t.tokens_perm_desc_list_tag_namespaces,
    search_tags: t.tokens_perm_desc_search_tags,
    list_timespans: t.tokens_perm_desc_list_timespans,
    list_tagged_timespans: t.tokens_perm_desc_list_tagged_timespans,
    list_tag_colors: t.tokens_perm_desc_list_tag_colors,
    list_activities: t.tokens_perm_desc_list_activities,
    list_reminders: t.tokens_perm_desc_list_reminders,
    get_time_stats: t.tokens_perm_desc_get_time_stats,
    create_tag: t.tokens_perm_desc_create_tag,
    update_tag: t.tokens_perm_desc_update_tag,
    delete_tag: t.tokens_perm_desc_delete_tag,
    create_timespan: t.tokens_perm_desc_create_timespan,
    update_timespan: t.tokens_perm_desc_update_timespan,
    set_timespan_tags: t.tokens_perm_desc_set_timespan_tags,
    delete_timespan: t.tokens_perm_desc_delete_timespan,
    create_activity: t.tokens_perm_desc_create_activity,
    update_activity: t.tokens_perm_desc_update_activity,
    delete_activity: t.tokens_perm_desc_delete_activity,
    create_reminder: t.tokens_perm_desc_create_reminder,
    update_reminder: t.tokens_perm_desc_update_reminder,
    set_reminder_activities: t.tokens_perm_desc_set_reminder_activities,
    delete_reminder: t.tokens_perm_desc_delete_reminder,
    set_tag_color: t.tokens_perm_desc_set_tag_color,
    delete_tag_color: t.tokens_perm_desc_delete_tag_color,
    list_goals: t.tokens_perm_desc_list_goals,
    list_dashboards: t.tokens_perm_desc_list_dashboards,
    create_goal: t.tokens_perm_desc_create_goal,
    update_goal: t.tokens_perm_desc_update_goal,
    delete_goal: t.tokens_perm_desc_delete_goal,
    create_dashboard: t.tokens_perm_desc_create_dashboard,
    update_dashboard: t.tokens_perm_desc_update_dashboard,
    delete_dashboard: t.tokens_perm_desc_delete_dashboard,
};

// scopesText writes a token's scopes for people, an area at a time: "Food: Read, Workouts: 3 of 19".
const scopesText = (scopes: string): string => {
    const access = ParseScopes(scopes);
    const parts: string[] = [];
    for (const area of ACCESS_AREAS) {
        const choice = access.choices[area];
        if (choice === 'none') {
            continue;
        }
        let level = CHOICE_LABELS[choice];
        if (choice === 'custom') {
            const all = AreaPermissions(area);
            level = t.tokens_custom_count(all.filter((name) => access.checked.has(name)).length, all.length);
        }
        parts.push(t.tokens_scope(AREA_LABELS[area], level));
    }
    return parts.join(', ');
};

// endOfDay is the last millisecond of a yyyy-mm-dd date in local time, or 0 for none.
const endOfDay = (date: string): number => {
    if (date === '') {
        return 0;
    }
    const [y, m, d] = date.split('-').map(Number);
    return new Date(y, m - 1, d, 23, 59, 59, 999).getTime();
};

// dateInput is a time in ms as a yyyy-mm-dd date in local time, for a date input, or '' for 0.
const dateInput = (ms: number): string => {
    if (ms === 0) {
        return '';
    }
    const d = new Date(ms);
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
};

function TokenRow({
    token,
    onEdit,
    onRevoke,
}: {
    token: TblUserAccessToken;
    onEdit: (token: TblUserAccessToken) => void;
    onRevoke: (token: TblUserAccessToken) => void;
}) {
    return (
        <div className="surface-1 flex flex-col gap-2">
            <h2 className="break-all">{token.name}</h2>
            <small>{scopesText(token.scopes)}</small>
            <div className="flex flex-wrap justify-between items-end gap-2">
                <div className="flex flex-col">
                    <small>{t.tokens_created_at(FormatSmartTimestamp(token.created))}</small>
                    <small>
                        {token.last_used === 0 ? t.tokens_never_used : t.tokens_last_used(FormatSmartTimestamp(token.last_used))}
                    </small>
                    <small>
                        {token.expires === 0 ? t.tokens_never_expires : t.tokens_expires_at(FormatSmartTimestamp(token.expires))}
                    </small>
                </div>
                <DropdownButton
                    ariaLabel={t.tokens_actions_for(token.name)}
                    actions={[
                        {label: t.tokens_edit, onClick: () => onEdit(token)},
                        {
                            label: t.tokens_revoke,
                            dangerous: true,
                            onClick: () => {
                                if (confirm(t.tokens_revoke_confirm(token.name))) {
                                    onRevoke(token);
                                }
                            },
                        },
                    ]}
                />
            </div>
        </div>
    );
}

// The permissions of one area set to custom, as checkboxes, reads first.
function AreaPermissionList({
    area,
    checked,
    onToggle,
}: {
    area: AccessArea;
    checked: Set<PermissionName>;
    onToggle: (name: PermissionName, on: boolean) => void;
}) {
    const id = useId();
    return (
        <div role="group" aria-label={t.tokens_perms_legend(AREA_LABELS[area])} className="surface-3 flex flex-col gap-2">
            {AreaPermissions(area).map((name) => (
                <div key={name} className="flex items-start gap-2">
                    <input
                        id={`${id}-${name}`}
                        type="checkbox"
                        className="mt-1"
                        checked={checked.has(name)}
                        aria-describedby={`${id}-${name}-desc`}
                        onChange={(e) => onToggle(name, e.currentTarget.checked)}
                    />
                    <div className="flex flex-col">
                        <label htmlFor={`${id}-${name}`}>{PERMISSION_LABELS[name]}</label>
                        <small id={`${id}-${name}-desc`}>
                            {PERMISSION_DESCRIPTIONS[name]} <span className="font-mono">{name}</span>
                        </small>
                    </div>
                </div>
            ))}
        </div>
    );
}

// The dialog that makes a token, or edits one when token is given. onCreated gets a new token and,
// once, its secret; onUpdated gets an edited token.
function TokenDialog({
    token,
    onCreated,
    onUpdated,
    onClose,
}: {
    token: TblUserAccessToken | null;
    onCreated: (token: TblUserAccessToken, secret: string) => void;
    onUpdated: (token: TblUserAccessToken) => void;
    onClose: () => void;
}) {
    const [name, setName] = useState(token?.name ?? '');
    const [access, setAccess] = useState<TokenAccess>(() => ParseScopes(token?.scopes ?? ''));
    const [expires, setExpires] = useState(dateInput(token?.expires ?? 0));
    const [errors, setErrors] = useState<Map<string, string>>(new Map());
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [saving, setSaving] = useState(false);
    const id = useId();

    const choose = (area: AccessArea, choice: AreaChoice) => {
        setAccess((prev) => ChooseArea(prev, area, choice));
    };

    const toggle = (perm: PermissionName, on: boolean) => {
        setAccess((prev) => {
            const checked = new Set(prev.checked);
            if (on) {
                checked.add(perm);
            } else {
                checked.delete(perm);
            }
            return {choices: prev.choices, checked};
        });
    };

    const save = () => {
        if (saving) {
            return;
        }
        const scopes = BuildScopes(access);
        // A date left as it was keeps the stored time, which may not be the end of a local day.
        const until = token !== null && expires === dateInput(token.expires) ? token.expires : endOfDay(expires);
        setSaving(true);
        setErrors(new Map());
        setErrorMsg(null);
        const done =
            token === null
                ? ApiNewAccessToken(name.trim(), scopes, until).then((res) => onCreated(res.token, res.secret))
                : ApiUpdateAccessToken(token.id, name.trim(), scopes, until).then(() =>
                      onUpdated({...token, name: name.trim(), scopes, expires: until})
                  );
        done.catch((e: unknown) => {
            if (e instanceof ApiError && e.fieldErrors().size > 0) {
                setErrors(e.fieldErrors());
            } else {
                setErrorMsg(e instanceof Error ? e : String(e));
            }
        }).finally(() => setSaving(false));
    };

    const fieldError = (pointer: string) => errors.get(pointer);

    return (
        <EditorDialog
            title={token === null ? t.tokens_new : t.tokens_edit_title}
            saveLabel={token === null ? t.tokens_create : t.common_save}
            saving={saving}
            onSave={save}
            onClose={onClose}
        >
            <div className="flex flex-col gap-3">
                <label className="flex flex-col gap-1">
                    {t.tokens_name}
                    <input
                        className="w-full"
                        value={name}
                        placeholder={t.tokens_name_placeholder}
                        aria-invalid={fieldError('#/name') !== undefined || undefined}
                        aria-describedby={fieldError('#/name') !== undefined ? `${id}-name` : undefined}
                        onInput={(e) => setName(e.currentTarget.value)}
                    />
                </label>
                <FieldError id={`${id}-name`} message={fieldError('#/name')} />

                <div role="group" aria-labelledby={`${id}-access`} className="surface-2 flex flex-col gap-2">
                    <h3 id={`${id}-access`}>{t.tokens_access}</h3>
                    {ACCESS_AREAS.map((area) => (
                        <div key={area} className="flex flex-col gap-2">
                            <label className="flex flex-col gap-1">
                                {AREA_LABELS[area]}
                                <select
                                    value={access.choices[area]}
                                    aria-describedby={fieldError('#/scopes') !== undefined ? `${id}-scopes` : undefined}
                                    onChange={(e) => choose(area, e.currentTarget.value as AreaChoice)}
                                >
                                    <option value="none">{t.tokens_level_none}</option>
                                    <option value="read">{t.tokens_level_read}</option>
                                    <option value="write">{t.tokens_level_write}</option>
                                    <option value="custom">{t.tokens_level_custom}</option>
                                </select>
                            </label>
                            {access.choices[area] === 'custom' && (
                                <AreaPermissionList area={area} checked={access.checked} onToggle={toggle} />
                            )}
                        </div>
                    ))}
                    <FieldError id={`${id}-scopes`} message={fieldError('#/scopes')} />
                </div>

                <label className="flex flex-col gap-1">
                    {t.tokens_expires_label}
                    <input
                        type="date"
                        className="self-start"
                        value={expires}
                        aria-invalid={fieldError('#/expires') !== undefined || undefined}
                        aria-describedby={fieldError('#/expires') !== undefined ? `${id}-expires` : undefined}
                        onInput={(e) => setExpires(e.currentTarget.value)}
                    />
                </label>
                <FieldError id={`${id}-expires`} message={fieldError('#/expires')} />
            </div>
            <ErrorDiv errorMsg={errorMsg} />
        </EditorDialog>
    );
}

// A token just made, shown once so it can be copied.
// mcpURL is the address an AI app connects to with the token: the server's /mcp, with the token
// and this browser's time zone, so dates in tool results are the user's local ones.
const mcpURL = (secret: string): string => {
    const url = new URL('/mcp', GetApiBase() || window.location.origin);
    url.searchParams.set('token', secret);
    url.searchParams.set('tz', Intl.DateTimeFormat().resolvedOptions().timeZone);
    return url.toString();
};

// A field showing a value to copy, with its own copy button.
function CopyField({label, value, copyLabel}: {label: string; value: string; copyLabel: string}) {
    return (
        <div className="flex flex-col gap-1">
            <label className="flex flex-col gap-1">
                {label}
                <input className="w-full font-mono" readOnly value={value} onFocus={(e) => e.currentTarget.select()} />
            </label>
            <button className="self-end" onClick={() => void CopyText(value)}>
                {copyLabel}
            </button>
        </div>
    );
}

// A token just made, shown once so it can be copied: as an MCP URL for an AI app, or on its own.
function NewSecret({secret, onDone}: {secret: string; onDone: () => void}) {
    return (
        <div className="surface-1 surface-border border-c-success flex flex-col gap-3">
            <CopyField label={t.tokens_mcp_url_label} value={mcpURL(secret)} copyLabel={t.tokens_copy_url} />
            <CopyField label={t.tokens_secret_label} value={secret} copyLabel={t.tokens_copy} />
            <small>{t.tokens_copy_now}</small>
            <button className="btn-success self-end" onClick={onDone}>
                {t.common_done}
            </button>
        </div>
    );
}

export function AccessTokens() {
    const [tokens, setTokens] = useState<TblUserAccessToken[] | null>(null);
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    // The dialog: closed, a new token, or the token being edited.
    const [editing, setEditing] = useState<TblUserAccessToken | 'new' | null>(null);
    const [secret, setSecret] = useState<string | null>(null);

    useEffect(() => {
        ApiGetAccessTokens()
            .then(setTokens)
            .catch((e: Error) => setErrorMsg(e));
    }, []);

    const revoke = (token: TblUserAccessToken) => {
        ApiDeleteAccessToken(token.id)
            .then(() => setTokens((prev) => prev?.filter((x) => x.id !== token.id) ?? null))
            .catch((e: Error) => setErrorMsg(e));
    };

    return (
        <>
            <div className="flex justify-evenly mb-4">
                <button onClick={() => setEditing('new')}>{t.tokens_new}</button>
            </div>
            {editing !== null && (
                <TokenDialog
                    token={editing === 'new' ? null : editing}
                    onCreated={(tok, sec) => {
                        setTokens((prev) => [tok, ...(prev ?? [])]);
                        setSecret(sec);
                        setEditing(null);
                    }}
                    onUpdated={(tok) => {
                        setTokens((prev) => prev?.map((x) => (x.id === tok.id ? tok : x)) ?? null);
                        setEditing(null);
                    }}
                    onClose={() => setEditing(null)}
                />
            )}
            <ErrorDiv errorMsg={errorMsg} />
            <div className="flex flex-col gap-4">
                {secret !== null && <NewSecret secret={secret} onDone={() => setSecret(null)} />}
                {tokens !== null && tokens.length === 0 && <p>{t.tokens_none}</p>}
                {tokens?.map((tok) => (
                    <TokenRow key={tok.id} token={tok} onEdit={setEditing} onRevoke={revoke} />
                ))}
            </div>
        </>
    );
}
