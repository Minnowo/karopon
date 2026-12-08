import {useMemo, useState} from 'preact/hooks';
import {TblUser, TblUserExercise, TblUserWorkout} from '../../api/types';
import {DropdownButton} from '../../components/drop_down_button';
import {ParseStructure, WorkoutText} from './structure';
import {CopyText} from '../../utils/clipboard';
import {StructureSummary, WorkoutBuilderPanel} from './workout_builder_panel';
import {messages as t} from '@i18n';

type WorkoutEditPanelProps = {
    exercises: TblUserExercise[];
    // The user, for the builder's unit defaults.
    user: TblUser;
    workout: TblUserWorkout;
    addWorkout: (w: TblUserWorkout) => Promise<void>;
    updateWorkout: (w: TblUserWorkout) => Promise<void>;
    deleteWorkout: (w: TblUserWorkout) => void;
    startWorkout: (w: TblUserWorkout) => void;
};

export function WorkoutEditPanel(p: WorkoutEditPanelProps) {
    const [showEdit, setShowEdit] = useState(false);
    const [showCopy, setShowCopy] = useState(false);

    const summary = useMemo(() => StructureSummary(ParseStructure(p.workout.structure)), [p.workout.structure]);

    const workout = p.workout;

    return (
        <>
            <div className="w-full surface-1 flex items-center gap-2">
                <div className="flex-1 min-w-0 flex flex-col gap-1">
                    <h2 className="word-break-word">{workout.name}</h2>
                    <small className="word-break-word">
                        {summary}
                        {workout.note ? ` - ${workout.note}` : ''}
                    </small>
                </div>
                <button className="btn-success" onClick={() => p.startWorkout(p.workout)}>
                    {t.workout_start}
                </button>
                <DropdownButton
                    ariaLabel={t.common_actions_for(workout.name)}
                    actions={[
                        {label: t.common_edit, onClick: () => setShowEdit(true)},
                        {label: t.common_duplicate, onClick: () => setShowCopy(true)},
                        {
                            label: t.common_copy_as_text,
                            onClick: () => void CopyText(WorkoutText(p.workout, p.exercises)),
                        },
                        {label: t.common_delete, dangerous: true, onClick: () => p.deleteWorkout(p.workout)},
                    ]}
                />
            </div>
            {showEdit && (
                <WorkoutBuilderPanel
                    exercises={p.exercises}
                    user={p.user}
                    title={t.workout_edit_title}
                    submitLabel={t.common_save}
                    initial={p.workout}
                    onSubmit={(w) => p.updateWorkout(w).then(() => setShowEdit(false))}
                    onCancel={() => setShowEdit(false)}
                />
            )}
            {showCopy && (
                <WorkoutBuilderPanel
                    exercises={p.exercises}
                    user={p.user}
                    title={t.workout_copy_title}
                    submitLabel={t.common_create}
                    initial={{...p.workout, id: 0, name: t.workout_copy_name(p.workout.name)}}
                    onSubmit={(w) => p.addWorkout(w).then(() => setShowCopy(false))}
                    onCancel={() => setShowCopy(false)}
                />
            )}
        </>
    );
}
