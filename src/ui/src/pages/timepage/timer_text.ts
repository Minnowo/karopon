// Plain-text form of a timer, for "Copy as Text".
import {messages as t} from '@i18n';
import {TaggedTimespan} from '../../api/types';
import {FormatFullTimestamp} from '../../utils/date_utils';
import {FormatDuration} from '../../utils/time';
import {TagToString} from '../../utils/tags';

// TimerText gives the timer's tags, start, stop (or running) and note.
export const TimerText = (timer: TaggedTimespan, nowMs: number): string => {
    const {start_time, stop_time, note} = timer.timespan;
    const lines = [
        timer.tags.length > 0 ? timer.tags.map(TagToString).join(', ') : t.timer_text_no_tags,
        stop_time === 0
            ? t.timer_text_running(FormatFullTimestamp(start_time), FormatDuration(nowMs - start_time))
            : t.timer_text_range(
                  FormatFullTimestamp(start_time),
                  FormatFullTimestamp(stop_time),
                  FormatDuration(stop_time - start_time)
              ),
    ];
    if (note) {
        lines.push(t.timer_text_note(note));
    }
    return lines.join('\n');
};
