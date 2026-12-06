// Plain-text form of a dashboard chart, for "Copy as Text": read from the card's data table (the
// one screen readers get for drawn charts) or the pie chart's legend list.

import {messages as t} from '@i18n';

const tableText = (table: HTMLTableElement): string => {
    const rows: string[][] = [];
    for (const tr of Array.from(table.rows)) {
        rows.push(Array.from(tr.cells).map((c) => (c.textContent ?? '').trim()));
    }
    if (rows.length === 0) {
        return '';
    }
    const widths: number[] = [];
    for (const row of rows) {
        row.forEach((cell, i) => {
            widths[i] = Math.max(widths[i] ?? 0, cell.length);
        });
    }
    const line = (row: string[]) =>
        row
            .map((cell, i) => cell.padEnd(widths[i]))
            .join(' | ')
            .trimEnd();
    const out = [line(rows[0])];
    if (table.tHead !== null) {
        out.push(widths.map((w) => '-'.repeat(w)).join(' | '));
    }
    for (const row of rows.slice(1)) {
        out.push(line(row));
    }
    return out.join('\n');
};

// ChartText gives the title, then each table in card, or else each list item, one per line.
// A chart with no data says so.
export const ChartText = (title: string, card: HTMLElement): string => {
    const parts = [title];
    const tables = card.querySelectorAll('table');
    if (tables.length > 0) {
        for (const table of Array.from(tables)) {
            parts.push(tableText(table));
        }
        return parts.join('\n\n');
    }
    // Not the card's own actions menu, which may still be open while this runs.
    const items = Array.from(card.querySelectorAll('li')).filter((li) => li.closest('[role=menu]') === null);
    if (items.length === 0) {
        parts.push(t.chart_no_data);
        return parts.join('\n');
    }
    for (const li of items) {
        parts.push((li.textContent ?? '').replace(/\s+/g, ' ').trim());
    }
    return parts.join('\n');
};
