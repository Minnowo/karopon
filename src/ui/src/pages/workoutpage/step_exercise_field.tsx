// Exercise picker for one workout step: shows the step's exercise and lets the user swap it in place.
import {useState} from 'preact/hooks';
import {TblUserExercise} from '../../api/types';
import {FuzzySearch} from '../../components/select_list';

type StepExerciseFieldProps = {
    exercises: TblUserExercise[];
    // Name of the step's current exercise; empty for the trailing "add" row.
    currentName: string;
    ariaLabel: string;
    placeholder: string;
    onPick: (e: TblUserExercise) => void;
};

// StepExerciseField is a search box whose text is the current exercise name until the user types.
// Picking a match calls onPick; leaving the field without picking puts the current name back,
// since a step can only point at a saved exercise.
export function StepExerciseField(p: StepExerciseFieldProps) {
    // null while the user is not editing, so the field follows currentName when steps move.
    const [query, setQuery] = useState<string | null>(null);

    const onFocusOut = (event: FocusEvent) => {
        const next = event.relatedTarget as Node | null;
        if (next && (event.currentTarget as HTMLElement).contains(next)) {
            return;
        }
        setQuery(null);
    };

    return (
        <div className="flex-1 min-w-0" onFocusOut={onFocusOut}>
            <FuzzySearch<TblUserExercise>
                ariaLabel={p.ariaLabel}
                query={query ?? p.currentName}
                onQueryChange={(q) => setQuery(q)}
                data={p.exercises}
                dataDisplayStr={(e) => e.name}
                dataSearchStr={(e) => e.name}
                className="w-full"
                placeholder={p.placeholder}
                noResultsText="No matching exercise"
                onSelect={(e) => {
                    if (!e) {
                        return;
                    }
                    setQuery(null);
                    p.onPick(e);
                }}
            />
        </div>
    );
}
