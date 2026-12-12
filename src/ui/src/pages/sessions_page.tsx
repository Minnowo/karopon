import {useEffect, useId, useState} from 'preact/hooks';
import {ErrorText} from '../utils/error';
import {UserSession} from '../api/types';
import {ApiDeleteUserSession, ApiError, ApiGetUserSessions, ApiUpdateUserSession} from '../api/api';
import {ErrorDiv, ErrorDivMsg} from '../components/error_div';
import {FieldError} from '../components/field_error';
import {FormatSmartTimestamp} from '../utils/date_utils';
import {DropdownButton} from '../components/drop_down_button';
import {AccessTokens} from './access_tokens';
import {Tabs} from '../components/tabs';
import {messages as t} from '@i18n';

function SessionRow({
    session,
    onDelete,
    onUpdate,
}: {
    session: UserSession;
    onDelete: (session: UserSession) => void;
    // Renames the session; rejects with an ApiError when the server refuses it.
    onUpdate: (session: UserSession, name: string) => Promise<void>;
}) {
    const [editing, setEditing] = useState(false);
    const [editName, setEditName] = useState('');
    const [nameError, setNameError] = useState<string | undefined>(undefined);
    const [saving, setSaving] = useState<boolean>(false);
    const nameErrorId = `${useId()}-name-error`;

    const label = session.user_agent || t.sessions_unknown_device;

    const startEdit = () => {
        setEditName(session.user_agent || '');
        setEditing(true);
    };

    const cancelEdit = () => {
        setEditing(false);
        setNameError(undefined);
    };

    const saveEdit = () => {
        if (saving) {
            return;
        }
        setNameError(undefined);
        setSaving(true);
        onUpdate(session, editName.trim())
            .then(() => setEditing(false))
            .catch((e: unknown) => {
                if (e instanceof ApiError && e.fieldErrors().has('#/user_agent')) {
                    setNameError(e.fieldErrors().get('#/user_agent'));
                } else {
                    setNameError(ErrorText(e));
                }
            })
            .finally(() => setSaving(false));
    };

    return (
        <div className={`surface-1 flex flex-col gap-2 ${session.is_current ? 'surface-border border-c-success' : ''}`}>
            <div className="flex items-start justify-between gap-2">
                <h4 className="break-all">{label}</h4>
                {session.is_current && <small className="text-c-success wsnw">{t.sessions_current}</small>}
            </div>

            {editing ? (
                <div className="flex flex-col gap-2">
                    <input
                        className="w-full"
                        value={editName}
                        aria-label={t.sessions_name_label}
                        aria-invalid={nameError !== undefined || undefined}
                        aria-describedby={nameError !== undefined ? nameErrorId : undefined}
                        onInput={(e) => {
                            setEditName((e.target as HTMLInputElement).value);
                            setNameError(undefined);
                        }}
                        onKeyDown={(e) => {
                            if (e.key === 'Enter') {
                                saveEdit();
                            }
                            if (e.key === 'Escape') {
                                cancelEdit();
                            }
                        }}
                        autoFocus
                    />
                    <FieldError id={nameErrorId} message={nameError} />
                    <div className="flex justify-end gap-2">
                        <button onClick={cancelEdit}>{t.common_cancel}</button>
                        <button className="btn-success" aria-disabled={saving || undefined} onClick={saveEdit}>
                            {t.common_save}
                        </button>
                    </div>
                </div>
            ) : (
                <div className="flex flex-wrap justify-between items-end gap-2">
                    <div className="flex flex-col">
                        <small>{t.sessions_created(FormatSmartTimestamp(session.created))}</small>
                        <small>{t.sessions_expires(FormatSmartTimestamp(session.expires))}</small>
                    </div>
                    <DropdownButton
                        ariaLabel={t.sessions_actions_for(label)}
                        actions={[
                            {label: t.sessions_rename, onClick: startEdit},
                            {
                                label: t.sessions_revoke,
                                dangerous: true,
                                onClick: () => {
                                    if (confirm(t.sessions_revoke_confirm)) {
                                        onDelete(session);
                                    }
                                },
                            },
                        ]}
                    />
                </div>
            )}
        </div>
    );
}

export const SESSIONS_ROUTE = '#sessions';
export const SESSIONS_TOKENS_ROUTE = '#sessions/tokens';

const SESSIONS_TABS = [
    {href: SESSIONS_ROUTE, label: t.sessions_tab_sessions},
    {href: SESSIONS_TOKENS_ROUTE, label: t.tokens_title},
];

function SessionList() {
    const [sessions, setSessions] = useState<UserSession[] | null>(null);
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);

    useEffect(() => {
        ApiGetUserSessions()
            .then(setSessions)
            .catch((e: Error) => setErrorMsg(e));
    }, []);

    const handleDelete = (session: UserSession) => {
        ApiDeleteUserSession(session)
            .then(() => setSessions((prev) => prev?.filter((s) => s.token_id !== session.token_id) ?? null))
            .catch((e: Error) => setErrorMsg(e));
    };

    // handleUpdate rejects with the API error so the session row can show it on its name field.
    const handleUpdate = (session: UserSession, name: string): Promise<void> => {
        return ApiUpdateUserSession(session, name).then(() =>
            setSessions((prev) => prev?.map((s) => (s.token_id === session.token_id ? {...s, user_agent: name} : s)) ?? null)
        );
    };

    return (
        <div className="flex flex-col gap-4">
            <ErrorDiv errorMsg={errorMsg} />
            {sessions === null ? (
                <div>{t.sessions_none_reload}</div>
            ) : sessions.length === 0 ? (
                <div>{t.sessions_none}</div>
            ) : (
                <div className="flex flex-col gap-3">
                    {sessions.map((s) => (
                        <SessionRow key={s.token_id} session={s} onDelete={handleDelete} onUpdate={handleUpdate} />
                    ))}
                </div>
            )}
        </div>
    );
}

// SessionsPage shows the logged-in sessions and the access tokens, each on its own tab.
export function SessionsPage({route}: {route: string}) {
    const tab = route === SESSIONS_TOKENS_ROUTE ? SESSIONS_TOKENS_ROUTE : SESSIONS_ROUTE;

    return (
        <div className="pt-4">
            <Tabs label={t.nav_sessions} tabs={SESSIONS_TABS} selected={tab}>
                {tab === SESSIONS_ROUTE ? <SessionList /> : <AccessTokens />}
            </Tabs>
        </div>
    );
}
