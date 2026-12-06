// Plain-text form of a timer, for "Copy as Text".
import {TaggedTimespan} from '../../api/types';
import {FormatFullTimestamp} from '../../utils/date_utils';
import {FormatDuration} from '../../utils/time';
import {TagToString} from '../../utils/tags';

// TimerText gives the timer's tags, start, stop (or running) and note.
export const TimerText = (timer: TaggedTimespan, nowMs: number): string => {
    const {start_time, stop_time, note} = timer.timespan;
    const lines = [
        timer.tags.length > 0 ? timer.tags.map(TagToString).join(', ') : '(no tags)',
        stop_time === 0
            ? `Started ${FormatFullTimestamp(start_time)}, running for ${FormatDuration(nowMs - start_time)}`
            : `${FormatFullTimestamp(start_time)} to ${FormatFullTimestamp(stop_time)} (${FormatDuration(stop_time - start_time)})`,
    ];
    if (note) {
        lines.push(`Note: ${note}`);
    }
    return lines.join('\n');
};
