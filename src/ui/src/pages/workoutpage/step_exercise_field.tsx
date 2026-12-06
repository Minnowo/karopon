// Exercise picker for one workout step: shows the step's exercise and lets the user swap it in place.
import {useState} from 'preact/hooks';
import {TblUserExercise} from '../../api/types';
import {FuzzySearch} from '../../components/select_list';
import {messages as t} from '@i18n';

type StepExerciseFieldProps = {
    exercises: TblUserExercise[];
    // Name of the step's current exercise; empty for the trailing "add" row.
    currentName: string;
    ariaLabel: string;
    placeholder: string;
    onPick: (e: TblUserExercise) => void;
};

// StepExerciseField is a search box whose text is the current exercise name until the user types.
// Picking a match calls onPick; FuzzySearch puts the current name back if the user leaves without
// picking, since a step can only point at a saved exercise.
export function StepExerciseField(p: StepExerciseFieldProps) {
    // null while the text is the current name, so the field follows currentName when steps move.
    const [query, setQuery] = useState<string | null>(null);

    return (
        <FuzzySearch<TblUserExercise>
            ariaLabel={p.ariaLabel}
            query={query ?? p.currentName}
            onQueryChange={(q) => setQuery(q === p.currentName ? null : q)}
            data={p.exercises}
            dataDisplayStr={(e) => e.name}
            dataSearchStr={(e) => e.name}
            className="flex-1 min-w-0"
            placeholder={p.placeholder}
            noResultsText={t.workout_no_matching_exercise}
            onSelect={(e) => {
                if (!e) {
                    return;
                }
                setQuery(null);
                p.onPick(e);
            }}
        />
    );
}
