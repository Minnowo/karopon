import {useEffect, useRef} from 'preact/hooks';
import {ReminderWithActivities} from '../../api/types';
import {ComputeNextFireTime, ParseCronSchedule} from './schedule_window';

export const useSyncNativeAlarms = (reminders: ReminderWithActivities[]) => {
    const scheduledRef = useRef<Map<number, number>>(new Map());

    useEffect(() => {
        const bridge = window.AndroidAlarms;

        if (!bridge) {
            return;
        }

        const now = Date.now();
        const scheduled = scheduledRef.current;

        // Reminders that are gone (deleted, or only in the cached list shown before the server
        // answered) would otherwise keep their alarm and still go off.
        const current = new Set(reminders.map(({reminder}) => reminder.id));
        for (const id of [...scheduled.keys()]) {
            if (!current.has(id)) {
                scheduled.delete(id);
                bridge.cancel(id);
            }
        }

        for (const {reminder} of reminders) {
            if (!reminder.enabled) {
                if (scheduled.delete(reminder.id)) {
                    bridge.cancel(reminder.id);
                }
                continue;
            }

            const dueAt = reminder.last_activity_at + reminder.interval_minutes * 60000;
            const windows = ParseCronSchedule(reminder.cron);
            const nextFireAt = ComputeNextFireTime(dueAt, windows, now);

            if (nextFireAt === null) {
                if (scheduled.delete(reminder.id)) {
                    bridge.cancel(reminder.id);
                }
                continue;
            }

            if (nextFireAt <= now) {
                continue;
            }

            if (scheduled.get(reminder.id) === nextFireAt) {
                continue;
            }

            scheduled.set(reminder.id, nextFireAt);
            bridge.schedule(
                reminder.id,
                nextFireAt,
                reminder.name,
                reminder.name,
                reminder.alarm_mode === 'alarm',
                reminder.sound
            );
        }
    }, [reminders]);
};
