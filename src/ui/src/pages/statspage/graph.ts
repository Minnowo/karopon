import {GroupBy} from '../../api/types_stats';
import {TimeRange, ChartData, GraphStyle} from './common';
import {DAY_IN_MS} from '../../utils/time';
import {LOCALE} from '../../i18n/locale';
import {messages as t} from '@i18n';

export type BaseGraphProps = {
    graphStyle?: GraphStyle;
    onGraphStyleChange?: (s: GraphStyle) => void;

    timeRanges: TimeRange[];

    curTimeRange: number;
    onTimeRangeChange: (idx: number) => void;

    groupBy: GroupBy;
    onGroupByChange: (group: GroupBy) => void;

    hiddenLabels: string[];
    onHiddenLabelsChange: (keys: string[]) => void;

    data: ChartData;

    precision?: number;
    formatValue?: (v: number) => string;

    hideZeroValues?: boolean;
    hideValueLabels?: boolean;
    showYAxis?: boolean;
};

export type YAxisTick = {y: number; label: string};

// ComputeYAxisTicks returns evenly spaced tick positions (in SVG y coordinates) and their
// approximate values, spanning [0, maxVal] over the plot area [pad, height - pad].
export const ComputeYAxisTicks = (
    maxVal: number,
    height: number,
    pad: number,
    format: (v: number) => string,
    tickCount = 4
): YAxisTick[] => {
    const ticks: YAxisTick[] = [];
    for (let i = 0; i <= tickCount; i++) {
        const value = (maxVal * i) / tickCount;
        const y = height - pad - (value / maxVal) * (height - pad * 2);
        ticks.push({y, label: format(value)});
    }
    return ticks;
};

// CommonUnit returns the unit shared by all the given series, or '' if they differ.
export const CommonUnit = (data: ChartData, cols: number[]): string => {
    const unit = data.units?.[cols[0]] ?? '';
    return cols.every((i) => (data.units?.[i] ?? '') === unit) ? unit : '';
};

export const FormatWithUnit = (value: string, unit: string): string => (unit ? `${value} ${unit}` : value);

// SeriesName is the text shown for series i in a legend or table.
export const SeriesName = (data: ChartData, i: number): string => data.names?.[i] ?? data.labels[i];

export const FormatXLabel = (key: number, groupBy: GroupBy): string => {
    switch (groupBy) {
        case GroupBy.One: {
            return '*';
        }
        case GroupBy.Second: {
            return new Date(key).toLocaleTimeString(LOCALE, {
                hour: '2-digit',
                minute: '2-digit',
                second: '2-digit',
                hour12: false,
            });
        }
        default:
        case GroupBy.Minute: {
            return new Date(key).toLocaleTimeString(LOCALE, {hour: '2-digit', minute: '2-digit', hour12: false});
        }
        case GroupBy.Hour: {
            return new Date(key).toLocaleTimeString(LOCALE, {hour: '2-digit', minute: '2-digit', hour12: false});
        }
        case GroupBy.Day: {
            return new Date(key).toLocaleDateString(LOCALE, {month: 'short', day: '2-digit'});
        }
        case GroupBy.Week: {
            const start = new Date(key).toLocaleDateString(LOCALE, {month: 'short', day: '2-digit'});
            const stop = new Date(key + DAY_IN_MS * 7).toLocaleDateString(LOCALE, {month: 'short', day: '2-digit'});
            return t.chart_date_range(start, stop);
        }
        case GroupBy.Month: {
            return new Date(key).toLocaleDateString(LOCALE, {year: 'numeric', month: 'short'});
        }
        case GroupBy.Year: {
            return new Date(key).toLocaleDateString(LOCALE, {year: 'numeric'});
        }
    }
};

// Reads --text-chart (defined in styles.css) so JS-side text measurement stays in sync with the CSS class.
// Not cached here: theme (and thus the CSS value) can change at runtime, so callers should
// memoize this per chart mount (e.g. via useMemo(() => ReadChartFontSize(), [])).
export const ReadChartFontSize = (): number => {
    const raw = getComputedStyle(document.documentElement).getPropertyValue('--text-chart').trim();
    const parsed = parseFloat(raw);
    return Number.isFinite(parsed) && parsed > 0 ? parsed : 10;
};

let measureCtx: CanvasRenderingContext2D | null | undefined;

export const MeasureTextWidth = (text: string, fontSize: number, font = 'sans-serif'): number => {
    if (measureCtx === undefined) {
        measureCtx = document.createElement('canvas').getContext('2d');
    }
    if (!measureCtx) {
        return text.length * fontSize;
    }
    measureCtx.font = `${fontSize}px ${font}`;
    return measureCtx.measureText(text).width;
};

export const ShouldTiltXLabels = (labels: string[], availableWidth: number, fontSize: number): boolean =>
    labels.some((label) => MeasureTextWidth(label, fontSize) > availableWidth);

export const TILT_ANGLE_DEG = -45;

// Rotates a label (text-anchor="end", positioned at pointX/pointY) around that same point,
// so its end stays pinned at pointX/pointY regardless of tilt.
export const TiltedLabelTransform = (pointX: number, pointY: number): string => `rotate(${TILT_ANGLE_DEG} ${pointX} ${pointY})`;
