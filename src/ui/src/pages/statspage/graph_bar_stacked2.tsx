import {useLayoutEffect, useMemo, useRef, useState} from 'preact/hooks';
import {
    FormatXLabel,
    ReadChartFontSize,
    ShouldTiltXLabels,
    TiltedLabelTransform,
    BaseGraphProps,
    ComputeYAxisTicks,
    CommonUnit,
    FormatWithUnit,
} from './graph';
import {GraphStyleKeys, NoInformationMessage} from './common';
import {useDebouncedCallback} from '../../hooks/useDebounce';
import {GroupBy} from '../../api/types_stats';
import {GraphSrTable} from './graph_sr_table';

const CHART_HEIGHT = 300;
const PAD = 40;
const BAR_FILL_RATIO = 0.8;
const TOOLTIP_MAX_W = 220;

type BarSegment = {key: number; segY: number; segH: number};

type BarData = {
    x: number;
    barX: number;
    barW: number;
    segments: BarSegment[];
    total: number;
    totalLabelY: number;
    vals: Float32Array;
};

// Reuses MultiLineGraph2Props since the two are swappable (same data shape, different render).
export function StackedBarGraph2({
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
    showYAxis = false,
}: BaseGraphProps) {
    const containerRef = useRef<HTMLDivElement>(null);
    const [width, setWidth] = useState(window.innerWidth);
    const [clickedIdx, setClickedIdx] = useState<number | null>(null);

    // The debounced call can land after the chart has unmounted.
    const updateWidth = () => containerRef.current && setWidth(containerRef.current.clientWidth);
    const [handleResize] = useDebouncedCallback(updateWidth, 500);

    useLayoutEffect(() => {
        updateWidth();
    }, []);

    useLayoutEffect(() => {
        window.addEventListener('resize', handleResize);
        return () => window.removeEventListener('resize', handleResize);
    }, [handleResize]);

    useLayoutEffect(() => {
        setClickedIdx(null);
    }, [data]);

    const visibleCols = useMemo(
        () =>
            data.labels
                .map((label, index) => ({label, index}))
                .filter(({label}) => !hiddenLabels.includes(label))
                .map(({index}) => index),
        [data.labels, hiddenLabels]
    );

    const maxTotal = useMemo(() => {
        let max = 0;
        for (const row of data.rows) {
            let sum = 0;

            for (const i of visibleCols) {
                sum += row.y[i];
            }

            if (max < sum) {
                max = sum;
            }
        }
        return max || 1;
    }, [data.rows, visibleCols]);

    const bars = useMemo((): BarData[] => {
        if (data.rows.length === 0) {
            return [];
        }

        const n = data.rows.length;
        const slotW = (width - PAD) / n;
        const barW = slotW * BAR_FILL_RATIO;
        const innerH = CHART_HEIGHT - PAD * 2;

        return data.rows.map((row, i) => {
            let cumulative = 0;
            const segments: BarSegment[] = [];

            for (const k of visibleCols) {
                const val = row.y[k];

                if (val <= 0) {
                    continue;
                }

                cumulative += val;

                const segH = (val / maxTotal) * innerH;
                const segY = CHART_HEIGHT - PAD - (cumulative / maxTotal) * innerH;
                segments.push({key: k, segY, segH});
            }

            const totalLabelY = CHART_HEIGHT - PAD - (cumulative / maxTotal) * innerH - 4;
            const barX = PAD + i * slotW + slotW * (1 - BAR_FILL_RATIO) * 0.5;

            return {x: row.x, barX, barW, segments, total: cumulative, totalLabelY, vals: row.y};
        });
    }, [data, visibleCols, width, maxTotal]);

    const chartFontSize = useMemo(() => ReadChartFontSize(), []);

    const fmt = formatValue ?? ((v: number) => v.toFixed(precision));

    const commonUnit = useMemo(() => CommonUnit(data, visibleCols), [data, visibleCols]);

    const yAxisTicks = useMemo(
        () => (showYAxis ? ComputeYAxisTicks(maxTotal, CHART_HEIGHT, PAD, fmt) : []),
        [showYAxis, maxTotal, precision, formatValue]
    );

    const tiltLabels = useMemo(
        () =>
            ShouldTiltXLabels(
                bars.map(({x}) => FormatXLabel(x, groupBy)),
                data.rows.length > 0 ? (width - PAD * 2) / data.rows.length - chartFontSize / 2 : width,
                chartFontSize
            ),
        [bars, groupBy, chartFontSize, data.rows.length, width]
    );

    const clickedBar = clickedIdx !== null ? bars[clickedIdx] : null;
    const tooltipLeft = clickedBar
        ? Math.max(TOOLTIP_MAX_W / 2, Math.min(clickedBar.barX + clickedBar.barW / 2, width - TOOLTIP_MAX_W / 2))
        : 0;

    return (
        <div ref={containerRef} className="w-full">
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
                    <GraphSrTable caption="Chart data" data={data} cols={visibleCols} groupBy={groupBy} fmt={fmt} />
                    <div className="relative">
                        <svg
                            aria-hidden="true"
                            width={width}
                            height={CHART_HEIGHT + (tiltLabels ? chartFontSize : 0)}
                            viewBox={`0 0 ${width + PAD} ${CHART_HEIGHT}`}
                            preserveAspectRatio="xMinYMin meet"
                            className="surface-2 p-0 text-c-on-surface-variant"
                            onClick={() => setClickedIdx(null)}
                        >
                            {showYAxis && (
                                <g>
                                    <line
                                        x1={PAD}
                                        y1={PAD}
                                        x2={PAD}
                                        y2={CHART_HEIGHT - PAD}
                                        stroke="currentColor"
                                        strokeOpacity="0.4"
                                    />
                                    {commonUnit && (
                                        <text
                                            x={PAD}
                                            y={PAD - 10}
                                            fill="currentColor"
                                            className="text-chart-sm"
                                            text-anchor="middle"
                                        >
                                            {commonUnit}
                                        </text>
                                    )}
                                    {yAxisTicks.map((t) => (
                                        <g key={t.label + t.y}>
                                            <line
                                                x1={PAD - 4}
                                                y1={t.y}
                                                x2={PAD}
                                                y2={t.y}
                                                stroke="currentColor"
                                                strokeOpacity="0.4"
                                            />
                                            <text
                                                x={PAD - 6}
                                                y={t.y + 3}
                                                fill="currentColor"
                                                className="text-chart-sm"
                                                text-anchor="end"
                                            >
                                                {t.label}
                                            </text>
                                        </g>
                                    ))}
                                </g>
                            )}
                            {bars.map(({x, barX, barW, segments, total, totalLabelY}, i) => (
                                <g
                                    key={x}
                                    style={{cursor: 'pointer'}}
                                    onClick={(e) => {
                                        e.stopPropagation();
                                        setClickedIdx(i === clickedIdx ? null : i);
                                    }}
                                >
                                    <rect x={barX} y={PAD} width={barW} height={CHART_HEIGHT - PAD * 2} fill="transparent" />
                                    {segments.map(({key, segY, segH}) => (
                                        <rect key={key} x={barX} y={segY} width={barW} height={segH} fill={data.colors[key]} />
                                    ))}
                                    {!hideValueLabels && !(hideZeroValues && total === 0) && (
                                        <text
                                            x={barX + barW / 2}
                                            y={totalLabelY}
                                            fill="currentColor"
                                            className="text-chart-sm"
                                            text-anchor="middle"
                                        >
                                            {fmt(total)}
                                        </text>
                                    )}
                                    <text
                                        fill="currentColor"
                                        className="text-chart"
                                        text-anchor={tiltLabels ? 'end' : 'middle'}
                                        transform={
                                            tiltLabels
                                                ? TiltedLabelTransform(
                                                      tiltLabels ? barX + barW : barX + barW / 2,
                                                      CHART_HEIGHT - 20
                                                  )
                                                : undefined
                                        }
                                        x={tiltLabels ? barX + barW : barX + barW / 2}
                                        y={tiltLabels ? CHART_HEIGHT - 20 : CHART_HEIGHT - 5}
                                    >
                                        {FormatXLabel(x, groupBy)}
                                    </text>
                                </g>
                            ))}
                        </svg>

                        {clickedBar !== null && (
                            <div
                                style={{
                                    position: 'absolute',
                                    left: tooltipLeft,
                                    top: clickedBar.totalLabelY - 8,
                                    transform: 'translateX(-50%) translateY(-100%)',
                                    maxWidth: TOOLTIP_MAX_W,
                                    overflowX: 'auto',
                                }}
                                className="surface-3 border border-c-primary rounded px-2 py-1 text-xs shadow-lg"
                                onClick={(e) => e.stopPropagation()}
                            >
                                {visibleCols
                                    .filter((k) => (clickedBar.vals[k] ?? 0) > 0)
                                    .map((k) => {
                                        const val = clickedBar.vals[k];
                                        const pct = clickedBar.total > 0 ? ((val / clickedBar.total) * 100).toFixed(1) : '0.0';
                                        return (
                                            <div key={k} className="flex items-center gap-1" style={{whiteSpace: 'nowrap'}}>
                                                <div
                                                    style={{
                                                        width: 8,
                                                        height: 8,
                                                        borderRadius: 2,
                                                        backgroundColor: data.colors[k],
                                                        flexShrink: 0,
                                                    }}
                                                />
                                                <span>
                                                    {data.labels[k]}: {FormatWithUnit(fmt(val), data.units?.[k] ?? '')} ({pct}%)
                                                </span>
                                            </div>
                                        );
                                    })}
                                <div
                                    style={{whiteSpace: 'nowrap'}}
                                    className="font-bold mt-0.5 border-t border-c-outline-variant pt-0.5"
                                >
                                    Total: {FormatWithUnit(fmt(clickedBar.total), commonUnit)}
                                </div>
                            </div>
                        )}
                    </div>

                    <div className="flex flex-wrap gap-3 mt-3">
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
                                    <div className="w-4 h-4 rounded-sm" style={{backgroundColor: data.colors[i]}} />
                                    <span>{k}</span>
                                </div>
                            );
                        })}
                    </div>
                </>
            )}
        </div>
    );
}
