import {Dispatch, StateUpdater, useCallback, useEffect, useId, useMemo, useRef, useState} from 'preact/hooks';
import {TblUserTag} from '../api/types';
import {HasNamespace, TagIsValid, SplitTag, TagToString, FmtTagColor} from '../utils/tags';
import {useDebouncedCallback} from '../hooks/useDebounce';
import {ApiGetUserNamespacesTags} from '../api/api';
import {TagChip} from './tag_chip';
import {usePlacedList} from '../hooks/usePlacedList';
import {messages as t} from '@i18n';

type TagInputProps = {
    namespaces: string[];
    setNamespaces: Dispatch<StateUpdater<string[]>>;
    thisTags: TblUserTag[];
    onChange: (tags: TblUserTag[]) => void;
    placeholder?: string;
    // Visible label shown above the input.
    label?: string;
    // Accessible name for the input when there's no visible label, or the visible one isn't descriptive.
    // Defaults to the label, then the placeholder.
    ariaLabel?: string;
    disabled?: boolean;
    onSearchError?: (err: unknown) => void;
    className?: string;
    tagColors?: Map<string, string>;
    id?: string;
    // Leaves the text box and the chips' remove buttons out of the Tab order.
    skipTab?: boolean;
    // Marks the text box as rejected; pair with errorId pointing at its FieldError.
    invalid?: boolean;
    errorId?: string;
};

