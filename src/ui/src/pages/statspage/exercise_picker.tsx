import {useMemo, useState} from 'preact/hooks';
import {TblUserExercise} from '../../api/types';
import {FuzzySearch} from '../../components/select_list';
import {messages as t} from '@i18n';

type ExercisePickerProps = {
    exercises: TblUserExercise[];
    // Selected exercise IDs, in chart order.
    selected: number[];
    onChange: (selected: number[]) => void;
};

// ExercisePicker lists the chosen exercises with a Remove button each, and adds more through the
// same search box as the workout builder, as there can be hundreds of exercises.
export function ExercisePicker({exercises, selected, onChange}: ExercisePickerProps) {
    const [query, setQuery] = useState<string>('');
    const byId = useMemo(() => new Map(exercises.map((e) => [e.id, e])), [exercises]);
    const unselected = useMemo(() => exercises.filter((e) => !selected.includes(e.id)), [exercises, selected]);

    return (
        <div className="flex flex-col gap-2">
            {selected.length > 0 && (
                <div className="flex flex-col gap-2">
                    {selected.map((id) => {
                        const name = byId.get(id)?.name ?? t.stats_exercise_deleted(id);
                        return (
                            <div key={id} className="flex items-center gap-2">
                                <span className="flex-1 min-w-0 word-break-word">{name}</span>
                                <button
                                    className="btn-outlined-error"
                                    aria-label={t.stats_exercise_remove(name)}
                                    onClick={() => onChange(selected.filter((s) => s !== id))}
                                >
                                    {t.reminder_remove}
                                </button>
                            </div>
                        );
                    })}
                </div>
            )}

            <FuzzySearch<TblUserExercise>
                label={t.stats_exercise_add}
                query={query}
                onQueryChange={setQuery}
                data={unselected}
                dataDisplayStr={(e) => e.name}
                dataSearchStr={(e) => e.name}
                className="w-full"
                placeholder={exercises.length === 0 ? t.stats_exercise_none : t.stats_exercise_search}
                noResultsText={t.stats_exercise_no_match}
                onSelect={(e) => {
                    if (!e) {
                        return;
                    }
                    onChange([...selected, e.id]);
                    setQuery('');
                }}
            />
        </div>
    );
}
