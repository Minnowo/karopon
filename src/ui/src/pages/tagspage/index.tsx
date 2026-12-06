import {useCallback, useLayoutEffect, useMemo, useState} from 'preact/hooks';
import {RefreshOnUnauthorized} from '../../utils/error';
import {BaseState} from '../../state/basestate';
import {
    ApiError,
    ApiGetUserTags,
    ApiNewUserTag,
    ApiDeleteUserTag,
    ApiUpdateUserTag,
    ApiSetUserTagColors,
    ApiDeleteUserTagColors,
} from '../../api/api';
import {TblUserTag, TblUserTagColor} from '../../api/types';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {TagToString} from '../../utils/tags';
import {DropdownButton} from '../../components/drop_down_button';
import {LoadMore, useListPaging} from '../../components/load_more';
import {TagColorPanel} from './tag_color_panel';
import {AddTagPanel} from './add_tag_panel';
import {messages as t} from '@i18n';

export const TagsPage = (state: BaseState) => {
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);
    const [search, setSearch] = useState('');
    const [allTags, setAllTags] = useState<TblUserTag[]>([]);

    const [showNewTag, setShowNewTag] = useState(false);
    const [showColorPanel, setShowColorPanel] = useState(false);

    const [editingTag, setEditingTag] = useState<TblUserTag | null>(null);

    const handleErr = useCallback(
        (e: unknown) => {
            if (e instanceof ApiError) {
                setErrorMsg(e);
                if (e.isUnauthorizedError()) {
                    state.doRefresh();
                }
            } else if (e instanceof Error) {
                setErrorMsg(e);
            } else {
                setErrorMsg(t.error_unknown(e));
            }
        },
        [state.doRefresh]
    );

    useLayoutEffect(() => {
        ApiGetUserTags()
            .then((tags: TblUserTag[]) => setAllTags(tags))
            .catch(handleErr);
    }, [handleErr]);

    const filteredTags = useMemo(() => {
        const q = search.toLowerCase();
        if (!q) {
            return allTags;
        }
        return allTags.filter((item) => item.namespace.toLowerCase().includes(q) || item.name.toLowerCase().includes(q));
    }, [allTags, search]);
    const paging = useListPaging({total: filteredTags.length});

    const deleteTag = (tag: TblUserTag) => {
        if (!confirm(t.tags_delete_confirm(TagToString(tag)))) {
            return;
        }
        ApiDeleteUserTag(tag)
            .then(() => {
                setAllTags((old) => old.filter((item) => !(item.namespace === tag.namespace && item.name === tag.name)));
            })
            .catch(handleErr);
    };

    // createTag and saveEdit reject with the API error so the form can show it.
    const createTag = (ns: string, nm: string): Promise<void> => {
        return ApiNewUserTag({namespace: ns, name: nm})
            .then((tag) => {
                setAllTags((old) => [...old, tag].sort((a, b) => TagToString(a).localeCompare(TagToString(b))));
                setShowNewTag(false);
                setErrorMsg(null);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    const saveEdit = (tag: TblUserTag, ns: string, nm: string, merge: boolean): Promise<void> => {
        if (tag.namespace === ns && tag.name === nm) {
            // no actual update to perform
            setEditingTag(null);
            setErrorMsg(null);
            return Promise.resolve();
        }
        return ApiUpdateUserTag(tag, ns, nm, merge)
            .then(() => {
                if (merge) {
                    // The old tag is deleted server-side; its usages moved onto the existing tag at (ns, nm).
                    setAllTags((old) => old.filter((item) => !(item.namespace === tag.namespace && item.name === tag.name)));
                } else {
                    setAllTags((old) =>
                        old
                            .map((item) =>
                                item.namespace === tag.namespace && item.name === tag.name ? {namespace: ns, name: nm} : item
                            )
                            .sort((a, b) => TagToString(a).localeCompare(TagToString(b)))
                    );
                }

                state.setTimespans((old) =>
                    old.map((ts) => {
                        if (merge) {
                            const hasNewTag = ts.tags.some((item) => item.namespace === ns && item.name === nm);
                            if (hasNewTag) {
                                ts.tags = ts.tags.filter((item) => !(item.namespace === tag.namespace && item.name === tag.name));
                                return ts;
                            }
                        }
                        for (const item of ts.tags) {
                            if (item.namespace === tag.namespace && item.name === tag.name) {
                                item.namespace = ns;
                                item.name = nm;
                            }
                        }
                        return ts;
                    })
                );

                setEditingTag(null);
                setErrorMsg(null);
            })
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    // updateTagColors saves the colors. It rejects with the API error so the dialog can show it.
    const updateTagColors = (newTagColors: Record<string, string>): Promise<void> => {
        const toSet: TblUserTagColor[] = [];
        const toDelete: string[] = [];

        for (const ns of state.namespaces) {
            const item = (newTagColors[ns] ?? '').trim();
            const saved = state.tagColors.find((c) => c.namespace === ns)?.color;
            if (item === '' && saved !== undefined) {
                toDelete.push(ns);
            } else if (item !== '' && item !== saved) {
                toSet.push({user_id: state.user.id, namespace: ns, color: item});
            }
        }

        const ops: Array<Promise<void>> = [];

        if (toSet.length > 0) {
            ops.push(
                ApiSetUserTagColors(toSet).then(() =>
                    state.setTagColors((old) => {
                        const filtered = old!.filter((c) => !toSet.some((s) => s.namespace === c.namespace));
                        return [...filtered, ...toSet];
                    })
                )
            );
        }

        if (toDelete.length > 0) {
            ops.push(
                ApiDeleteUserTagColors(toDelete).then(() =>
                    state.setTagColors((old) => old!.filter((c) => !toDelete.includes(c.namespace)))
                )
            );
        }

        return Promise.all(ops)
            .then(() => setShowColorPanel(false))
            .catch(RefreshOnUnauthorized(state.doRefresh));
    };

    return (
        <>
            <div className="w-full flex justify-evenly my-4">
                <button
                    onClick={() => {
                        setShowNewTag(true);
                        setErrorMsg(null);
                    }}
                >
                    {t.tags_new}
                </button>
                <button onClick={() => setShowColorPanel(true)}>{t.tags_colors}</button>
            </div>

            <ErrorDiv errorMsg={errorMsg} />

            {showNewTag && <AddTagPanel onCreate={createTag} onCancel={() => setShowNewTag(false)} />}

            {showColorPanel && (
                <TagColorPanel
                    namespaces={state.namespaces}
                    tagColors={state.tagColors}
                    onUpdate={updateTagColors}
                    onCancel={() => setShowColorPanel(false)}
                />
            )}

            <div className="flex gap-2 mb-4">
                <input
                    type="text"
                    className="flex-1 px-2 py-1"
                    placeholder={t.tags_search_placeholder}
                    aria-label={t.tags_search_label}
                    value={search}
                    onInput={(e) => setSearch(e.currentTarget.value)}
                />
            </div>

            {editingTag !== null && (
                <AddTagPanel
                    key={TagToString(editingTag)}
                    initialNamespace={editingTag.namespace}
                    initialName={editingTag.name}
                    title={t.tags_edit}
                    submitLabel={t.common_save}
                    showMergeOption
                    onCreate={(ns, nm, merge) => saveEdit(editingTag, ns, nm, merge)}
                    onCancel={() => {
                        setEditingTag(null);
                        setErrorMsg(null);
                    }}
                />
            )}

            <div ref={paging.listRef} className="flex flex-col gap-2">
                {filteredTags.length === 0 ? (
                    <p>{allTags.length === 0 ? t.tags_none : t.tags_no_match}</p>
                ) : (
                    filteredTags.slice(0, paging.shown).map((tag: TblUserTag) => {
                        const tagStr = TagToString(tag);
                        return (
                            <div key={tagStr} className="surface-1 flex items-center gap-2">
                                <span className="flex-1 min-w-0 word-break-word">{tagStr}</span>
                                <DropdownButton
                                    ariaLabel={t.common_actions_for(tagStr)}
                                    actions={[
                                        {label: t.common_edit, onClick: () => setEditingTag(tag)},
                                        {label: t.common_delete, dangerous: true, onClick: () => deleteTag(tag)},
                                    ]}
                                />
                            </div>
                        );
                    })
                )}
            </div>

            <LoadMore paging={paging} itemsName={t.tags_items_name} order="alphabetical" />
        </>
    );
};
