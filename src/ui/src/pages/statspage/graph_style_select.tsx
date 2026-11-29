import {GraphStyle, GraphStyleKeys} from './common';

const STYLE_NAMES: Record<GraphStyle, string> = {
    line: 'Line',
    bar: 'Bar',
    table: 'Table',
    pie: 'Pie',
};

type GraphStyleSelectProps = {
    graphStyle?: GraphStyle;
    onGraphStyleChange: (s: GraphStyle) => void;
};

// The chart style picker shown on every chart, next to the time range and group by selects.
export function GraphStyleSelect({graphStyle, onGraphStyleChange}: GraphStyleSelectProps) {
    return (
        <div className="flex gap-2 mb-4">
            <select
                className="px-3 py-1"
                value={graphStyle}
                aria-label="Chart style"
                onInput={(e) => onGraphStyleChange((e.target as HTMLSelectElement).value as GraphStyle)}
            >
                {GraphStyleKeys.map((s) => (
                    <option key={s} value={s}>
                        {STYLE_NAMES[s]}
                    </option>
                ))}
            </select>
        </div>
    );
}
