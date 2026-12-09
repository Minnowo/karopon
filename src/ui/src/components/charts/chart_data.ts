// The data a chart draws: one row per x value, one column per series.

export type DataRow = {
    x: number;
    y: Float32Array;
};

export type ChartData = {
    // labels maps the label to the index in DataRow.y and the colors array.
    // for example:
    // labels = [ "cat", "dog" ]
    // rows.y[0] = cat value
    // rows.y[1] = dog value
    // colors[0] = cat color
    // colors[1] = dog color
    labels: string[];
    colors: string[];
    // names[i] is the text shown for labels[i], when the label is a key (a macro, a blood glucose
    // series). Without names, labels[i] is shown.
    names?: string[];
    // units[i] is the unit for labels[i], '' when unknown.
    units?: string[];
    rows: DataRow[];
};
