import {useId, useState} from 'preact/hooks';
import {EditorDialog} from '../../components/editor_dialog';
import {ActivityWithTag, ReminderActivityMode, ReminderAlarmMode} from '../../api/types';
import {NumberInput} from '../../components/number_input';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {FieldError} from '../../components/field_error';
import {ApiError} from '../../api/api';
import {TimeInput} from '../../components/time_input';
import {PlayReminderSound, SOUND_OPTIONS} from '../../utils/sound';
import {
    AllDayEveryDayWindows,
    DAY_NAMES,
    FormatCronSchedule,
    MinutesToDate,
    ParseCronSchedule,
    ScheduleWindow,
} from './schedule_window';

type NewReminder = {
    enabled: boolean;
    intervalMinutes: number;
    activityIDs: number[];
    cron: string;
    activityMode: ReminderActivityMode;
    sound: string;
    name: string;
    alarmMode: ReminderAlarmMode;
};

type AddReminderPanelProps = {
    activities: ActivityWithTag[];
    // Whether time entry should show 12-hour (with AM/PM) or 24-hour time, matching
    // the user's time_format preference - same as TimeInput usage elsewhere (e.g.
    // timepage/timer_panel.tsx).
    hour12: boolean;
    title?: string;
    submitLabel?: string;
    initial?: NewReminder;
    // Saves the reminder; rejects with an ApiError when the server refuses it.
    onCreate: (reminder: NewReminder) => Promise<void>;
    onCancel: () => void;
};

let nextRowKey = 0;

