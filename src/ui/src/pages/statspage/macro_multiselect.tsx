import {MACRO_NAMES, MacroType, MacroTypeKeys} from './common';

type MacroMultiSelectProps = {
    selected: MacroType[];
    onChange: (selected: MacroType[]) => void;
};

export function MacroMultiSelect({selected, onChange}: MacroMultiSelectProps) {
    const toggle = (m: MacroType) => {
        if (selected.includes(m)) {
            onChange(selected.filter((s) => s !== m));
        } else {
            onChange([...selected, m]);
        }
    };

    return (
        <div className="flex flex-col gap-1">
            {MacroTypeKeys.map((m) => (
                <label key={m} className="flex items-center gap-2 cursor-pointer">
                    <input type="checkbox" checked={selected.includes(m)} onChange={() => toggle(m)} />
                    <span>{MACRO_NAMES[m]}</span>
                </label>
            ))}
        </div>
    );
}
