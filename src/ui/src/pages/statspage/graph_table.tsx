import {GraphStyleKeys, NoInformationMessage} from './common';
import {FormatXLabel, BaseGraphProps, CommonUnit} from './graph';
import {GroupBy} from '../../api/types_stats';

const SUM_ROW_KEY = '${SUM}';
const SUM_ROW_LABEL = 'Sum';

export function TableGraph2({
    data,

    timeRanges,

    curTimeRange,
    onTimeRangeChange,

    groupBy,
    onGroupByChange,

    hiddenLabels,
    onHiddenLabelsChange,
    precision = 1,
    formatValue,
    graphStyle,
    onGraphStyleChange,
    hideZeroValues = false,
    hideValueLabels = false,
}: BaseGraphProps) {
    const formatCell = (value: number): string =>
        hideValueLabels || (hideZeroValues && value === 0) ? '-' : (formatValue?.(value) ?? value.toFixed(precision));

    const visibleCols = data.labels
        .map((label, index) => ({label, index}))
        .filter(({label}) => !hiddenLabels.includes(label))
        .map(({index}) => index);

    const showSumRow = visibleCols.length >= 2 && !hiddenLabels.includes(SUM_ROW_KEY);

    const withUnit = (label: string, unit: string): string => (unit ? `${label} (${unit})` : label);

    return (
        <div className="w-full">
            <div className="flex flex-row flex-wrap justify-between">
                <div className="flex gap-2 mb-4">
                    <select
                        className={`px-3 py-1`}
                        value={curTimeRange}
                        aria-label="Time range"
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
                        aria-label="Group by"
                        onInput={(e) => onGroupByChange((e.target as HTMLSelectElement).value as GroupBy)}
                    >
                        {Object.values(GroupBy).map((value) => (
                            <option key={value} value={value}>
                                {value}
                            </option>
                        ))}
                    </select>
                </div>
                {onGraphStyleChange && (
                    <div className="flex gap-2 mb-4">
                        {GraphStyleKeys.map((s) => (
                            <button
                                key={s}
                                className={graphStyle === s ? 'btn-primary' : 'btn-outlined'}
                                onClick={() => onGraphStyleChange(s)}
                            >
                                {s.toUpperCase()}
                            </button>
                        ))}
                    </div>
                )}
            </div>

            {data.rows.length === 0 ? (
                <div className="p-4 text-center text-c-primary">{NoInformationMessage}</div>
            ) : (
                <>
                    <div className="overflow-x-auto surface-2 p-0">
                        <table className="border-collapse">
                            <thead>
                                <tr>
                                    <th className="sticky left-0 bg-c-surface-container-1 px-3 py-1 text-left border-b border-c-outline-variant">
                                        <span className="sr-only">Series</span>
                                    </th>
                                    {data.rows.map((row) => (
                                        <th
                                            key={row.x}
                                            className="px-3 py-1 text-right border-b border-c-outline-variant whitespace-nowrap"
                                        >
                                            {FormatXLabel(row.x, groupBy)}
                                        </th>
                                    ))}
                                </tr>
                            </thead>
                            <tbody>
                                {showSumRow && (
                                    <tr>
                                        <th className="sticky left-0 bg-c-surface-container-1 px-3 py-1 text-left word-break-word">
                                            {withUnit(SUM_ROW_LABEL, CommonUnit(data, visibleCols))}
                                        </th>
                                        {data.rows.map((row) => {
                                            const sum = visibleCols.reduce((acc, key) => acc + (row.y[key] ?? 0), 0);
                                            return (
                                                <td key={row.x} className="px-3 py-1 text-right whitespace-nowrap">
                                                    {formatCell(sum)}
                                                </td>
                                            );
                                        })}
                                    </tr>
                                )}
                                {visibleCols.map((key) => (
                                    <tr key={key}>
                                        <th
                                            className="sticky left-0 bg-c-surface-container-1 px-3 py-1 text-left min-w-32 word-break-word"
                                            style={{color: data.colors[key]}}
                                        >
                                            {withUnit(data.labels[key], data.units?.[key] ?? '')}
                                        </th>
                                        {data.rows.map((row) => (
                                            <td key={row.x} className="px-3 py-1 text-right whitespace-nowrap">
                                                {formatCell(row.y[key] ?? 0)}
                                            </td>
                                        ))}
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>

                    <div className="flex flex-wrap gap-3 mt-3">
                        {data.labels.length >= 2 &&
                            (() => {
                                const isActive = !hiddenLabels.includes(SUM_ROW_KEY);
                                return (
                                    <div
                                        className={`flex items-center gap-2 cursor-pointer ${isActive ? '' : 'opacity-40'}`}
                                        onClick={() =>
                                            onHiddenLabelsChange(
                                                isActive
                                                    ? [...hiddenLabels, SUM_ROW_KEY]
                                                    : hiddenLabels.filter((v) => v !== SUM_ROW_KEY)
                                            )
                                        }
                                    >
                                        <div className="w-4 h-4 rounded-sm border border-current" />
                                        <span>{SUM_ROW_LABEL}</span>
                                    </div>
                                );
                            })()}
                        {data.labels.map((k, i) => {
                            const isActive = !hiddenLabels.includes(k);
                            return (
                                <div
                                    key={k}
                                    className={`flex items-center gap-2 cursor-pointer ${isActive ? '' : 'opacity-40'}`}
                                    onClick={() =>
                                        onHiddenLabelsChange(
                                            isActive ? [...hiddenLabels, k] : hiddenLabels.filter((v) => v !== k)
                                        )
                                    }
                                >
                                    <div className="min-w-4 w-4 min-h-4 h-4 rounded-sm" style={{backgroundColor: data.colors[i]}} />
                                    <span className="word-break-word">{k}</span>
                                </div>
                            );
                        })}
                    </div>
                </>
            )}
        </div>
    );
}
