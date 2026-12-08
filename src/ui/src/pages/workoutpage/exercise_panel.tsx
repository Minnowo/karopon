import {useId, useState} from 'preact/hooks';
import {EditorDialog} from '../../components/editor_dialog';
import {TblUserExercise} from '../../api/types';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {FieldError} from '../../components/field_error';
import {ApiError} from '../../api/api';
import {DropdownButton} from '../../components/drop_down_button';
import {ExerciseText} from './structure';
import {CopyText} from '../../utils/clipboard';
import {messages as t} from '@i18n';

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
                    placeholder={t.exercise_name_placeholder}
                    aria-label={t.exercise_name}
                    aria-invalid={nameError !== undefined || undefined}
                    aria-describedby={nameError !== undefined ? `${nameId}-error` : undefined}
                />
                <FieldError id={`${nameId}-error`} message={nameError} />

                <label className="flex flex-col gap-1">
                    {t.exercise_note}
                    <textarea
                        rows={2}
                        value={note}
                        placeholder={t.exercise_note_placeholder}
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
    // The exercise's page, which its name links to.
    href: string;
    updateExercise: (e: TblUserExercise) => Promise<void>;
    deleteExercise: (e: TblUserExercise) => void;
};

export function ExerciseEditPanel({exercise, href, updateExercise, deleteExercise}: ExerciseEditPanelProps) {
    const [showEdit, setShowEdit] = useState(false);

    return (
        <>
            <div className="w-full surface-1 flex items-center gap-2">
                <div className="flex-1 min-w-0 flex flex-col gap-1">
                    <h2 className="word-break-word">
                        <a href={href}>{exercise.name}</a>
                    </h2>
                    {exercise.note && <small className="word-break-word">{exercise.note}</small>}
                </div>
                <DropdownButton
                    ariaLabel={t.common_actions_for(exercise.name)}
                    actions={[
                        {label: t.common_edit, onClick: () => setShowEdit(true)},
                        {label: t.common_copy_as_text, onClick: () => void CopyText(ExerciseText(exercise))},
                        {label: t.common_delete, dangerous: true, onClick: () => deleteExercise(exercise)},
                    ]}
                />
            </div>
            {showEdit && (
                <AddExercisePanel
                    title={t.exercise_edit_title}
                    submitLabel={t.common_save}
                    initial={exercise}
                    onSubmit={(e) => updateExercise(e).then(() => setShowEdit(false))}
                    onCancel={() => setShowEdit(false)}
                />
            )}
        </>
    );
}
