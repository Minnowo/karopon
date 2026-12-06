import {Dispatch, StateUpdater, useId, useState} from 'preact/hooks';
import {CardTimeUnit, CommonRanges, DashboardCard, EXERCISE_MEASURE_LABELS, GROUP_BY_LABELS, TimeRange, TimeUnit} from './common';
import {TblUserBodyMetric, TblUserExercise} from '../../api/types';
import {ExerciseMeasure, ExerciseMeasureValues} from '../../api/types_stats_exercises';
import {AggregationFunc, GroupBy} from '../../api/types_stats';
import {SplitTag, TagToString} from '../../utils/tags';
import {TagInput} from '../../components/tag_input';
import {TimeRangeInput} from '../../components/timerange_input';
import {ParseRelativeTimeExpr} from '../../utils/timerange';
import {FormatSmartTimestamp2} from '../../utils/date_utils';
import {DropdownButton} from '../../components/drop_down_button';
import {BodyMetricMultiSelect} from './body_metric_multiselect';
import {MacroMultiSelect} from './macro_multiselect';
import {EventLogMultiSelect} from './eventlog_multiselect';
import {ExercisePicker} from './exercise_picker';
import {ErrorDiv} from '../../components/error_div';
import {messages as t} from '@i18n';

const AGGREGATION_LABELS: Record<AggregationFunc, string> = {
    [AggregationFunc.Sum]: t.stats_aggregation_sum,
    [AggregationFunc.Avg]: t.stats_aggregation_avg,
    [AggregationFunc.Min]: t.stats_aggregation_min,
    [AggregationFunc.Max]: t.stats_aggregation_max,
};

type TimeRangePanelProps = {
    range: TimeRange;
    dayOffsetSeconds: number;
    canRemove: boolean;
    isFirst: boolean;
    isLast: boolean;
    expanded: boolean;
    onToggleExpand: () => void;
    onChange: (range: TimeRange) => void;
    onRemove: () => void;
    onMoveUp: () => void;
    onMoveDown: () => void;
    onDuplicate: () => void;
};

