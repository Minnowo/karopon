import {useEffect, useRef, useState, useCallback, useId} from 'preact/hooks';
import {usePlacedList} from '../hooks/usePlacedList';
import {useDebouncedCallback} from '../hooks/useDebounce';
import {Icon} from './icons';
import {messages as t} from '@i18n';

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
    // Keeps typed text that matches no item. Without it, leaving the field without picking an
    // item puts back the text the caller last set (typing a whole item name counts as a pick).
    allowFreeText?: boolean;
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
        noResultsText = t.comp_select_list_no_results,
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
    // True while the full list was opened from the button, so tapping it does not raise the
    // on-screen keyboard over the list. Typing or tapping the input clears it.
    const [browsing, setBrowsing] = useState<boolean>(false);
    // The text to put back when the user leaves without picking an item: the query as the caller
    // last set it, which is not always the picked name (an "add" box clears itself after a pick).
    const committed = useRef<string>(query);
    const lastTyped = useRef<string | null>(null);
    if (query !== lastTyped.current) {
        committed.current = query;
    }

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
        committed.current = dataSearchStr(item);
        lastTyped.current = null;
        if (onQueryChange) {
            onQueryChange(committed.current);
        }
        setMatches(null);
        setOpen(false);
        setSelectedIndex(null);
        onSelect(item);
    };

    const showAll = () => {
        abortDebounce();
        setMatches(data);
        setSelectedIndex(data.length > 0 ? 0 : null);
        setOpen(true);
    };

    const onFocusOut = (event: FocusEvent) => {
        const next = event.relatedTarget as HTMLElement | null;

        if (next && containerRef?.current?.contains(next)) {
            return;
        }

        abortDebounce();
        setBrowsing(false);

        if (open) {
            setOpen(false);
        }

        if (p.allowFreeText || query === committed.current) {
            return;
        }
        // Typing a whole name counts as picking it, so the user does not have to open the list.
        const typed = query.trim().toLowerCase();
        const exact = data.filter((item) => dataSearchStr(item).toLowerCase() === typed);
        if (typed !== '' && exact.length === 1) {
            doSelect(exact[0]);
            return;
        }
        if (onQueryChange) {
            onQueryChange(committed.current);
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
        if (!open && event.key === 'ArrowDown') {
            event.preventDefault();
            showAll();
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
            <div class="input-like flex flex-row p-0">
                <input
                    id={inputId}
                    class="min-w-0 flex-1 border-none pl-2 pr-0 focus:outline-none"
                    ref={inputRef}
                    type="text"
                    inputMode={browsing ? 'none' : undefined}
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
                        setBrowsing(false);
                        lastTyped.current = val;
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
                    onClick={() => setBrowsing(false)}
                />
                {/* Out of the tab order like the number steppers: from the keyboard, ArrowDown opens the same list. */}
                <button
                    type="button"
                    tabindex={-1}
                    class="select-none border-none bg-transparent px-2 hover:bg-c-surface-container-5"
                    aria-label={t.comp_select_list_show_all(ariaLabel ?? label ?? placeholder)}
                    aria-controls={listboxId}
                    aria-expanded={open}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => {
                        if (open) {
                            setOpen(false);
                            return;
                        }
                        setBrowsing(true);
                        showAll();
                        if (inputRef.current) {
                            // Set before focusing: the re-render that applies browsing comes too late
                            // to stop the keyboard from opening.
                            inputRef.current.inputMode = 'none';
                            inputRef.current.focus();
                        }
                    }}
                >
                    <Icon name="arrowDropDown" size="1lh" />
                </button>
            </div>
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
