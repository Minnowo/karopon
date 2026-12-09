// The dashboard's single series line chart: its range, grouping and style controls around the shared line chart.
import {GROUP_BY_LABELS} from './common';
import {messages as t} from '@i18n';
import {BaseGraphProps} from './graph';
import {GroupBy} from '../../api/types_stats';
import {GraphStyleSelect} from './graph_style_select';
import {LineChart} from '../../components/charts/line_chart';

export function LineSingleGraph2({
    data,
    timeRanges,

    curTimeRange,
    onTimeRangeChange,

    groupBy,
    onGroupByChange,

    precision = 1,
    formatValue,
    graphStyle,
    onGraphStyleChange,
    hideZeroValues = false,
    hideValueLabels = false,
    showYAxis = false,
}: BaseGraphProps) {
    const fmt = formatValue ?? ((v: number) => v.toFixed(precision));

    return (
        <div className="w-full">
            <div className="flex flex-row flex-wrap justify-between">
                <div className="flex gap-2 mb-4">
                    <select
                        className={`px-3 py-1`}
                        value={curTimeRange}
                        aria-label={t.chart_time_range}
                        onInput={(e) => onTimeRangeChange(Number((e.target as HTMLSelectElement).value))}
                    >
                        {timeRanges &&
                            timeRanges.map((x, i) => (
                                <option key={x.name} value={i}>
                                    {x.name}
                                </option>
                            ))}
                    </select>
                </div>
                <div className="flex gap-2 mb-4">
                    <select
                        className={`px-3 py-1`}
                        value={groupBy}
                        aria-label={t.chart_group_by}
                        onInput={(e) => onGroupByChange((e.target as HTMLSelectElement).value as GroupBy)}
                    >
                        {Object.values(GroupBy).map((value) => (
                            <option key={value} value={value}>
                                {GROUP_BY_LABELS[value]}
                            </option>
                        ))}
                    </select>
                </div>
                {onGraphStyleChange && <GraphStyleSelect graphStyle={graphStyle} onGraphStyleChange={onGraphStyleChange} />}
            </div>
            <LineChart
                data={data}
                groupBy={groupBy}
                fmt={fmt}
                hideZeroValues={hideZeroValues}
                hideValueLabels={hideValueLabels}
                showYAxis={showYAxis}
            />
        </div>
    );
}
