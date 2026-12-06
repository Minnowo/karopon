import {useEffect, useId, useRef, useState} from 'preact/hooks';
import {BaseState} from '../state/basestate';
import {DoRender} from '../hooks/doRender';
import {TblUpdateUser, TblUser, UserTimeFormat} from '../api/types';
import {NumberInput} from '../components/number_input';
import {CalorieFormula} from '../utils/calories';
import {ApiError, ApiUpdateUser} from '../api/api';
import {ErrorDiv, ErrorDivMsg} from '../components/error_div';
import {FieldError} from '../components/field_error';
import {RefreshOnUnauthorized} from '../utils/error';
import {ParseMiscSettings, SetMiscSetting} from '../utils/misc_settings';
import {messages as t} from '@i18n';
import {LanguageName, LANGUAGES} from '../i18n/languages';

// The settings numbers the server checks (api_user_settings_validate.go), in page order.
const SETTINGS_NUMBERS = [
    'target_blood_sugar',
    'insulin_sensitivity_factor',
    'event_log_trailing_rows',
    'event_history_fetch_limit',
    'timespan_history_fetch_limit',
    'session_expire_time_seconds',
    'day_time_offset_seconds',
] as const;
type SettingsNumber = (typeof SETTINGS_NUMBERS)[number];

const LEAVE_UNSAVED = 'Leave without saving your settings changes?';

