import {BaseState} from '../../state/basestate';
import {RefreshOnUnauthorized} from '../../utils/error';
import {useState} from 'preact/hooks';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {UserBodyLog} from '../../api/types';
import {AddBodyPanel} from './add_bodylog_panel';
import {ApiDeleteUserBodyLog, ApiError, ApiNewUserBodyLog, ApiUpdateUserBodyLog} from '../../api/api';
import {BodyLogPanel} from './bodylog_panel';
import {LoadMore, useListPaging} from '../../components/load_more';
import {messages as t} from '@i18n';

const EMPTY_LOG: UserBodyLog = {
    bodylog: {
        id: 0,
        user_id: 0,
        created: 0,
        user_time: 0,
    },
    metrics: [],
};

export function BodyPage(state: BaseState) {
    const [showNewEventPanel, setShowNewEventPanel] = useState<boolean>(false);
    const [editLog, setEditLog] = useState<UserBodyLog | null>(null);
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const paging = useListPaging({total: state.bodylogs.length});

    const [tmpLog, setTmpLog] = useState<UserBodyLog>(EMPTY_LOG);

    const handleErr = (e: unknown) => {
        if (e instanceof ApiError) {
            setErrorMsg(e);
            if (e.isUnauthorizedError()) {
                state.doRefresh();
            }
        } else if (e instanceof Error) {
            setErrorMsg(e);
        } else {
            setErrorMsg(t.error_unknown(e));
        }
    };

    // addBodyLog and updateBodyLog reject with the API error so the panel can show it.
    const addBodyLog = (bodylog: UserBodyLog): Promise<void> => {
        return ApiNewUserBodyLog(bodylog)
            .then((log: UserBodyLog) => {
                state.setBodyLogs((e) => [log, ...(e === null ? [] : e)]);

                setTmpLog(EMPTY_LOG);
                setShowNewEventPanel(false);
                setErrorMsg(null);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const updateBodyLog = (bodylog: UserBodyLog): Promise<void> => {
        return ApiUpdateUserBodyLog(bodylog)
            .then((updated: UserBodyLog) => {
                state.setBodyLogs((e) => e.map((x) => (x.bodylog.id === updated.bodylog.id ? updated : x)));
                setEditLog(null);
                setErrorMsg(null);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const copyBodyLog = (bodylog: UserBodyLog) => {
        setTmpLog(bodylog);
        setShowNewEventPanel(true);
    };

    const deleteBodyLog = (bodylog: UserBodyLog) => {
        if (confirm(t.bodylog_delete_confirm)) {
            ApiDeleteUserBodyLog(bodylog.bodylog)
                .then(() => {
                    state.setBodyLogs((e) => e.filter((x) => x.bodylog.id !== bodylog.bodylog.id));
                    setErrorMsg(null);
                })
                .catch(handleErr);
        }
    };

    return (
        <>
            <div className="w-full flex flex-wrap justify-evenly gap-2 my-4">
                <button onClick={() => setShowNewEventPanel(true)}>{t.bodylog_new}</button>
            </div>

            <ErrorDiv errorMsg={errorMsg} />

            {showNewEventPanel && (
                <AddBodyPanel
                    title={t.bodylog_new}
                    saveButtonTitle={t.common_create}
                    bodylog={tmpLog}
                    bodyMetrics={state.bodyMetrics}
                    onCreate={addBodyLog}
                    onCancel={() => setShowNewEventPanel(false)}
                />
            )}

            {editLog !== null && (
                <AddBodyPanel
                    key={editLog.bodylog.id}
                    title={t.bodylog_edit_title}
                    saveButtonTitle={t.common_save}
                    preserveTime={true}
                    bodylog={editLog}
                    bodyMetrics={state.bodyMetrics}
                    onCreate={updateBodyLog}
                    onCancel={() => setEditLog(null)}
                />
            )}

            {state.bodylogs.length === 0 ? (
                <div className="text-center py-32">
                    <h3>{t.bodylog_empty_title}</h3>
                    <small>{t.bodylog_empty_hint}</small>
                </div>
            ) : (
                <div ref={paging.listRef} className="flex flex-col gap-4">
                    {state.bodylogs.slice(0, paging.shown).map((log: UserBodyLog) => (
                        <BodyLogPanel
                            key={log.bodylog.id}
                            bodyLog={log}
                            bodyMetrics={state.bodyMetrics}
                            onCopy={copyBodyLog}
                            onEdit={(l) => setEditLog(l)}
                            onDelete={deleteBodyLog}
                        />
                    ))}
                </div>
            )}

            <LoadMore paging={paging} itemsName={t.bodylog_items} />
        </>
    );
}
