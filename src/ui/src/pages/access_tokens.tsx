// Personal access tokens: made, listed and revoked here, with a login. A token reaches only the
// areas of data it is given, each read or read and change.
import {useEffect, useId, useState} from 'preact/hooks';
import {TblUserAccessToken} from '../api/types';
import {ApiDeleteAccessToken, ApiError, ApiGetAccessTokens, ApiNewAccessToken, GetApiBase} from '../api/api';
import {ErrorDiv, ErrorDivMsg} from '../components/error_div';
import {FieldError} from '../components/field_error';
import {DropdownButton} from '../components/drop_down_button';
import {FormatSmartTimestamp} from '../utils/date_utils';
import {CopyText} from '../utils/clipboard';
import {EditorDialog} from '../components/editor_dialog';
import {messages as t} from '@i18n';

// Matches database.AccessAreas on the server, in the same order.
const AREAS = ['food', 'body', 'workout', 'time', 'goals'] as const;
type Area = (typeof AREAS)[number];
type Level = 'none' | 'read' | 'write';

const AREA_LABELS: Record<Area, string> = {
    food: t.tokens_area_food,
    body: t.tokens_area_body,
    workout: t.tokens_area_workout,
    time: t.tokens_area_time,
    goals: t.tokens_area_goals,
};

const LEVEL_LABELS: Record<Level, string> = {
    none: t.tokens_level_none,
    read: t.tokens_level_read,
    write: t.tokens_level_write,
};

// scopesText writes scopes like "food:read,workout:write" for people: "Food: Read, Workouts: ...".
const scopesText = (scopes: string): string =>
    scopes
        .split(',')
        .filter((x) => x !== '')
        .map((x) => {
            const [area, level] = x.split(':');
            return t.tokens_scope(AREA_LABELS[area as Area] ?? area, LEVEL_LABELS[level as Level] ?? level);
        })
        .join(', ');

// endOfDay is the last millisecond of a yyyy-mm-dd date in local time, or 0 for none.
const endOfDay = (date: string): number => {
    if (date === '') {
        return 0;
    }
    const [y, m, d] = date.split('-').map(Number);
    return new Date(y, m - 1, d, 23, 59, 59, 999).getTime();
};

function TokenRow({token, onRevoke}: {token: TblUserAccessToken; onRevoke: (token: TblUserAccessToken) => void}) {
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

// The dialog that makes a new token. onCreated gets the token and, once, its secret.
function NewTokenDialog({
    onCreated,
    onClose,
}: {
    onCreated: (token: TblUserAccessToken, secret: string) => void;
    onClose: () => void;
}) {
    const [name, setName] = useState('');
    const [levels, setLevels] = useState<Record<Area, Level>>({
        food: 'none',
        body: 'none',
        workout: 'none',
        time: 'none',
        goals: 'none',
    });
    const [expires, setExpires] = useState('');
    const [errors, setErrors] = useState<Map<string, string>>(new Map());
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [saving, setSaving] = useState(false);
    const id = useId();

    const create = () => {
        if (saving) {
            return;
        }
        const scopes = AREAS.filter((a) => levels[a] !== 'none')
            .map((a) => `${a}:${levels[a]}`)
            .join(',');
        setSaving(true);
        setErrors(new Map());
        setErrorMsg(null);
        ApiNewAccessToken(name.trim(), scopes, endOfDay(expires))
            .then((res) => onCreated(res.token, res.secret))
            .catch((e: unknown) => {
                if (e instanceof ApiError && e.fieldErrors().size > 0) {
                    setErrors(e.fieldErrors());
                } else {
                    setErrorMsg(e instanceof Error ? e : String(e));
                }
            })
            .finally(() => setSaving(false));
    };

    const fieldError = (pointer: string) => errors.get(pointer);

    return (
        <EditorDialog title={t.tokens_new} saveLabel={t.tokens_create} saving={saving} onSave={create} onClose={onClose}>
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
                    {AREAS.map((area) => (
                        <label key={area} className="flex flex-col gap-1">
                            {AREA_LABELS[area]}
                            <select
                                value={levels[area]}
                                aria-describedby={fieldError('#/scopes') !== undefined ? `${id}-scopes` : undefined}
                                onChange={(e) => {
                                    const level = e.currentTarget.value as Level;
                                    setLevels((l) => ({...l, [area]: level}));
                                }}
                            >
                                <option value="none">{t.tokens_level_none}</option>
                                <option value="read">{t.tokens_level_read}</option>
                                <option value="write">{t.tokens_level_write}</option>
                            </select>
                        </label>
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
    const [creating, setCreating] = useState(false);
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
                <button onClick={() => setCreating(true)}>{t.tokens_new}</button>
            </div>
            {creating && (
                <NewTokenDialog
                    onCreated={(tok, sec) => {
                        setTokens((prev) => [tok, ...(prev ?? [])]);
                        setSecret(sec);
                        setCreating(false);
                    }}
                    onClose={() => setCreating(false)}
                />
            )}
            <ErrorDiv errorMsg={errorMsg} />
            <div className="flex flex-col gap-4">
                {secret !== null && <NewSecret secret={secret} onDone={() => setSecret(null)} />}
                {tokens !== null && tokens.length === 0 && <p>{t.tokens_none}</p>}
                {tokens?.map((tok) => (
                    <TokenRow key={tok.id} token={tok} onRevoke={revoke} />
                ))}
            </div>
        </>
    );
}