// The settings are always editable. Once a value differs from the saved one, a
// bar with Discard and Save stays in view above the bottom nav. The
// password has its own section and button, so it is never saved by accident
// along with other changes (or the other way round).
export function SettingsPage(state: BaseState) {
    const [newPassword, setNewPassword] = useState<string>('');
    const [confirmPassword, setConfirmPassword] = useState<string>('');
    const userRef = useRef({...state.user});

    const usernameId = useId();
    const newPasswordId = useId();
    const confirmPasswordId = useId();
    const themeId = useId();
    const languageId = useId();
    const calorieMethodId = useId();
    const customCssId = useId();
    const lockTimersId = useId();
    // One id per settings number, keyed by its JSON name.
    const numberIdBase = useId();
    const numberId = (field: string) => `${numberIdBase}-${field}`;

    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [fieldErrors, setFieldErrors] = useState<Map<string, string>>(new Map());
    const [saving, setSaving] = useState<boolean>(false);

    const [passwordErrorMsg, setPasswordErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [passwordSaving, setPasswordSaving] = useState<boolean>(false);
    const [passwordChanged, setPasswordChanged] = useState<boolean>(false);

    // Field ids by the server's JSON Pointer, in page order.
    const fieldIds = new Map<string, string>([
        ['#/user/name', usernameId],
        ...SETTINGS_NUMBERS.map((field): [string, string] => [`#/user/${field}`, numberId(field)]),
        ['#/user/custom_css', customCssId],
    ]);
    const passwordFieldIds = new Map<string, string>([
        ['#/new_password', newPasswordId],
        // Not a server field: the confirm password match is checked in this page.
        ['confirm_password', confirmPasswordId],
    ]);
    const idFor = (pointer: string) => fieldIds.get(pointer) ?? passwordFieldIds.get(pointer);

    // invalidProps returns the aria attributes for the field at pointer.
    const invalidProps = (pointer: string) => ({
        'aria-invalid': fieldErrors.has(pointer) || undefined,
        'aria-describedby': fieldErrors.has(pointer) ? `${idFor(pointer)}-error` : undefined,
    });

    // numberProps gives a settings number its id and its server error state.
    const numberProps = (field: SettingsNumber) => ({
        id: numberId(field),
        invalid: fieldErrors.has(`#/user/${field}`),
        errorId: `${numberId(field)}-error`,
    });

    // errorFor renders the server's message for the field at pointer.
    const errorFor = (pointer: string) => <FieldError id={`${idFor(pointer)}-error`} message={fieldErrors.get(pointer)} />;

    const clearFieldError = (pointer: string) => {
        setFieldErrors((prev) => {
            if (!prev.has(pointer)) {
                return prev;
            }
            const next = new Map(prev);
            next.delete(pointer);
            return next;
        });
    };
    const render = DoRender();
    // Set once the settings are saved and the page is reloading for a new language.
    const reloading = useRef<boolean>(false);

    useEffect(() => {
        userRef.current = {...state.user};
    }, [state.user]);

    // Every TblUser field is a plain value, so comparing them finds any edit.
    let dirty = false;
    for (const key of Object.keys(state.user) as Array<keyof TblUser>) {
        if (userRef.current[key] !== state.user[key]) {
            dirty = true;
            break;
        }
    }

    // With unsaved changes, ask before following an in-app link or leaving the
    // page. The page's own state is gone once another page replaces it.
    useEffect(() => {
        if (!dirty) {
            return;
        }
        const onClick = (e: MouseEvent) => {
            if (!(e.target instanceof Element)) {
                return;
            }
            const link = e.target.closest('a[href^="#"]');
            if (link === null) {
                return;
            }
            const href = link.getAttribute('href');
            if (href === '#settings' || href === '#main-content') {
                return;
            }
            if (!confirm(LEAVE_UNSAVED)) {
                e.preventDefault();
                e.stopPropagation();
            }
        };
        const onBeforeUnload = (e: BeforeUnloadEvent) => {
            if (reloading.current) {
                return;
            }
            e.preventDefault();
        };
        document.addEventListener('click', onClick, true);
        window.addEventListener('beforeunload', onBeforeUnload);
        return () => {
            document.removeEventListener('click', onClick, true);
            window.removeEventListener('beforeunload', onBeforeUnload);
        };
    }, [dirty]);

    function update<K extends keyof TblUser>(key: K, value: TblUser[K]) {
        userRef.current[key] = value;
        render();
    }

    // updateNumber sets a settings number and drops the error it had.
    const updateNumber = (field: SettingsNumber, value: number) => {
        update(field, value);
        clearFieldError(`#/user/${field}`);
    };

    const numberField = (
        field: SettingsNumber,
        title: string,
        unit: string,
        value: number,
        onValueChange: (value: number) => void
    ) => (
        <div className="flex flex-col gap-1">
            <label htmlFor={numberId(field)}>{title}</label>
            <NumberInput
                {...numberProps(field)}
                className="w-full input-like"
                innerClassName="w-full text-left"
                label={unit}
                labelOnLeftSide={false}
                ariaLabel={title}
                value={value}
                onValueChange={onValueChange}
            />
            {errorFor(`#/user/${field}`)}
        </div>
    );

    // showApiError shows err and focuses the first field it names.
    const showApiError = (err: unknown, ids: Map<string, string>, setMsg: (msg: ErrorDivMsg | null) => void) => {
        if (!(err instanceof ApiError)) {
            setMsg(err instanceof Error ? err : String(err));
            return;
        }
        const errs = err.fieldErrors();
        setFieldErrors(errs);
        setMsg(err);
        for (const [pointer, id] of ids) {
            if (errs.has(pointer)) {
                document.getElementById(id)?.focus();
                break;
            }
        }
    };

    function save() {
        if (saving) {
            return;
        }
        setErrorMsg(null);
        setFieldErrors(new Map());

        // An empty new_password leaves the password as it is.
        const uuser: TblUpdateUser = {user: userRef.current, new_password: ''};

        setSaving(true);
        ApiUpdateUser(uuser)
            .then((u: TblUser) => {
                // Each language is its own build, so a new language needs the page from the server.
                if (u.language !== state.user.language) {
                    reloading.current = true;
                    window.location.reload();
                    return;
                }
                state.setUser(u);
                setErrorMsg(null);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh))
            .catch((e: unknown) => showApiError(e, fieldIds, setErrorMsg))
            .finally(() => setSaving(false));
    }

    function discard() {
        userRef.current = {...state.user};
        setFieldErrors(new Map());
        setErrorMsg(null);
        render();
    }

    function changePassword() {
        if (passwordSaving) {
            return;
        }
        setPasswordErrorMsg(null);
        setPasswordChanged(false);
        setFieldErrors(new Map());

        if (newPassword === '') {
            setFieldErrors(new Map([['#/new_password', 'Type the new password.']]));
            document.getElementById(newPasswordId)?.focus();
            return;
        }
        // The confirm field never reaches the server, so the match is checked here.
        if (newPassword !== confirmPassword) {
            setFieldErrors(new Map([['confirm_password', 'This does not match the new password. Type it again.']]));
            document.getElementById(confirmPasswordId)?.focus();
            return;
        }

        // The saved settings, not the edits in progress: those go through the save bar.
        const uuser: TblUpdateUser = {user: state.user, new_password: newPassword};

        setPasswordSaving(true);
        ApiUpdateUser(uuser)
            .then(() => {
                setNewPassword('');
                setConfirmPassword('');
                setPasswordChanged(true);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh))
            .catch((e: unknown) => showApiError(e, passwordFieldIds, setPasswordErrorMsg))
            .finally(() => setPasswordSaving(false));
    }

    return (
        <div className="flex flex-col gap-4">
            <div className="flex flex-col gap-1">
                <label htmlFor={usernameId}>Username</label>
                <input
                    id={usernameId}
                    className="w-full"
                    type="text"
                    value={userRef.current.name}
                    {...invalidProps('#/user/name')}
                    onInput={(e) => {
                        update('name', (e.target as HTMLInputElement).value);
                        clearFieldError('#/user/name');
                    }}
                />
                {errorFor('#/user/name')}
            </div>

            {state.user.show_diabetes && (
                <>
                    {numberField(
                        'target_blood_sugar',
                        'Target Blood Sugar',
                        'mmol/L',
                        userRef.current.target_blood_sugar,
                        (value) => updateNumber('target_blood_sugar', value)
                    )}
                    {numberField(
                        'insulin_sensitivity_factor',
                        'Insulin Sensitivity Factor',
                        'mmol/L/U',
                        userRef.current.insulin_sensitivity_factor,
                        (value) => updateNumber('insulin_sensitivity_factor', value)
                    )}
                </>
            )}
            {numberField(
                'event_log_trailing_rows',
                'Event Log Trailing Rows',
                'rows',
                userRef.current.event_log_trailing_rows,
                (value) => updateNumber('event_log_trailing_rows', value)
            )}
            {numberField(
                'event_history_fetch_limit',
                'Event History Fetch Limit',
                'events',
                userRef.current.event_history_fetch_limit,
                (value) => updateNumber('event_history_fetch_limit', value)
            )}
            {numberField(
                'timespan_history_fetch_limit',
                'Timespan History Fetch Limit',
                'timespans',
                userRef.current.timespan_history_fetch_limit,
                (value) => updateNumber('timespan_history_fetch_limit', value)
            )}
            {numberField(
                'session_expire_time_seconds',
                'Session Expire Time',
                'hours',
                userRef.current.session_expire_time_seconds / (60 * 60),
                (value) => updateNumber('session_expire_time_seconds', Math.round(value * 60 * 60))
            )}
            {numberField(
                'day_time_offset_seconds',
                'Day Start Offset',
                'hours',
                userRef.current.day_time_offset_seconds / (60 * 60),
                (value) => updateNumber('day_time_offset_seconds', Math.round(value * 60 * 60))
            )}

            <div className="flex flex-col gap-1">
                <label htmlFor={lockTimersId}>Lock Timers After</label>
                <NumberInput
                    id={lockTimersId}
                    className="w-full input-like"
                    innerClassName="w-full text-left"
                    label="hours"
                    labelOnLeftSide={false}
                    ariaLabel="Lock Timers After"
                    min={0}
                    value={ParseMiscSettings(userRef.current.misc_settings).lock_timers_after_hours}
                    onValueChange={(value) =>
                        update(
                            'misc_settings',
                            SetMiscSetting(userRef.current.misc_settings, 'lock_timers_after_hours', Math.max(0, value))
                        )
                    }
                />
                <small>Stopped timers older than this show their tags read-only. 0 never locks them.</small>
            </div>

            <label className="flex items-center gap-2 cursor-pointer">
                <input
                    type="checkbox"
                    checked={userRef.current.show_diabetes}
                    onChange={(e) => update('show_diabetes', e.currentTarget.checked)}
                />
                <span>Show Diabetes Features</span>
            </label>

            <label className="flex items-center gap-2 cursor-pointer">
                <input
                    type="checkbox"
                    checked={userRef.current.time_format === UserTimeFormat.Hour24}
                    onChange={(e) =>
                        update('time_format', e.currentTarget.checked ? UserTimeFormat.Hour24 : UserTimeFormat.Hour12)
                    }
                />
                <span>Use 24 Hour Time</span>
            </label>

            <label className="flex items-center gap-2 cursor-pointer">
                <input
                    type="checkbox"
                    checked={userRef.current.fill_eventlog_from_last}
                    onChange={(e) => update('fill_eventlog_from_last', e.currentTarget.checked)}
                />
                <span>Fill Events From Last Instance</span>
            </label>

            <div className="flex flex-col gap-1">
                <label htmlFor={languageId}>{t.settings_language}</label>
                <select
                    id={languageId}
                    className="w-full"
                    value={userRef.current.language}
                    onInput={(e) => update('language', e.currentTarget.value)}
                >
                    <option value="">{t.settings_language_auto}</option>
                    {LANGUAGES.map((code) => (
                        <option key={code} value={code} lang={code}>
                            {LanguageName(code)}
                        </option>
                    ))}
                </select>
            </div>

            <div className="flex flex-col gap-1">
                <label htmlFor={themeId}>Color Theme</label>
                <select
                    id={themeId}
                    className="w-full"
                    value={userRef.current.theme}
                    onInput={(e) => update('theme', (e.target as HTMLSelectElement).value)}
                >
                    {['dark', 'light'].map((x) => (
                        <option key={x} value={x}>
                            {x}
                        </option>
                    ))}
                </select>
            </div>

            <div className="flex flex-col gap-1">
                <label htmlFor={calorieMethodId}>Caloric Calculation Method</label>
                <select
                    id={calorieMethodId}
                    className="w-full"
                    value={userRef.current.caloric_calc_method}
                    onInput={(e) => update('caloric_calc_method', (e.target as HTMLSelectElement).value)}
                >
                    {[CalorieFormula.Auto, CalorieFormula.Atwater, CalorieFormula.AtwaterNoFibre].map((x) => (
                        <option key={x} value={x}>
                            {x}
                        </option>
                    ))}
                </select>
            </div>

            <label className="flex flex-col gap-1">
                Custom CSS
                <textarea
                    id={customCssId}
                    className="font-mono"
                    rows={8}
                    value={userRef.current.custom_css}
                    placeholder="Applied to every page as-is (optional). Add ?nocss to the URL to turn it off."
                    {...invalidProps('#/user/custom_css')}
                    onInput={(e) => {
                        update('custom_css', e.currentTarget.value);
                        clearFieldError('#/user/custom_css');
                    }}
                />
            </label>
            {errorFor('#/user/custom_css')}

            <ErrorDiv errorMsg={errorMsg} />

            {/* Announces the bar: a live region inside it would be hidden along
                with it and never heard. */}
            <p role="status" className="sr-only">
                {dirty ? 'Unsaved changes' : ''}
            </p>
            {/* Stays in view above the bottom nav while there are unsaved changes. */}
            <div
                className={`sticky bottom-[calc(var(--nav-bar-height,0px)+0.5rem)] z-20 flex flex-wrap items-center gap-2 rounded-md bg-c-surface-container-3 p-3 shadow-md ${dirty || saving ? '' : 'hidden'}`}
            >
                <p className="grow whitespace-nowrap">Unsaved changes</p>
                {/* Kept together: when the bar is too narrow they move under the message as a pair. */}
                <div className="ml-auto flex gap-2 whitespace-nowrap">
                    <button type="button" onClick={discard} aria-disabled={saving || undefined}>
                        Discard
                    </button>
                    <button type="button" className="btn-success" onClick={save} aria-disabled={saving || undefined}>
                        {saving ? 'Saving...' : 'Save'}
                    </button>
                </div>
            </div>

            <section className="flex flex-col gap-4 mt-4" aria-labelledby={`${newPasswordId}-heading`}>
                <h2 id={`${newPasswordId}-heading`}>Change password</h2>
                <div className="flex flex-col gap-1">
                    <label htmlFor={newPasswordId}>New Password</label>
                    <input
                        id={newPasswordId}
                        className="w-full"
                        type="password"
                        autocomplete="new-password"
                        maxlength={72}
                        value={newPassword}
                        {...invalidProps('#/new_password')}
                        onInput={(e) => {
                            setNewPassword((e.target as HTMLInputElement).value);
                            setPasswordChanged(false);
                            clearFieldError('#/new_password');
                        }}
                    />
                    {errorFor('#/new_password')}
                </div>
                <div className="flex flex-col gap-1">
                    <label htmlFor={confirmPasswordId}>Confirm Password</label>
                    <input
                        id={confirmPasswordId}
                        className="w-full"
                        type="password"
                        autocomplete="new-password"
                        maxlength={72}
                        value={confirmPassword}
                        {...invalidProps('confirm_password')}
                        onInput={(e) => {
                            setConfirmPassword((e.target as HTMLInputElement).value);
                            setPasswordChanged(false);
                            clearFieldError('confirm_password');
                        }}
                    />
                    {errorFor('confirm_password')}
                </div>
                <ErrorDiv errorMsg={passwordErrorMsg} />
                <div className="flex flex-wrap items-center gap-2">
                    <p role="status" className="flex-1">
                        {passwordChanged ? 'Password changed.' : ''}
                    </p>
                    <button type="button" onClick={changePassword} aria-disabled={passwordSaving || undefined}>
                        {passwordSaving ? 'Changing...' : 'Change Password'}
                    </button>
                </div>
            </section>
        </div>
    );
}