// Edits land straight on the chart's draft - the card editor's single Cancel/Save
// covers them, so this has no buttons of its own.
function TimeRangePanel({
    range,
    dayOffsetSeconds,
    canRemove,
    isFirst,
    isLast,
    expanded,
    onToggleExpand,
    onChange,
    onRemove,
    onMoveUp,
    onMoveDown,
    onDuplicate,
}: TimeRangePanelProps) {
    const now = new Date();
    const startId = useId();
    const endId = useId();

    return (
        <div className="flex flex-col gap-2 py-2">
            <div className="flex flex-row items-center gap-2">
                <button
                    className="px-2"
                    onClick={onToggleExpand}
                    aria-expanded={expanded}
                    aria-label={expanded ? t.stats_range_close_label : t.stats_range_edit_label}
                >
                    {expanded ? '\u25BE' : '\u25B8'}
                </button>
                <h5 className="flex-1 wsnw overflow-hidden text-ellipsis">{range.name}</h5>
                <DropdownButton
                    ariaLabel={t.common_actions_for(range.name)}
                    actions={[
                        {label: expanded ? t.common_close : t.common_edit, onClick: onToggleExpand},
                        {label: t.stats_move_up, disabled: isFirst, onClick: onMoveUp},
                        {label: t.stats_move_down, disabled: isLast, onClick: onMoveDown},
                        {label: t.common_duplicate, onClick: onDuplicate},
                        {label: t.common_delete, dangerous: true, disabled: !canRemove, onClick: onRemove},
                    ]}
                />
            </div>

            {expanded && (
                <div className="surface-2 flex flex-col gap-2">
                    <label className="flex flex-col gap-1">
                        {t.common_name}
                        <input
                            className="w-full"
                            type="text"
                            value={range.name}
                            onInput={(e) => onChange({...range, name: (e.target as HTMLInputElement).value})}
                        />
                    </label>
                    <div className="flex flex-col gap-1">
                        <label htmlFor={startId}>{t.stats_range_start}</label>
                        <div className="flex flex-col sm:flex-row sm:items-center gap-1">
                            <TimeRangeInput
                                id={startId}
                                label={t.stats_range_start_input}
                                range={range.rangeStart}
                                onChange={(v) => onChange({...range, rangeStart: v})}
                            />
                            <span className="flex w-full justify-center text-center sm:text-left">
                                {FormatSmartTimestamp2(ParseRelativeTimeExpr(range.rangeStart, now, dayOffsetSeconds / 1000))}
                            </span>
                        </div>
                    </div>
                    <div className="flex flex-col gap-1">
                        <label htmlFor={endId}>{t.stats_range_end}</label>
                        <div className="flex flex-col sm:flex-row sm:items-center gap-1">
                            <TimeRangeInput
                                id={endId}
                                label={t.stats_range_end_input}
                                range={range.rangeEnd}
                                onChange={(v) => onChange({...range, rangeEnd: v})}
                            />
                            <span className="flex w-full justify-center text-center sm:text-left">
                                {FormatSmartTimestamp2(ParseRelativeTimeExpr(range.rangeEnd, now, dayOffsetSeconds / 1000))}
                            </span>
                        </div>
                    </div>
                    <label className="flex flex-col gap-1">
                        {t.stats_group_by}
                        <select
                            value={range.groupBy}
                            onInput={(e) => onChange({...range, groupBy: (e.target as HTMLSelectElement).value as GroupBy})}
                        >
                            {Object.values(GroupBy).map((value) => (
                                <option key={value} value={value}>
                                    {GROUP_BY_LABELS[value]}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label className="flex flex-col gap-1">
                        {t.goal_aggregation}
                        <select
                            value={range.aggregationFunc}
                            onInput={(e) =>
                                onChange({...range, aggregationFunc: (e.target as HTMLSelectElement).value as AggregationFunc})
                            }
                        >
                            {Object.values(AggregationFunc).map((value) => (
                                <option key={value} value={value}>
                                    {AGGREGATION_LABELS[value]}
                                </option>
                            ))}
                        </select>
                    </label>
                </div>
            )}
        </div>
    );
}

type TimeUnitSelectProps = {
    draft: DashboardCard;
    onDraftChange: (card: DashboardCard) => void;
};

// TimeUnitSelect picks how a chart of durations shows its values.
function TimeUnitSelect({draft, onDraftChange}: TimeUnitSelectProps) {
    return (
        <label className="flex flex-col gap-1">
            {t.stats_time_unit}
            <select
                value={CardTimeUnit(draft)}
                onInput={(e) => onDraftChange({...draft, timeUnit: (e.target as HTMLSelectElement).value as TimeUnit})}
            >
                <option value="hours">{t.stats_time_unit_hours}</option>
                <option value="minutes">{t.stats_time_unit_minutes}</option>
                <option value="days">{t.stats_time_unit_days}</option>
                <option value="mixed">{t.stats_time_unit_mixed}</option>
            </select>
        </label>
    );
}

type DashboardCardEditorProps = {
    draft: DashboardCard;
    onDraftChange: (card: DashboardCard) => void;
    dayOffsetSeconds: number;
    bodyMetrics: TblUserBodyMetric[];
    exercises: TblUserExercise[];
    namespaces: string[];
    setNamespaces: Dispatch<StateUpdater<string[]>>;
    tagColors?: Map<string, string>;
    saveError: string | null;
};

export function DashboardCardEditor({
    draft,
    onDraftChange,
    dayOffsetSeconds,
    bodyMetrics,
    exercises,
    namespaces,
    setNamespaces,
    tagColors,
    saveError,
}: DashboardCardEditorProps) {
    const [expandedRangeIndex, setExpandedRangeIndex] = useState<number | null>(null);
    const [addTemplateKey, setAddTemplateKey] = useState<string>('default-0');

    const timeRanges = draft.timeRanges && draft.timeRanges.length > 0 ? draft.timeRanges : CommonRanges;

    // curTimeRange indexes into timeRanges, so it has to stay in bounds whenever
    // the list shrinks.
    const setTimeRanges = (next: TimeRange[]) => {
        onDraftChange({
            ...draft,
            timeRanges: next,
            curTimeRange: Math.max(0, Math.min(draft.curTimeRange ?? 0, next.length - 1)),
        });
    };

    const handleAddTimeRange = () => {
        const [group, idxStr] = addTemplateKey.split('-');
        const idx = Number(idxStr);
        const template = group === 'current' ? timeRanges[idx] : CommonRanges[idx];

        const newRange: TimeRange = template
            ? {...template, name: t.stats_copy_name(template.name)}
            : {
                  name: t.stats_range_new,
                  rangeStart: 'now-24h',
                  rangeEnd: 'now',
                  groupBy: GroupBy.Minute,
                  aggregationFunc: AggregationFunc.Sum,
              };

        setTimeRanges([...timeRanges, newRange]);
        setExpandedRangeIndex(timeRanges.length);
    };

    const handleRemoveTimeRange = (index: number) => {
        setTimeRanges(timeRanges.filter((_, i) => i !== index));
        setExpandedRangeIndex((cur) => (cur === null ? null : cur === index ? null : cur > index ? cur - 1 : cur));
    };

    const handleMoveTimeRangeUp = (index: number) => {
        if (index <= 0) {
            return;
        }
        const next = [...timeRanges];
        [next[index - 1], next[index]] = [next[index], next[index - 1]];
        setTimeRanges(next);
        setExpandedRangeIndex((cur) => (cur === index ? index - 1 : cur === index - 1 ? index : cur));
    };

    const handleMoveTimeRangeDown = (index: number) => {
        if (index >= timeRanges.length - 1) {
            return;
        }
        const next = [...timeRanges];
        [next[index], next[index + 1]] = [next[index + 1], next[index]];
        setTimeRanges(next);
        setExpandedRangeIndex((cur) => (cur === index ? index + 1 : cur === index + 1 ? index : cur));
    };

    const handleDuplicateTimeRange = (index: number) => {
        const insertAt = index + 1;
        const duplicate: TimeRange = {...timeRanges[index], name: t.stats_copy_name(timeRanges[index].name)};
        setTimeRanges([...timeRanges.slice(0, insertAt), duplicate, ...timeRanges.slice(insertAt)]);
        setExpandedRangeIndex(insertAt);
    };

    const handleTimeRangeChange = (index: number, updated: TimeRange) => {
        setTimeRanges(timeRanges.map((r, i) => (i === index ? updated : r)));
    };

    return (
        <div className="flex flex-col gap-4">
            <ErrorDiv errorMsg={saveError} />

            <label className="flex flex-col gap-1">
                {t.stats_title}
                <input
                    className="w-full"
                    value={draft.title}
                    onInput={(e) => onDraftChange({...draft, title: (e.target as HTMLInputElement).value})}
                />
            </label>

            {draft.type === 'time' && (
                <div className="flex flex-col gap-2">
                    <h4>{t.goal_tags}</h4>
                    <TagInput
                        namespaces={namespaces}
                        setNamespaces={setNamespaces}
                        thisTags={draft.selectedTags.map(SplitTag)}
                        onChange={(tags) => onDraftChange({...draft, selectedTags: tags.map(TagToString)})}
                        tagColors={tagColors}
                    />
                    <TimeUnitSelect draft={draft} onDraftChange={onDraftChange} />
                </div>
            )}

            {draft.type === 'bodylog' && (
                <div className="flex flex-col gap-2">
                    <h4>{t.stats_section_body_metrics}</h4>
                    <BodyMetricMultiSelect
                        bodyMetrics={bodyMetrics}
                        selected={draft.selectedMetrics ?? []}
                        onChange={(selectedMetrics) => onDraftChange({...draft, selectedMetrics})}
                    />
                </div>
            )}

            {draft.type === 'exercise' && (
                <div className="flex flex-col gap-2">
                    <label className="flex flex-col gap-1">
                        {t.stats_measure}
                        <select
                            value={draft.exerciseMeasure ?? 'TIME'}
                            onChange={(e) =>
                                onDraftChange({
                                    ...draft,
                                    exerciseMeasure: (e.target as HTMLSelectElement).value as ExerciseMeasure,
                                })
                            }
                        >
                            {ExerciseMeasureValues.map((m) => (
                                <option key={m} value={m}>
                                    {EXERCISE_MEASURE_LABELS[m]}
                                </option>
                            ))}
                        </select>
                    </label>
                    {(draft.exerciseMeasure ?? 'TIME') === 'TIME' && (
                        <TimeUnitSelect draft={draft} onDraftChange={onDraftChange} />
                    )}
                    <h4>{t.workout_tab_exercises}</h4>
                    <ExercisePicker
                        exercises={exercises}
                        selected={draft.selectedExercises ?? []}
                        onChange={(selectedExercises) => onDraftChange({...draft, selectedExercises})}
                    />
                </div>
            )}

            {draft.type === 'macros' && (
                <div className="flex flex-col gap-2">
                    <h4>{t.stats_section_macros}</h4>
                    <MacroMultiSelect
                        selected={draft.visibleMacros ?? []}
                        onChange={(visibleMacros) => onDraftChange({...draft, visibleMacros})}
                    />
                </div>
            )}

            {draft.type === 'eventlogs' && (
                <div className="flex flex-col gap-2">
                    <h4>{t.stats_section_eventlogs}</h4>
                    <EventLogMultiSelect
                        selected={draft.visibleEventLogs ?? []}
                        onChange={(visibleEventLogs) => onDraftChange({...draft, visibleEventLogs})}
                    />
                </div>
            )}

            <div className="flex flex-col gap-2">
                <h4>{t.stats_time_ranges}</h4>
                <div class="flex flex-row flex-wrap gap-2 items-center">
                    <select
                        className="px-2 py-1"
                        value={addTemplateKey}
                        aria-label={t.stats_range_template}
                        onChange={(e) => setAddTemplateKey((e.target as HTMLSelectElement).value)}
                    >
                        <optgroup label={t.stats_range_defaults}>
                            {CommonRanges.map((r, i) => (
                                <option key={`default-${i}`} value={`default-${i}`}>
                                    {r.name}
                                </option>
                            ))}
                        </optgroup>
                        {timeRanges.length > 0 && (
                            <optgroup label={t.stats_range_current}>
                                {timeRanges.map((r, i) => (
                                    <option key={`current-${i}`} value={`current-${i}`}>
                                        {r.name}
                                    </option>
                                ))}
                            </optgroup>
                        )}
                    </select>
                    <button className="btn-outlined-success wsnw" onClick={handleAddTimeRange}>
                        {t.stats_range_add}
                    </button>
                </div>
                <div className="flex flex-col gap-1">
                    {timeRanges.map((r, i) => (
                        <div key={i}>
                            <TimeRangePanel
                                range={r}
                                dayOffsetSeconds={dayOffsetSeconds}
                                canRemove={timeRanges.length > 1}
                                isFirst={i === 0}
                                isLast={i === timeRanges.length - 1}
                                expanded={expandedRangeIndex === i}
                                onToggleExpand={() => setExpandedRangeIndex((cur) => (cur === i ? null : i))}
                                onChange={(updated) => handleTimeRangeChange(i, updated)}
                                onRemove={() => handleRemoveTimeRange(i)}
                                onMoveUp={() => handleMoveTimeRangeUp(i)}
                                onMoveDown={() => handleMoveTimeRangeDown(i)}
                                onDuplicate={() => handleDuplicateTimeRange(i)}
                            />
                        </div>
                    ))}
                </div>
            </div>

            <div className="flex flex-col gap-2">
                <h4>{t.stats_other_options}</h4>
                {/* Exercise charts always come from the server. */}
                {draft.type !== 'exercise' && (
                    <label className="flex items-center gap-2 cursor-pointer" title={t.stats_use_network_hint}>
                        <input
                            type="checkbox"
                            checked={draft.useNetwork}
                            onChange={(e) => onDraftChange({...draft, useNetwork: e.currentTarget.checked})}
                        />
                        <span>{t.stats_use_network}</span>
                    </label>
                )}
                <label className="flex items-center gap-2 cursor-pointer" title={t.stats_hide_zero_hint}>
                    <input
                        type="checkbox"
                        checked={draft.hideZeroValues ?? false}
                        onChange={(e) => onDraftChange({...draft, hideZeroValues: e.currentTarget.checked})}
                    />
                    <span>{t.stats_hide_zero}</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer" title={t.stats_hide_value_labels_hint}>
                    <input
                        type="checkbox"
                        checked={draft.hideValueLabels ?? false}
                        onChange={(e) => onDraftChange({...draft, hideValueLabels: e.currentTarget.checked})}
                    />
                    <span>{t.stats_hide_value_labels}</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer" title={t.stats_show_y_axis_hint}>
                    <input
                        type="checkbox"
                        checked={draft.showYAxis ?? false}
                        onChange={(e) => onDraftChange({...draft, showYAxis: e.currentTarget.checked})}
                    />
                    <span>{t.stats_show_y_axis}</span>
                </label>
            </div>
        </div>
    );
}
