import {useEffect, useRef, useState, useCallback, useId} from 'preact/hooks';
import {usePlacedList} from '../hooks/usePlacedList';
import {useDebouncedCallback} from '../hooks/useDebounce';

type FuzzySearchProps<T> = {
    data: T[];
    dataDisplayStr: (item: T) => string;
    dataSearchStr: (item: T) => string;
    query: string;
    onSelect: (item: T | null) => void;
    onQueryChange?: (query: string) => void;
    placeholder?: string;
    // Visible label shown above the input.
    label?: string;
    // Accessible name for the input when there's no visible label, or the visible one isn't descriptive.
    // Defaults to the label, then the placeholder.
    ariaLabel?: string;
    className?: string;
    noResultsText?: string;
    autofocus?: boolean;
    // Marks the input as rejected; pair with errorId pointing at its FieldError.
    invalid?: boolean;
    errorId?: string;
};

export function FuzzySearch<T>(p: FuzzySearchProps<T>) {
    const {
        data,
        dataDisplayStr,
        dataSearchStr,
        onSelect,
        onQueryChange,
        query,
        placeholder = '',
        label,
        ariaLabel,
        noResultsText = 'No Results',
        className,
        autofocus,
    } = p;

    const containerRef = useRef<HTMLDivElement | null>(null);
    const inputRef = useRef<HTMLInputElement | null>(null);
    const listRef = useRef<HTMLUListElement | null>(null);

    const baseId = useId();
    const listboxId = `${baseId}-listbox`;
    const optionId = (i: number) => `${baseId}-option-${i}`;
    const inputId = `${baseId}-input`;

    const [open, setOpen] = useState<boolean>(false);
    const listStyle = usePlacedList(open, inputRef);
    const [selectedIndex, setSelectedIndex] = useState<number | null>(null);
    const [matches, setMatches] = useState<T[] | null>(null);

    const doSearch = useCallback(
        (search: string) => {
            if (!search) {
                setMatches(null);
                setOpen(false);
                setSelectedIndex(null);
            } else {
                const m = data.filter((item) => dataSearchStr(item).toLowerCase().includes(search.toLowerCase()));

                if (m && m.length > 0) {
                    setSelectedIndex(0);
                }
                setMatches(m);
                setOpen(document.activeElement === inputRef.current);
            }
        },
        [data, dataSearchStr]
    );

    const [debounceSearch, abortDebounce] = useDebouncedCallback(doSearch, 300);

    useEffect(() => {
        if (autofocus) {
            inputRef.current?.focus();
        }
    }, [autofocus]);

    useEffect(() => {
        if (listRef.current && matches && matches.length > 0 && selectedIndex !== null) {
            const selectedItem = listRef.current.children[selectedIndex] as HTMLUListElement;
            if (selectedItem) {
                listRef.current.scrollTo({
                    top: selectedItem.offsetTop - (listRef.current.clientHeight - selectedItem.offsetHeight) / 2,
                    behavior: 'smooth',
                });
            }
        }
    }, [selectedIndex, matches]);

    const doSelect = (item: T | null) => {
        if (!item) {
            onSelect(null);
            return;
        }
        if (onQueryChange) {
            onQueryChange(dataSearchStr(item));
        }
        setMatches(null);
        setOpen(false);
        setSelectedIndex(null);
        onSelect(item);
    };

    const onFocusOut = (event: FocusEvent) => {
        const next = event.relatedTarget as HTMLElement | null;

        if (next && containerRef?.current?.contains(next)) {
            return;
        }

        abortDebounce();

        if (open) {
            setOpen(false);
        }
    };

    const openOnFocusIn = () => {
        // prevent tabbing into the textbox selecting all the text
        if (inputRef.current && inputRef.current.selectionEnd !== null && inputRef.current.selectionStart !== null) {
            if (inputRef.current.selectionEnd - inputRef.current.selectionStart > 1) {
                inputRef.current.setSelectionRange(inputRef.current.value.length, inputRef.current.value.length);
            }
        }
    };

    const onKeyDown = (event: KeyboardEvent) => {
        if (event.key === 'Escape') {
            if (open) {
                event.preventDefault();
                setOpen(false);
            }
        } else if (event.key === 'Enter') {
            event.preventDefault();
            if (!open) {
                doSelect(null);
            } else if (selectedIndex === null) {
                setOpen(false);
            } else if (!matches || matches.length === 0) {
                setOpen(false);
            } else if (selectedIndex >= 0 && selectedIndex < matches.length) {
                doSelect(matches[selectedIndex]);
            }
            return;
        }
        if (!open || matches === null || matches.length === 0) {
            return;
        }
        if (event.key === 'ArrowDown') {
            event.preventDefault();
            if (selectedIndex === null) {
                setSelectedIndex(0);
            } else {
                setSelectedIndex((selectedIndex + 1) % matches.length);
            }
        } else if (event.key === 'ArrowUp') {
            event.preventDefault();
            if (selectedIndex === null) {
                setSelectedIndex(0);
            } else {
                setSelectedIndex((selectedIndex - 1 + matches.length) % matches.length);
            }
        } else if (event.key === 'Tab') {
            event.preventDefault();

            if (selectedIndex === null) {
                setSelectedIndex(0);
            } else if (event.shiftKey) {
                setSelectedIndex((selectedIndex - 1 + matches.length) % matches.length);
            } else {
                setSelectedIndex((selectedIndex + 1) % matches.length);
            }
        }
    };

    const field = (
        <div ref={containerRef} class={className} onFocusOut={onFocusOut}>
            <input
                id={inputId}
                class="w-full"
                ref={inputRef}
                type="text"
                placeholder={placeholder}
                aria-label={ariaLabel ?? (label ? undefined : placeholder)}
                value={query}
                role="combobox"
                aria-expanded={open}
                aria-controls={listboxId}
                aria-autocomplete="list"
                aria-invalid={p.invalid || undefined}
                aria-describedby={p.invalid ? p.errorId : undefined}
                aria-activedescendant={open && selectedIndex !== null ? optionId(selectedIndex) : undefined}
                onInput={(e) => {
                    const val = (e.target as HTMLInputElement).value;
                    // The shown matches are for the old text until the debounced search runs;
                    // drop the selection so Enter cannot pick one of them.
                    setSelectedIndex(null);
                    debounceSearch(val);
                    if (p.onQueryChange) {
                        p.onQueryChange(val);
                    }
                }}
                onKeyDown={onKeyDown}
                onFocusIn={openOnFocusIn}
            />
            {open && (
                <ul
                    ref={listRef}
                    id={listboxId}
                    role="listbox"
                    class="fixed z-50 overflow-y-auto overflow-x-hidden rounded-sm shadow-lg"
                    style={listStyle}
                    onMouseDown={(e) => e.preventDefault()}
                >
                    {matches && matches.length > 0 ? (
                        matches.map((item, i) => {
                            const key = dataDisplayStr(item);
                            return (
                                <li
                                    tabindex={-1}
                                    id={optionId(i)}
                                    role="option"
                                    aria-selected={selectedIndex === i}
                                    key={key}
                                    class={`${selectedIndex === i ? 'bg-c-surface-container-5' : 'bg-c-surface-container-3'}  p-2 hover:bg-c-surface-container-5 cursor-pointer word-break-word`}
                                    onClick={() => doSelect(item)}
                                >
                                    {key}
                                </li>
                            );
                        })
                    ) : (
                        <li role="presentation" class="bg-c-surface-container-3 p-2">
                            <small>{noResultsText}</small>
                        </li>
                    )}
                </ul>
            )}
        </div>
    );

    if (!label) {
        return field;
    }

    return (
        <div className="flex flex-col gap-1">
            <label htmlFor={inputId}>{label}</label>
            {field}
        </div>
    );
}
