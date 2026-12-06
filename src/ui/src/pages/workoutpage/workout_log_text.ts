// Plain-text form of a finished workout from the history, for "Copy as Text".
import {TblUserWorkoutStepLog, WorkoutLogWithSteps} from '../../api/types';
import {FormatFullTimestamp} from '../../utils/date_utils';
import {FormatDuration} from '../../utils/time';
import {TargetText} from './structure';

// StepTargetText is what the step asked for, e.g. "10 reps" or "30s".
export const StepTargetText = (s: TblUserWorkoutStepLog): string =>
    TargetText(s.kind, {
        seconds: s.target_seconds,
        reps: s.target_reps,
        weight: s.target_weight,
        distance: s.target_distance,
        unit: s.unit,
    });

// StepActualText is what was done instead of the target; empty for timed steps.
export const StepActualText = (s: TblUserWorkoutStepLog): string =>
    s.kind === 'timed'
        ? ''
        : TargetText(s.kind, {
              seconds: 0,
              reps: s.actual_reps,
              weight: s.actual_weight,
              distance: s.actual_distance,
              unit: s.unit,
          });

// WorkoutLogText lists each step with its target, time spent and what was actually done.
export const WorkoutLogText = (log: WorkoutLogWithSteps): string => {
    const w = log.workoutlog;
    const activeMs = w.stop_time - w.start_time - w.paused_ms;
    const lines = [
        w.name,
        `${FormatFullTimestamp(w.start_time)} - ${FormatDuration(activeMs)} - ${w.completed ? 'completed' : 'ended early'}`,
    ];
    if (w.note) {
        lines.push(`Note: ${w.note}`);
    }
    lines.push('');
    for (const s of log.steps) {
        if (s.actual_seconds === 0) {
            lines.push(`  ${s.name} - ${StepTargetText(s)} - skipped`);
            continue;
        }
        const actual = StepActualText(s);
        lines.push(
            `  ${s.name} - ${StepTargetText(s)} - ${FormatDuration(s.actual_seconds * 1000)}${actual ? `, did ${actual}` : ''}`
        );
    }
    return lines.join('\n');
};
