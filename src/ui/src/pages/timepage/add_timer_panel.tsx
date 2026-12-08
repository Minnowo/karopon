import {Dispatch, StateUpdater, useId, useLayoutEffect, useState} from 'preact/hooks';
import {messages as t} from '@i18n';
import {FormatDateForInput} from '../../utils/date_utils';
import {ChangeEvent} from 'preact/compat';
import {TaggedTimespan, TblUserTag} from '../../api/types';
import {TagInput} from '../../components/tag_input';
import {TagChip} from '../../components/tag_chip';
import {EditorDialog} from '../../components/editor_dialog';
import {HelpDetails} from '../../components/help_details';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {ApiError} from '../../api/api';
import {ErrorText, PageErrorMessage} from '../../utils/error';

type Props = {
    namespaces: string[];
    setNamespaces: Dispatch<StateUpdater<string[]>>;
    tagColors?: Map<string, string>;
    timer: TaggedTimespan;
    // Saves the timer; rejects with the API error so the dialog can show it.
    onCreate: (timer: TaggedTimespan) => Promise<void>;
    onCancel: () => void;
    showTimeEditing: boolean;
    saveButtonTitle: string;
};

export const AddTimerPanel = ({
    namespaces,
    setNamespaces,
    tagColors,
    timer,
    onCreate,
    onCancel,
    showTimeEditing,
    saveButtonTitle,
}: Props) => {
    const [startTime, setStartTime] = useState<Date>(new Date(timer.timespan.start_time));
    const [stopTime, setStopTime] = useState<Date>(new Date(timer.timespan.stop_time));
    const [note, setNote] = useState<string | null>(timer.timespan.note);
    const [tags, setTags] = useState<TblUserTag[]>([...timer.tags]);

    const tagsId = useId();
    const [saving, setSaving] = useState<boolean>(false);
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);

    useLayoutEffect(() => {
        setStartTime(new Date(timer.timespan.start_time));
        setStopTime(new Date(timer.timespan.stop_time));
        setNote(timer.timespan.note);
        setTags([...timer.tags]);
    }, [timer]);

    const doCreate = () => {
        const newTimer = {
            timespan: {
                id: 0,
                user_id: 0,
                created: 0,
                start_time: showTimeEditing ? startTime.getTime() : new Date().getTime(),
                stop_time: showTimeEditing ? stopTime.getTime() : 0,
                note,
            },
            tags,
        } as TaggedTimespan;

        if (saving) {
            return;
        }
        setSaving(true);
        setErrorMsg(null);
        onCreate(newTimer)
            // No field to mark for the times here, so field messages show as one alert.
            .catch((e: unknown) => setErrorMsg(e instanceof ApiError ? (PageErrorMessage(e) ?? e) : ErrorText(e)))
            .finally(() => setSaving(false));
    };

    return (
        <EditorDialog title={t.timer_new} saveLabel={saveButtonTitle} saving={saving} onSave={doCreate} onClose={onCancel}>
            <HelpDetails summary={t.timer_help}>
                <p>{t.timer_help_intro}</p>

                <section>
                    <h4>{t.timer_help_tags_title}</h4>
                    <p>{t.timer_help_tags_text(<code>{t.timer_help_tags_format}</code>)}</p>
                    {[
                        [t.timer_help_tags_example_simple, t.timer_help_tags_example_simple_tags] as const,
                        [t.timer_help_tags_example_book, t.timer_help_tags_example_book_tags] as const,
                        [t.timer_help_tags_example_language, t.timer_help_tags_example_language_tags] as const,
                    ].map(([text, exampleTags]) => (
                        <div key={text}>
                            <p>{text}</p>
                            <span className="w-full flex flex-row flex-wrap gap-2 my-2">
                                {exampleTags.map((tag) => {
                                    const i = tag.indexOf(':');
                                    return <TagChip key={tag} tag={{namespace: tag.slice(0, i), name: tag.slice(i + 1)}} />;
                                })}
                            </span>
                        </div>
                    ))}
                </section>

                <section>
                    <h4>{t.timer_help_note_title}</h4>
                    <p>{t.timer_help_note_text}</p>
                </section>
            </HelpDetails>

            {showTimeEditing && (
                <label className="flex flex-col gap-1">
                    {t.timer_start_time}
                    <input
                        type="datetime-local"
                        name="Event Date"
                        onChange={(e: ChangeEvent<HTMLInputElement>) => e.target && setStartTime(new Date(e.currentTarget.value))}
                        value={FormatDateForInput(startTime)}
                    />
                </label>
            )}
            {showTimeEditing && (
                <label className="flex flex-col gap-1">
                    {t.timer_stop_time}
                    <input
                        type="datetime-local"
                        name="Event Date"
                        onChange={(e: ChangeEvent<HTMLInputElement>) => e.target && setStopTime(new Date(e.currentTarget.value))}
                        value={FormatDateForInput(stopTime)}
                    />
                </label>
            )}

            <div className="flex flex-col gap-1">
                <label htmlFor={tagsId}>{t.timer_tags}</label>
                <TagInput
                    id={tagsId}
                    namespaces={namespaces}
                    setNamespaces={setNamespaces}
                    thisTags={tags}
                    onChange={setTags}
                    tagColors={tagColors}
                />
            </div>

            <label className="flex flex-col gap-1">
                {t.timer_note}
                <textarea
                    className="w-full"
                    rows={4}
                    value={note ?? ''}
                    placeholder={t.timer_note}
                    onInput={(e) => setNote(e.currentTarget.value)}
                />
            </label>

            <ErrorDiv errorMsg={errorMsg} />
        </EditorDialog>
    );
};