export function TagInput({
    namespaces,
    setNamespaces,
    thisTags,
    onChange,
    placeholder = t.comp_tag_input_placeholder,
    label = undefined,
    ariaLabel = undefined,
    disabled = false,
    onSearchError = undefined,
    className = '',
    tagColors = undefined,
    id = undefined,
    skipTab = false,
    invalid = false,
    errorId = undefined,
}: TagInputProps) {
    const [input, setInput] = useState('');
    const [open, setOpen] = useState<boolean>(false);
    const [selectedIndex, setSelectedIndex] = useState<number>(0);
    const [tagSearch, setTagSearch] = useState<TblUserTag[]>(namespaces.map((n) => ({namespace: n, name: ''})));

    const containerRef = useRef<HTMLDivElement>(null);
    const listRef = useRef<HTMLUListElement>(null);
    const inputRef = useRef<HTMLInputElement>(null);

    const baseId = useId();
    const listboxId = `${baseId}-listbox`;
    const optionId = (i: number) => `${baseId}-option-${i}`;
    const inputId = id ?? `${baseId}-input`;

    const [hasNamespace, showCreateButton] = useMemo((): [boolean, boolean] => {
        const a = HasNamespace(input);
        const b = input.trim().length > 0 && (TagIsValid(input) || (!a && !namespaces.includes(input)));

        return [a, b];
    }, [input, namespaces]);

    const listOpen = open && (showCreateButton || (tagSearch && tagSearch.length > 0));
    const listStyle = usePlacedList(listOpen, inputRef);

    useEffect(() => {
        if (listRef.current && (tagSearch.length > 0 || showCreateButton)) {
            const selectedItem = listRef.current.children[selectedIndex] as HTMLUListElement;

            if (selectedItem) {
                listRef.current.scrollTo({
                    top: selectedItem.offsetTop - (listRef.current.clientHeight - selectedItem.offsetHeight) / 2,
                    behavior: 'smooth',
                });
            }
        }
    }, [selectedIndex, tagSearch, showCreateButton]);

    const searchTag = useCallback(
        (searchTagStr: string) => {
            const tag2Search = SplitTag(searchTagStr);

            if (tag2Search.namespace === '') {
                // If there is no namespace, the user is still typing it.
                // We want to search the namespaces.
                setTagSearch(
                    namespaces
                        .filter((ns) => ns.startsWith(tag2Search.name))
                        .map((ns) => {
                            return {
                                namespace: ns,
                                name: '',
                            } as TblUserTag;
                        })
                );
            } else {
                ApiGetUserNamespacesTags(tag2Search.namespace, tag2Search.name)
                    .then((foundTags: TblUserTag[]) => setTagSearch(foundTags))
                    .catch(onSearchError);
            }
        },
        [namespaces, onSearchError]
    );

    const [debounceSearch, cancelDebounce] = useDebouncedCallback(searchTag, 400);

    const addTag = (raw: string) => {
        const tag = SplitTag(raw.trim());

        if (!tag.namespace || !tag.name) {
            return;
        }

        // If the user types a tag that's already in the list.
        // Remove it from the tag list.
        const filteredTags = thisTags.filter((x) => x.namespace !== tag.namespace || x.name !== tag.name);

        if (filteredTags.length === thisTags.length) {
            if (!namespaces.includes(tag.namespace)) {
                setNamespaces([tag.namespace, ...namespaces].sort());
            }
            onChange([...thisTags, tag]);
        } else {
            onChange(filteredTags);
        }

        setInput('');
        searchTag('');
        setSelectedIndex(0);
    };

    const TryAddTag = (tag: string) => {
        if (TagIsValid(tag)) {
            addTag(tag);
        } else {
            setInput(tag);
            searchTag(tag);
            setSelectedIndex(0);
        }
    };

    const removeTag = (index: number) => {
        onChange(thisTags.filter((_, i) => i !== index));
    };

    const onFocusOut = (event: FocusEvent) => {
        const next = event.relatedTarget as HTMLElement | null;

        if (next && containerRef?.current?.contains(next)) {
            return;
        }

        cancelDebounce();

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
        setOpen(true);
    };

    const moveSelection = (delta: number) => {
        const n = (showCreateButton ? 1 : 0) + tagSearch.length;
        setSelectedIndex((selectedIndex + delta + n) % n);
    };

    const createButtonClick = () => {
        if (!hasNamespace) {
            const newNamespace = `${input}:`;
            setInput(newNamespace);
            searchTag(newNamespace);
            setSelectedIndex(0);
        } else {
            addTag(input);
        }
    };

    const onKeyDown = (event: KeyboardEvent) => {
        if (disabled) {
            return;
        }

        switch (event.key) {
            case 'Backspace': {
                if (input !== '' || thisTags.length === 0) {
                    return;
                }
                event.preventDefault();
                const ta = thisTags[thisTags.length - 1];
                removeTag(thisTags.length - 1);
                setInput(TagToString(ta));
                return;
            }
            case 'Escape':
                // Only take the Escape while the list is open, so a dialog around this closes on the next one.
                if (listOpen) {
                    event.preventDefault();
                    setOpen(false);
                }
                return;

            case 'Enter': {
                event.preventDefault();

                if (open) {
                    const index = selectedIndex + (showCreateButton ? -1 : 0);

                    if (index >= 0 && index < tagSearch.length) {
                        const tag = tagSearch[index];
                        TryAddTag(TagToString(tag));
                    } else if (index === -1) {
                        createButtonClick();
                    }
                } else if (TagIsValid(input)) {
                    addTag(input);
                }
                return;
            }

            case 'ArrowDown':
                if (open) {
                    event.preventDefault();
                    moveSelection(1);
                }
                return;

            case 'ArrowUp':
                if (open) {
                    event.preventDefault();
                    moveSelection(-1);
                }
                return;

            case 'Tab':
                if (open) {
                    event.preventDefault();
                    moveSelection(event.shiftKey ? -1 : 1);
                }
                return;
        }
    };

    const field = (
        <div
            ref={containerRef}
            onFocusOut={onFocusOut}
            className={`w-full flex flex-wrap items-center gap-1 text-sm ${className === undefined ? '' : className}`}
        >
            {thisTags.map((tag, i) => (
                <TagChip
                    key={TagToString(tag)}
                    tag={tag}
                    onRemove={() => removeTag(i)}
                    color={FmtTagColor(tagColors?.get(tag.namespace))}
                    removeTabIndex={skipTab ? -1 : undefined}
                />
            ))}

            <div className="relative w-full">
                <input
                    ref={inputRef}
                    id={inputId}
                    tabIndex={skipTab ? -1 : undefined}
                    className="flex-1 w-full min-w-[6ch]"
                    value={input}
                    disabled={disabled}
                    placeholder={placeholder}
                    aria-label={ariaLabel ?? (label ? undefined : placeholder)}
                    role="combobox"
                    aria-expanded={listOpen}
                    aria-controls={listboxId}
                    aria-autocomplete="list"
                    aria-invalid={invalid || undefined}
                    aria-describedby={invalid ? errorId : undefined}
                    aria-activedescendant={listOpen ? optionId(selectedIndex) : undefined}
                    onInput={(e) => {
                        const newVal = (e.target as HTMLInputElement).value;
                        setInput(newVal);
                        debounceSearch(newVal);
                    }}
                    onKeyDown={onKeyDown}
                    onFocusIn={openOnFocusIn}
                />

                {listOpen && (
                    <ul
                        ref={listRef}
                        id={listboxId}
                        role="listbox"
                        class="fixed z-50 overflow-y-auto overflow-x-hidden rounded-sm shadow-lg"
                        style={listStyle}
                        onMouseDown={(e) => e.preventDefault()}
                    >
                        {showCreateButton && (
                            <li
                                tabindex={-1}
                                id={optionId(0)}
                                role="option"
                                aria-selected={selectedIndex === 0}
                                class={`${selectedIndex === 0 ? 'bg-c-surface-container-5' : 'bg-c-surface-container-3'} p-2 hover:bg-c-surface-container-5 cursor-pointer word-break-word`}
                                onClick={() => {
                                    createButtonClick();
                                    inputRef.current?.focus();
                                }}
                            >
                                <strong className="text-c-success">
                                    {hasNamespace ? t.comp_tag_input_new_tag : t.comp_tag_input_new_namespace}
                                </strong>{' '}
                                {input}
                            </li>
                        )}

                        {tagSearch &&
                            tagSearch.length > 0 &&
                            tagSearch.map((item, i) => {
                                const tagStr = `${item.namespace}:${item.name}`;
                                const thisIndex = (showCreateButton ? -1 : 0) + selectedIndex;
                                const isSelected = thisIndex === i;
                                const color = isSelected ? 'bg-c-surface-container-5' : 'bg-c-surface-container-3';
                                const flatIndex = i + (showCreateButton ? 1 : 0);
                                return (
                                    <li
                                        tabindex={-1}
                                        id={optionId(flatIndex)}
                                        role="option"
                                        aria-selected={isSelected}
                                        key={tagStr}
                                        class={`${color} p-2 hover:bg-c-surface-container-5 cursor-pointer word-break-word`}
                                        onClick={() => {
                                            TryAddTag(tagStr);
                                            inputRef.current?.focus();
                                        }}
                                    >
                                        {tagStr}
                                    </li>
                                );
                            })}
                    </ul>
                )}
            </div>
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
