// Plain-text form of a body log, for "Copy as Text".
import {TblUserBodyMetric, UserBodyLog} from '../../api/types';
import {FormatFullTimestamp} from '../../utils/date_utils';
import {messages as t} from '@i18n';

// BodyLogText lists the log's metrics by name, like the panel; metrics no longer defined are left out.
export const BodyLogText = (log: UserBodyLog, bodyMetrics: TblUserBodyMetric[]): string => {
    const byID = new Map(bodyMetrics.map((m) => [m.id, m]));
    const rows: Array<{name: string; text: string}> = [];
    for (const v of log.metrics) {
        const m = byID.get(v.body_metric_id);
        if (m) {
            rows.push({name: m.name, text: `${m.name}: ${v.value} ${m.unit}`.trim()});
        }
    }
    rows.sort((a, b) => a.name.localeCompare(b.name));
    return [t.bodylog_text_title(FormatFullTimestamp(log.bodylog.user_time)), ...rows.map((r) => r.text)].join('\n');
};
