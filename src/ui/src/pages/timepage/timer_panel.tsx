import {TaggedTimespan, TblUserTag, TblUserTimespan, UserTimeFormat} from '../../api/types';
import {DropdownButton} from '../../components/drop_down_button';
import {TagInput} from '../../components/tag_input';
import {TagChip} from '../../components/tag_chip';
import {FmtTagColor, TagToString} from '../../utils/tags';
import {TimeInput} from '../../components/time_input';
import {FormatTimerTimestamp} from '../../utils/date_utils';
import {FormatDuration} from '../../utils/time';
import {useTimeNow} from '../../hooks/useTimeNow';
import {EditorDialog} from '../../components/editor_dialog';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {ApiError} from '../../api/api';
import {ErrorText, PageErrorMessage} from '../../utils/error';
import {CopyText} from '../../utils/clipboard';
import {TimerText} from './timer_text';
import {messages as t} from '@i18n';

import {Dispatch, StateUpdater, useState} from 'preact/hooks';

const RunningDuration = ({startTime}: {startTime: number}) => {
    const now = useTimeNow();
    return <span className="wsnw">{FormatDuration(now - startTime)}</span>;
};

type TimerPanelProps = {
    timeformat: UserTimeFormat;
    namespaces: string[];
    setNamespaces: Dispatch<StateUpdater<string[]>>;
    tagColors?: Map<string, string>;
    timer: TaggedTimespan;
    // Shows the tags read-only, so an old timer's tags aren't changed by a stray click. The edit
    // dialog can still change them.
    locked: boolean;
    updateTimespan: (timer: TblUserTimespan) => void;
    updateTags: (timer: TaggedTimespan) => void;
    // Saves the tags from the edit dialog; rejects with the API error so the dialog can show it.
    saveTags: (timer: TaggedTimespan) => Promise<void>;
    stopTimer: (timer: TaggedTimespan) => void;
    continueTimer: (timer: TaggedTimespan) => void;
    // Saves an edit; rejects with the API error so the edit dialog can show it.
    saveTimespan: (timer: TblUserTimespan) => Promise<void>;
    deleteTimer: (timer: TaggedTimespan) => void;
};

