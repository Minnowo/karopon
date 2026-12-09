import {GroupBy} from '../../api/types_stats';
import {TimeRange, GraphStyle} from './common';
import {ChartData} from '../../components/charts/chart_data';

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
