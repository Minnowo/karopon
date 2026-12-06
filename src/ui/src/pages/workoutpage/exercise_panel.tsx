import {useId, useState} from 'preact/hooks';
import {EditorDialog} from '../../components/editor_dialog';
import {TblUserExercise} from '../../api/types';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {FieldError} from '../../components/field_error';
import {ApiError} from '../../api/api';
import {DropdownButton} from '../../components/drop_down_button';
import {ExerciseText} from './structure';
import {CopyText} from '../../utils/clipboard';

type AddExercisePanelProps = {
    title: string;
    submitLabel: string;
    initial?: TblUserExercise;
    // Saves; rejects with an ApiError when the server refuses it.
    onSubmit: (e: TblUserExercise) => Promise<void>;
    onCancel: () => void;
};

export function AddExercisePanel({title, submitLabel, initial, onSubmit, onCancel}: AddExercisePanelProps) {
    const [name, setName] = useState<string>(initial?.name ?? '');
    const [note, setNote] = useState<string>(initial?.note ?? '');
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [nameError, setNameError] = useState<string | undefined>(undefined);
    const [saving, setSaving] = useState<boolean>(false);
    const nameId = `${useId()}-name`;

    const onSaveClick = () => {
        if (saving) {
            return;
        }
        setErrorMsg(null);
        setNameError(undefined);
        setSaving(true);
        const trimmedName = name.trim();

        onSubmit({id: initial?.id ?? 0, user_id: 0, name: trimmedName, note})
            .catch((e: unknown) => {
                if (!(e instanceof ApiError)) {
                    setErrorMsg(e instanceof Error ? e : String(e));
                    return;
                }
                const fieldError = e.fieldErrors().get('#/name');
                setNameError(fieldError);
                setErrorMsg(e);
                if (fieldError !== undefined) {
                    document.getElementById(nameId)?.focus();
                }
            })
            .finally(() => setSaving(false));
    };

    return (
        <EditorDialog title={title} saveLabel={submitLabel} saving={saving} onSave={onSaveClick} onClose={onCancel}>
            <div className="flex flex-col gap-2">
                <input
                    className="w-full"
                    type="text"
                    id={nameId}
                    value={name}
                    onInput={(e) => {
                        setName(e.currentTarget.value);
                        setNameError(undefined);
                    }}
                    placeholder="Exercise Name (e.g. Squats)"
                    aria-label="Exercise Name"
                    aria-invalid={nameError !== undefined || undefined}
                    aria-describedby={nameError !== undefined ? `${nameId}-error` : undefined}
                />
                <FieldError id={`${nameId}-error`} message={nameError} />

                <label className="flex flex-col gap-1">
                    Note
                    <textarea
                        rows={2}
                        value={note}
                        placeholder="Note (optional)"
                        onInput={(e) => setNote(e.currentTarget.value)}
                    />
                </label>
            </div>

            <ErrorDiv errorMsg={errorMsg} />
        </EditorDialog>
    );
}

type ExerciseEditPanelProps = {
    exercise: TblUserExercise;
    updateExercise: (e: TblUserExercise) => Promise<void>;
    deleteExercise: (e: TblUserExercise) => void;
};

export function ExerciseEditPanel({exercise, updateExercise, deleteExercise}: ExerciseEditPanelProps) {
    const [showEdit, setShowEdit] = useState(false);

    return (
        <>
            <div className="w-full surface-1 flex items-center gap-2">
                <div className="flex-1 min-w-0 flex flex-col gap-1">
                    <h2 className="word-break-word">{exercise.name}</h2>
                    {exercise.note && <small className="word-break-word">{exercise.note}</small>}
                </div>
                <DropdownButton
                    ariaLabel={`Actions for ${exercise.name}`}
                    actions={[
                        {label: 'Edit', onClick: () => setShowEdit(true)},
                        {label: 'Copy as Text', onClick: () => void CopyText(ExerciseText(exercise))},
                        {label: 'Delete', dangerous: true, onClick: () => deleteExercise(exercise)},
                    ]}
                />
            </div>
            {showEdit && (
                <AddExercisePanel
                    title="Edit Exercise"
                    submitLabel="Save"
                    initial={exercise}
                    onSubmit={(e) => updateExercise(e).then(() => setShowEdit(false))}
                    onCancel={() => setShowEdit(false)}
                />
            )}
        </>
    );
}