export const TimerPanel = ({
    timeformat,
    namespaces,
    setNamespaces,
    tagColors,
    timer,
    locked,
    updateTimespan,
    updateTags,
    saveTags,
    continueTimer,
    stopTimer,
    deleteTimer,
    saveTimespan,
}: TimerPanelProps) => {
    const running = timer.timespan.stop_time === 0;
    const [tags, setTags] = useState<TblUserTag[]>([...timer.tags]);
    const [note, setNote] = useState<string | null>(timer.timespan.note);
    const [showNote, setShowNote] = useState<boolean>(timer.timespan.note !== null);

    const [showEdit, setShowEdit] = useState(false);
    const [editNote, setEditNote] = useState<string>('');
    const [editTags, setEditTags] = useState<TblUserTag[]>([]);
    const [saving, setSaving] = useState<boolean>(false);
    const [editError, setEditError] = useState<ErrorDivMsg | null>(null);
    const [editStart, setEditStart] = useState<Date>(new Date(timer.timespan.start_time));
    const [editStop, setEditStop] = useState<Date>(new Date(timer.timespan.stop_time || Date.now()));

    const openEdit = () => {
        setEditStart(new Date(timer.timespan.start_time));
        setEditStop(new Date(timer.timespan.stop_time || Date.now()));
        setEditNote(timer.timespan.note ?? '');
        setEditTags([...tags]);
        setEditError(null);
        setShowEdit(true);
    };

    const saveNote = () => {
        const n = note ? note.trim() : null;
        updateTimespan({
            ...timer.timespan,
            note: n === '' ? null : n,
        });
        setNote(n === '' ? null : n);
    };

    const saveEdit = () => {
        if (saving) {
            return;
        }
        const n = editNote.trim() === '' ? null : editNote.trim();
        const edited: TblUserTimespan = {
            ...timer.timespan,
            start_time: editStart.getTime(),
            stop_time: running ? 0 : editStop.getTime(),
            note: n,
        };
        const tagsChanged =
            editTags.length !== tags.length || editTags.some((tag, i) => TagToString(tag) !== TagToString(tags[i]));
        setSaving(true);
        setEditError(null);
        saveTimespan(edited)
            .then(() => {
                setNote(n);
                if (!tagsChanged) {
                    return Promise.resolve();
                }
                return saveTags({timespan: edited, tags: editTags}).then(() => setTags(editTags));
            })
            .then(() => setShowEdit(false))
            // The times have no field of their own to mark, so field messages show as one alert.
            .catch((e: unknown) => setEditError(e instanceof ApiError ? (PageErrorMessage(e) ?? e) : ErrorText(e)))
            .finally(() => setSaving(false));
    };

    return (
        <div className="flex flex-row items-start sm:items-center surface-1">
            <div className="flex flex-1 flex-col gap-2">
                <div className="flex flex-col gap-2 sm:flex-row">
                    {locked ? (
                        <div className="w-full flex flex-wrap items-center gap-1">
                            {tags.map((tag) => (
                                <TagChip key={TagToString(tag)} tag={tag} color={FmtTagColor(tagColors?.get(tag.namespace))} />
                            ))}
                        </div>
                    ) : (
                        <TagInput
                            namespaces={namespaces}
                            setNamespaces={setNamespaces}
                            tagColors={tagColors}
                            thisTags={tags}
                            onChange={(next: TblUserTag[]) => {
                                setTags(next);
                                updateTags({
                                    timespan: {...timer.timespan},
                                    tags: next,
                                });
                            }}
                        />
                    )}

                    <div className="flex flex-row sm:flex-col flex-wrap items-center font-mono justify-evenly">
                        <div className="wsnw">
                            <span>{FormatTimerTimestamp(timer.timespan.start_time)}</span>
                            <span className="text-faded mx-2">{'-'}</span>
                            {running ? (
                                <button onClick={() => stopTimer(timer)}>{t.timer_stop}</button>
                            ) : (
                                <span>{FormatTimerTimestamp(timer.timespan.stop_time)}</span>
                            )}
                        </div>
                        <div className="wsnw px-2">
                            {running ? (
                                <RunningDuration startTime={timer.timespan.start_time} />
                            ) : (
                                <span className="wsnw">
                                    {FormatDuration(timer.timespan.stop_time - timer.timespan.start_time)}
                                </span>
                            )}
                        </div>
                    </div>
                </div>

                {!showEdit && showNote && (
                    <textarea
                        className="w-full"
                        placeholder={t.timer_note}
                        aria-label={t.timer_note}
                        value={note ?? ''}
                        onInput={(e) => setNote(e.currentTarget.value)}
                    />
                )}
                {!showEdit && showNote && note !== timer.timespan.note && (
                    <div className="flex gap-2 justify-end">
                        <button onClick={() => setNote(timer.timespan.note)}>{t.common_cancel}</button>
                        <button className="btn-success" onClick={saveNote}>
                            {t.common_save}
                        </button>
                    </div>
                )}
            </div>
            {showEdit && (
                <EditorDialog
                    title={t.timer_edit_title}
                    saveLabel={t.common_save}
                    saving={saving}
                    onSave={saveEdit}
                    onClose={() => setShowEdit(false)}
                >
                    <TimeInput
                        label={t.timer_start}
                        value={editStart}
                        onChange={setEditStart}
                        showDate={true}
                        showSeconds={true}
                        hour12={timeformat === UserTimeFormat.Hour12}
                    />
                    {!running && (
                        <TimeInput
                            label={t.timer_stop}
                            value={editStop}
                            onChange={setEditStop}
                            showDate={true}
                            showSeconds={true}
                            hour12={timeformat === UserTimeFormat.Hour12}
                        />
                    )}
                    <TagInput
                        label={t.timer_tags}
                        namespaces={namespaces}
                        setNamespaces={setNamespaces}
                        tagColors={tagColors}
                        thisTags={editTags}
                        onChange={setEditTags}
                    />
                    <label className="flex flex-col gap-1">
                        {t.timer_note}
                        <textarea
                            className="w-full"
                            rows={4}
                            value={editNote}
                            onInput={(e) => setEditNote(e.currentTarget.value)}
                        />
                    </label>
                    <ErrorDiv errorMsg={editError} />
                </EditorDialog>
            )}
            <DropdownButton
                ariaLabel={t.timer_actions_for(FormatTimerTimestamp(timer.timespan.start_time))}
                actions={[
                    {
                        label: t.timer_continue,
                        onClick: () => continueTimer(timer),
                    },
                    {label: t.timer_toggle_note, onClick: () => setShowNote((x) => !x)},
                    {label: t.common_edit, onClick: openEdit},
                    {label: t.common_copy_as_text, onClick: () => void CopyText(TimerText(timer, Date.now()))},
                    {
                        label: t.common_delete,
                        dangerous: true,
                        onClick: () => deleteTimer(timer),
                    },
                ]}
            />
        </div>
    );
};
