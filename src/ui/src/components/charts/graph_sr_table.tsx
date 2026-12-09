import {ChartData} from './chart_data';
import {FormatXLabel, FormatWithUnit, SeriesName} from './axes';
import {messages as t} from '@i18n';
import {GroupBy} from '../../api/types_stats';

type GraphSrTableProps = {
    caption: string;
    data: ChartData;
    // Indices into data.labels of the series the chart shows.
    cols: number[];
    groupBy: GroupBy;
    fmt: (v: number) => string;
};

// Text alternative for an SVG chart: its data as a table that only screen readers see.
// Render it next to the chart and mark the <svg> aria-hidden.
export function GraphSrTable({caption, data, cols, groupBy, fmt}: GraphSrTableProps) {
    return (
        <div className="sr-only">
            <table>
                <caption>{caption}</caption>
                <thead>
                    <tr>
                        <th scope="col">{t.chart_date_header}</th>
                        {cols.map((k) => (
                            <th key={k} scope="col">
                                {SeriesName(data, k)}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {data.rows.map((row) => (
                        <tr key={row.x}>
                            <th scope="row">{FormatXLabel(row.x, groupBy)}</th>
                            {cols.map((k) => (
                                <td key={k}>{FormatWithUnit(fmt(row.y[k] ?? 0), data.units?.[k] ?? '')}</td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
