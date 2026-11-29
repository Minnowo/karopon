import {Dispatch, StateUpdater, useState} from 'preact/hooks';
import {ActivityWithTag, UpdateUserActivityRequest} from '../../api/types';
import {DropdownButton} from '../../components/drop_down_button';
import {TagChip} from '../../components/tag_chip';
import {AddActivityPanel} from './add_activity_panel';

type ActivityEditPanelProps = {
    namespaces: string[];
    setNamespaces: Dispatch<StateUpdater<string[]>>;
    tagColors?: Map<string, string>;
    activityWithTag: ActivityWithTag;
    updateActivity: (req: UpdateUserActivityRequest) => Promise<void>;
    deleteActivity: (activityWithTag: ActivityWithTag) => void;
};

export function ActivityEditPanel({
    namespaces,
    setNamespaces,
    tagColors,
    activityWithTag,
    updateActivity,
    deleteActivity,
}: ActivityEditPanelProps) {
    const [showEdit, setShowEdit] = useState(false);
    const {activity, tag} = activityWithTag;

    return (
        <>
            <div className="w-full surface-1 flex items-center gap-2">
                <div className="flex-1 min-w-0 flex flex-col gap-1">
                    <div className="flex items-center gap-2 flex-wrap">
                        <h2 className="min-w-0 word-break-word">{activity.name}</h2>
                        <TagChip tag={tag} color={tagColors?.get(tag.namespace)} />
                    </div>
                    <small className="word-break-word">
                        {activity.duration} min{activity.note ? ` - ${activity.note}` : ''}
                    </small>
                </div>
                <DropdownButton
                    ariaLabel={`Actions for ${activity.name}`}
                    actions={[
                        {label: 'Edit', onClick: () => setShowEdit(true)},
                        {label: 'Delete', dangerous: true, onClick: () => deleteActivity(activityWithTag)},
                    ]}
                />
            </div>
            {showEdit && (
                <AddActivityPanel
                    namespaces={namespaces}
                    setNamespaces={setNamespaces}
                    tagColors={tagColors}
                    title="Edit Break Activity"
                    submitLabel="Save"
                    initial={{
                        name: activity.name,
                        tag_namespace: tag.namespace,
                        tag_name: tag.name,
                        duration: activity.duration,
                        note: activity.note,
                    }}
                    onCreate={(req) => updateActivity({id: activity.id, ...req}).then(() => setShowEdit(false))}
                    onCancel={() => setShowEdit(false)}
                />
            )}
        </>
    );
}
