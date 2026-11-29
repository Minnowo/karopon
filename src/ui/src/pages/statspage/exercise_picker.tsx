import {useMemo, useState} from 'preact/hooks';
import {TblUserExercise} from '../../api/types';
import {FuzzySearch} from '../../components/select_list';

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
                        const name = byId.get(id)?.name ?? `(deleted exercise #${id})`;
                        return (
                            <div key={id} className="flex items-center gap-2">
                                <span className="flex-1 min-w-0 word-break-word">{name}</span>
                                <button
                                    className="btn-outlined-error"
                                    aria-label={`Remove ${name}`}
                                    onClick={() => onChange(selected.filter((s) => s !== id))}
                                >
                                    Remove
                                </button>
                            </div>
                        );
                    })}
                </div>
            )}

            <FuzzySearch<TblUserExercise>
                label="Add Exercise"
                query={query}
                onQueryChange={setQuery}
                data={unselected}
                dataDisplayStr={(e) => e.name}
                dataSearchStr={(e) => e.name}
                className="w-full"
                placeholder={exercises.length === 0 ? 'No exercises yet' : 'Search exercises'}
                noResultsText="No matching exercise"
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
