import {useMemo, useState} from 'preact/hooks';
import {messages as t} from '@i18n';
import {BaseGraphProps} from './graph';
import {FormatWithUnit, SeriesName} from '../../components/charts/axes';
import {GraphStyleSelect} from './graph_style_select';

type Point2D = {
    x: number;
    y: number;
};
const PolarToCartesian = (cx: number, cy: number, r: number, rad: number): Point2D => {
    return {
        x: cx + r * Math.cos(rad - Math.PI / 2),
        y: cy + r * Math.sin(rad - Math.PI / 2),
    };
};

const DescribeArc = (x: number, y: number, r: number, startAngle: number, endAngle: number): string => {
    const start = PolarToCartesian(x, y, r, endAngle);
    const end = PolarToCartesian(x, y, r, startAngle);
    const largeArc = endAngle - startAngle > Math.PI ? 1 : 0;
    return ['M', x, y, 'L', start.x, start.y, 'A', r, r, 0, largeArc, 0, end.x, end.y, 'Z'].join(' ');
};

export type PieChartProps = BaseGraphProps & {
    size?: number;
};

export const PieChart = ({
    size = 250,

    data,
    timeRanges,
    onTimeRangeChange,

    curTimeRange,

    graphStyle,
    onGraphStyleChange,

    precision = 1,
    formatValue,
}: PieChartProps) => {
    const [hoverText, setHoverText] = useState<string | null>(null);

    const slices = useMemo(
        () =>
            data.labels.map((_, i) => {
                let value = 0;
                for (const row of data.rows) {
                    value += row.y[i] ?? 0;
                }
                return {label: SeriesName(data, i), value, color: data.colors[i], unit: data.units?.[i] ?? ''};
            }),
        [data]
    );

    const total = slices.reduce((sum, slice) => sum + slice.value, 0);

    let cumulative = 0;

    const makeArc = (value: number) => {
        const start = cumulative;
        const angle = (value / total) * Math.PI * 2;
        cumulative += angle;
        return [start, cumulative];
    };

    const center = size / 2;
    const radius = center - 10;

    return (
        <div className="flex flex-col">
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
                {onGraphStyleChange && <GraphStyleSelect graphStyle={graphStyle} onGraphStyleChange={onGraphStyleChange} />}
            </div>

            {total === 0 ? (
                <div className="p-4 text-center text-c-primary">{t.chart_no_information}</div>
            ) : (
                <>
                    <div className="surface-2 p-0 flex flex-col items-center">
                        {/* The legend below lists every slice with its value, so the drawing is hidden from screen readers. */}
                        <svg aria-hidden="true" width={size} height={size}>
                            {slices.map((slice, i) => {
                                const [start, end] = makeArc(slice.value);
                                const path = DescribeArc(center, center, radius, start, end);
                                return (
                                    <path
                                        key={i}
                                        d={path}
                                        fill={slice.color}
                                        stroke="var(--color-c-surface-container-2)"
                                        strokeWidth="2"
                                        onMouseEnter={() =>
                                            setHoverText(
                                                t.chart_pie_hover(
                                                    slice.label,
                                                    FormatWithUnit(
                                                        formatValue?.(slice.value) ?? slice.value.toFixed(2),
                                                        slice.unit
                                                    ),
                                                    ((slice.value / total) * 100).toFixed(1)
                                                )
                                            )
                                        }
                                        onMouseLeave={() => setHoverText(null)}
                                    />
                                );
                            })}
                        </svg>
                        {hoverText && <div className="text-c-on-surface font-bold text-lg pb-2">{hoverText}</div>}
                    </div>
                    <ul className="flex gap-4 mt-4 flex-wrap">
                        {slices.map((slice, i) => (
                            <li key={i} className="flex items-center gap-1">
                                <div style={{backgroundColor: slice.color}} className="min-w-4 w-4 min-h-4 h-4 rounded-full" />
                                <span className="text-sm word-break-word">
                                    {t.chart_pie_legend(
                                        slice.label,
                                        ((slice.value / total) * 100).toFixed(1),
                                        FormatWithUnit(formatValue?.(slice.value) ?? slice.value.toFixed(precision), slice.unit)
                                    )}
                                </span>
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </div>
    );
};
