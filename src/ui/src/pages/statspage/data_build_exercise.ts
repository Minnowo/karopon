import {AggregationFunc, GroupBy} from '../../api/types_stats';
import {ExerciseMeasure} from '../../api/types_stats_exercises';
import {ApiGetExerciseStats} from '../../api/api';
import {ChartData} from '../../components/charts/chart_data';
import {messages as t} from '@i18n';

// ExerciseLabels names each series. Labels key the legend and the hidden series, so they must be
// unique: a deleted exercise, or a name used twice, gets its ID added.
export const ExerciseLabels = (exerciseIDs: number[], names: Map<number, string>): string[] => {
    const counts = new Map<string, number>();
    for (const id of exerciseIDs) {
        const name = names.get(id);
        if (name !== undefined) {
            counts.set(name, (counts.get(name) ?? 0) + 1);
        }
    }

    return exerciseIDs.map((id) => {
        const name = names.get(id);
        if (name === undefined) {
            return t.stats_exercise_deleted(id);
        }

        return (counts.get(name) ?? 0) > 1 ? t.chart_exercise_same_name(name, id) : name;
    });
};

// BuildExerciseChartDataNetwork fetches the measure for each exercise in exerciseIDs, one series
// each, labelled through names (exercise id -> name). Exercise charts always come from the server,
// as workout logs are not kept in memory. TIME comes back in seconds and is turned into hours,
// like tag time charts, so the card's time unit can scale it. WEIGHT and VOLUME come back in the
// user's weight unit, whose label is weightUnitLabel.
export const BuildExerciseChartDataNetwork = (
    rangeStart: string,
    rangeEnd: string,
    groupBy: GroupBy,
    aggregationFunc: AggregationFunc,
    measure: ExerciseMeasure,
    exerciseIDs: number[],
    names: Map<number, string>,
    colors: string[],
    weightUnitLabel: string
): Promise<ChartData> => {
    const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;

    return ApiGetExerciseStats({
        exercises: exerciseIDs,
        measure,
        start: rangeStart,
        end: rangeEnd,
        groupby: groupBy,
        aggregate: aggregationFunc,
        timezone,
    }).then((points) => {
        const idx = new Map(exerciseIDs.map((id, i) => [id, i]));
        const byBucket = new Map<number, Float32Array>();
        const scale = measure === 'TIME' ? 1 / 3600 : 1;

        const data: ChartData = {
            rows: [],
            labels: ExerciseLabels(exerciseIDs, names),
            colors: exerciseIDs.map((_, i) => colors[i % colors.length]),
            units: exerciseIDs.map(() => (measure === 'WEIGHT' || measure === 'VOLUME' ? weightUnitLabel : '')),
        };

        for (const point of points) {
            const i = idx.get(point.exercise_id);
            if (i === undefined) {
                continue;
            }

            let row = byBucket.get(point.bucket);
            if (!row) {
                row = new Float32Array(exerciseIDs.length);
                byBucket.set(point.bucket, row);
                data.rows.push({x: point.bucket, y: row});
            }

            row[i] = point.value * scale;
        }

        data.rows.sort((a, b) => a.x - b.x);

        return data;
    });
};