export function AddReminderPanel({
    activities,
    hour12,
    title = 'New Reminder',
    submitLabel = 'Create Reminder',
    initial,
    onCreate,
    onCancel,
}: AddReminderPanelProps) {
    const soundId = useId();
    const [enabled, setEnabled] = useState<boolean>(initial?.enabled ?? true);
    const [intervalMinutes, setIntervalMinutes] = useState<number>(initial?.intervalMinutes ?? 45);
    const [activityIDs, setActivityIDs] = useState<number[]>(initial?.activityIDs ?? []);
    const [activityMode, setActivityMode] = useState<ReminderActivityMode>(initial?.activityMode ?? 'random');
    const [sound, setSound] = useState<string>(initial?.sound ?? 'chime');
    const [name, setName] = useState<string>(initial?.name ?? '');
    const [alarmMode, setAlarmMode] = useState<ReminderAlarmMode>(initial?.alarmMode ?? 'reminder');
    const [windows, setWindows] = useState<Array<ScheduleWindow & {key: number}>>(() =>
        ParseCronSchedule(initial?.cron ?? '').map((w) => ({...w, key: nextRowKey++}))
    );
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    // Server field errors keyed by field ("name", "interval_minutes"); create and update nest them differently.
    const [fieldErrors, setFieldErrors] = useState<Map<string, string>>(new Map());
    const [saving, setSaving] = useState<boolean>(false);
    const baseId = useId();
    const nameId = `${baseId}-name`;
    const intervalId = `${baseId}-interval`;

    const clearFieldError = (field: string) => {
        setFieldErrors((prev) => {
            if (!prev.has(field)) {
                return prev;
            }
            const next = new Map(prev);
            next.delete(field);
            return next;
        });
    };

    const toggleActivity = (id: number) => {
        setActivityIDs((old) => (old.includes(id) ? old.filter((x) => x !== id) : [...old, id]));
    };

    const addWindow = () => {
        setWindows((old) => [...old, {key: nextRowKey++, dayOfWeek: 1, startMinute: 9 * 60, endMinute: 17 * 60}]);
    };

    const removeWindow = (key: number) => {
        setWindows((old) => old.filter((w) => w.key !== key));
    };

    const updateWindow = (key: number, changes: Partial<ScheduleWindow>) => {
        setWindows((old) => old.map((w) => (w.key === key ? {...w, ...changes} : w)));
    };

    const setAllDayEveryDay = () => {
        setWindows(AllDayEveryDayWindows().map((w) => ({...w, key: nextRowKey++})));
    };

    const onSaveClick = () => {
        if (saving) {
            return;
        }
        setErrorMsg(null);
        setFieldErrors(new Map());

        // Checked here, not on the server: the server cannot require a name on update because
        // reminders made before names existed have an empty one, and the windows only exist in this
        // form (they become the cron string).
        if (name.trim() === '') {
            setFieldErrors(new Map([['name', 'Enter a name for the reminder.']]));
            document.getElementById(nameId)?.focus();
            return;
        }

        if (windows.length === 0) {
            setErrorMsg('Add at least one active window - a reminder never fires without one');
            return;
        }

        for (const w of windows) {
            if (w.endMinute < w.startMinute) {
                setErrorMsg("A window's end time cannot be before its start time");
                return;
            }
        }

        setSaving(true);
        onCreate({
            enabled,
            intervalMinutes,
            activityIDs,
            cron: FormatCronSchedule(windows),
            activityMode,
            sound,
            name: name.trim(),
            alarmMode,
        })
            .catch((e: unknown) => {
                if (!(e instanceof ApiError)) {
                    setErrorMsg(e instanceof Error ? e : String(e));
                    return;
                }
                const errs = new Map<string, string>();
                for (const [pointer, detail] of e.fieldErrors()) {
                    errs.set(pointer.replace(/^#\/(reminder\/)?/, ''), detail);
                }
                setFieldErrors(errs);
                setErrorMsg(e);
                if (errs.has('name')) {
                    document.getElementById(nameId)?.focus();
                } else if (errs.has('interval_minutes')) {
                    document.getElementById(intervalId)?.focus();
                }
            })
            .finally(() => setSaving(false));
    };

    return (
        <EditorDialog title={title} saveLabel={submitLabel} saving={saving} onSave={onSaveClick} onClose={onCancel}>
            <div className="flex flex-col gap-2">
                <label className="flex flex-col gap-1">
                    Name
                    <input
                        id={nameId}
                        type="text"
                        placeholder="Time to move"
                        value={name}
                        required
                        aria-invalid={fieldErrors.has('name') || undefined}
                        aria-describedby={fieldErrors.has('name') ? `${nameId}-error` : undefined}
                        onInput={(e) => {
                            setName(e.currentTarget.value);
                            clearFieldError('name');
                        }}
                    />
                </label>
                <FieldError id={`${nameId}-error`} message={fieldErrors.get('name')} />

                <label className="flex items-center gap-2">
                    <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.currentTarget.checked)} />
                    <span>Enabled</span>
                </label>

                <NumberInput
                    className="w-full"
                    innerClassName="w-full"
                    label={'Interval (min)'}
                    min={1}
                    value={intervalMinutes}
                    id={intervalId}
                    invalid={fieldErrors.has('interval_minutes')}
                    errorId={`${intervalId}-error`}
                    onValueChange={(v) => {
                        setIntervalMinutes(v);
                        clearFieldError('interval_minutes');
                    }}
                />
                <FieldError id={`${intervalId}-error`} message={fieldErrors.get('interval_minutes')} />

                <div className="surface-2 flex flex-col gap-2">
                    <div className="flex items-center justify-between">
                        <h3>Active windows</h3>
                        <div className="flex gap-2">
                            <button onClick={setAllDayEveryDay}>Every day, all day</button>
                            <button onClick={addWindow}>Add window</button>
                        </div>
                    </div>
                    <small>This reminder can only fire during these day/time windows. At least one is required.</small>

                    {windows.length === 0 ? (
                        <p>No windows added yet.</p>
                    ) : (
                        <div className="flex flex-col gap-2">
                            {windows.map((w, windowIdx) => (
                                <div key={w.key} className="flex flex-col sm:flex-row sm:items-center gap-2 surface-3">
                                    <div className="flex items-center gap-2">
                                        <select
                                            className="flex-1 sm:flex-none"
                                            aria-label={`Window ${windowIdx + 1} day`}
                                            value={w.dayOfWeek}
                                            onChange={(e) =>
                                                updateWindow(w.key, {dayOfWeek: parseInt(e.currentTarget.value, 10)})
                                            }
                                        >
                                            {DAY_NAMES.map((dayName, i) => (
                                                <option key={i} value={i}>
                                                    {dayName}
                                                </option>
                                            ))}
                                        </select>
                                        <button
                                            className="btn-outlined-error sm:hidden"
                                            aria-label={`Remove window ${windowIdx + 1}`}
                                            onClick={() => removeWindow(w.key)}
                                        >
                                            Remove
                                        </button>
                                    </div>
                                    <div className="flex items-center gap-2 flex-wrap">
                                        <TimeInput
                                            label="Start"
                                            value={MinutesToDate(w.startMinute)}
                                            onChange={(d) =>
                                                updateWindow(w.key, {startMinute: d.getHours() * 60 + d.getMinutes()})
                                            }
                                            hour12={hour12}
                                        />
                                        <span>to</span>
                                        <TimeInput
                                            label="End"
                                            value={MinutesToDate(w.endMinute)}
                                            onChange={(d) => updateWindow(w.key, {endMinute: d.getHours() * 60 + d.getMinutes()})}
                                            hour12={hour12}
                                        />
                                        <button
                                            className="btn-outlined-error hidden sm:inline-block"
                                            aria-label={`Remove window ${windowIdx + 1}`}
                                            onClick={() => removeWindow(w.key)}
                                        >
                                            Remove
                                        </button>
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </div>

                <div className="surface-2 flex flex-col gap-2">
                    <h3>Break activities (optional)</h3>
                    <small>
                        When this reminder fires, it will suggest activities from this list. Leave empty for a plain reminder with
                        no logging.
                    </small>
                    {activities.length === 0 ? (
                        <p>No break activities have been created yet.</p>
                    ) : (
                        <div className="flex flex-col gap-1">
                            {activities.map(({activity}) => (
                                <label key={activity.id} className="flex items-center gap-2">
                                    <input
                                        type="checkbox"
                                        checked={activityIDs.includes(activity.id)}
                                        onChange={() => toggleActivity(activity.id)}
                                    />
                                    <span className="min-w-0 word-break-word">{activity.name}</span>
                                </label>
                            ))}
                        </div>
                    )}
                </div>

                <div>
                    <label className="flex flex-col gap-1">
                        Notification type
                        <select value={alarmMode} onChange={(e) => setAlarmMode(e.currentTarget.value as ReminderAlarmMode)}>
                            <option value="reminder">Reminder (normal notification)</option>
                            <option value="alarm">Alarm (rings full-screen, even if the app is closed)</option>
                        </select>
                    </label>
                </div>

                <div>
                    <label className="flex flex-col gap-1">
                        When multiple activities are selected
                        <select
                            value={activityMode}
                            onChange={(e) => setActivityMode(e.currentTarget.value as ReminderActivityMode)}
                        >
                            <option value="random">Pick one at random</option>
                            <option value="all">Show all</option>
                        </select>
                    </label>
                </div>

                <div className="flex flex-col gap-1">
                    <label htmlFor={soundId}>Sound</label>
                    <div className="flex flex-row gap-1">
                        <select id={soundId} value={sound} onChange={(e) => setSound(e.currentTarget.value)}>
                            {SOUND_OPTIONS.map((opt) => (
                                <option key={opt.value} value={opt.value}>
                                    {opt.label}
                                </option>
                            ))}
                        </select>
                        <button aria-label="Play sound" onClick={() => PlayReminderSound(sound)}>
                            Play
                        </button>
                    </div>
                </div>
            </div>

            <ErrorDiv errorMsg={errorMsg} />
        </EditorDialog>
    );
}
