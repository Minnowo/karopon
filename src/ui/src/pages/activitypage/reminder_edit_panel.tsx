import {useState} from 'preact/hooks';
import {ActivityWithTag, ReminderActivityMode, ReminderAlarmMode, ReminderWithActivities} from '../../api/types';
import {DropdownButton} from '../../components/drop_down_button';
import {AddReminderPanel} from './add_reminder_panel';
import {FormatDuration} from '../../utils/time';
import {DAY_NAMES, MinutesToTimeInputValue, ParseCronSchedule} from './schedule_window';

type ReminderEditPanelProps = {
    activities: ActivityWithTag[];
    hour12: boolean;
    reminderWithActivities: ReminderWithActivities;
    updateReminder: (
        reminderID: number,
        enabled: boolean,
        intervalMinutes: number,
        cron: string,
        activityIDs: number[],
        activityIDsChanged: boolean,
        activityMode: ReminderActivityMode,
        sound: string,
        name: string,
        alarmMode: ReminderAlarmMode
    ) => Promise<void>;
    deleteReminder: (reminderWithActivities: ReminderWithActivities) => void;
};

const FormatScheduleSummary = (cron: string): string => {
    const windows = ParseCronSchedule(cron);

    if (windows.length === 0) {
        return 'No active windows - this reminder will never fire';
    }

    return windows
        .slice()
        .sort((a, b) => a.dayOfWeek - b.dayOfWeek || a.startMinute - b.startMinute)
        .map((w) => `${DAY_NAMES[w.dayOfWeek]} ${MinutesToTimeInputValue(w.startMinute)}-${MinutesToTimeInputValue(w.endMinute)}`)
        .join(', ');
};

export function ReminderEditPanel({
    activities,
    hour12,
    reminderWithActivities,
    updateReminder,
    deleteReminder,
}: ReminderEditPanelProps) {
    const [showEdit, setShowEdit] = useState(false);
    // Computed once on page load, not ticked, per the "no need for this to tick" requirement.
    const [now] = useState(() => Date.now());
    const {reminder, activities: linkedActivities} = reminderWithActivities;

    const initialActivityIDs = linkedActivities.map((a) => a.activity.id);
    const dueAt = reminder.last_activity_at + reminder.interval_minutes * 60000;
    const msUntilDue = dueAt - now;

    return (
        <>
            <div className="w-full surface-1 flex items-center gap-2">
                <div className="flex-1 min-w-0 flex flex-col gap-1">
                    <div className="flex items-center gap-2 flex-wrap">
                        <h2 className="min-w-0 word-break-word">
                            {reminder.name ? reminder.name : `Every ${reminder.interval_minutes} min`}
                        </h2>
                        <small className={reminder.enabled ? 'text-c-success' : 'text-c-error'}>
                            {reminder.enabled ? 'Enabled' : 'Disabled'}
                        </small>
                    </div>

                    <div className="grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-2 gap-y-0.5">
                        {reminder.name && (
                            <>
                                <small>Interval</small>
                                <span>Every {reminder.interval_minutes} min</span>
                            </>
                        )}
                        {reminder.enabled && (
                            <>
                                <small>Next</small>
                                <span>{msUntilDue <= 0 ? 'Due now' : `In ${FormatDuration(msUntilDue)}`}</span>
                            </>
                        )}
                        <small>Active</small>
                        <span>{FormatScheduleSummary(reminder.cron)}</span>
                        <small>Activities</small>
                        <span className="word-break-word">
                            {linkedActivities.length === 0
                                ? 'Plain reminder, no activities'
                                : linkedActivities.map((a) => a.activity.name).join(', ')}
                        </span>
                    </div>
                </div>
                <DropdownButton
                    ariaLabel={`Actions for ${reminder.name ? reminder.name : `reminder every ${reminder.interval_minutes} min`}`}
                    actions={[
                        {label: 'Edit', onClick: () => setShowEdit(true)},
                        {label: 'Delete', dangerous: true, onClick: () => deleteReminder(reminderWithActivities)},
                    ]}
                />
            </div>
            {showEdit && (
                <AddReminderPanel
                    activities={activities}
                    hour12={hour12}
                    title="Edit Reminder"
                    submitLabel="Save"
                    initial={{
                        enabled: reminder.enabled,
                        intervalMinutes: reminder.interval_minutes,
                        activityIDs: initialActivityIDs,
                        cron: reminder.cron,
                        activityMode: reminder.activity_mode,
                        sound: reminder.sound,
                        name: reminder.name,
                        alarmMode: reminder.alarm_mode,
                    }}
                    onCreate={({enabled, intervalMinutes, activityIDs, cron, activityMode, sound, name, alarmMode}) => {
                        const sortedInitial = [...initialActivityIDs].sort();
                        const sortedNew = [...activityIDs].sort();
                        const activityIDsChanged = JSON.stringify(sortedInitial) !== JSON.stringify(sortedNew);

                        return updateReminder(
                            reminder.id,
                            enabled,
                            intervalMinutes,
                            cron,
                            activityIDs,
                            activityIDsChanged,
                            activityMode,
                            sound,
                            name,
                            alarmMode
                        ).then(() => setShowEdit(false));
                    }}
                    onCancel={() => setShowEdit(false)}
                />
            )}
        </>
    );
}
