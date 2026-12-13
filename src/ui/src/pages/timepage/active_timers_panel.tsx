import {Dispatch, StateUpdater} from 'preact/hooks';
import {TaggedTimespan, TblUserTimespan, UserTimeFormat} from '../../api/types';
import {TimerPanel} from './timer_panel';

type ActiveTimerPanelProps = {
    timeformat: UserTimeFormat;
    namespaces: string[];
    setNamespaces: Dispatch<StateUpdater<string[]>>;
    tagColors?: Map<string, string>;
    timers: TaggedTimespan[];
    updateTimespan: (timer: TblUserTimespan) => void;
    updateTags: (timer: TaggedTimespan) => void;
    // Saves the tags from the edit dialog; rejects with the API error so the dialog can show it.
    saveTags: (timer: TaggedTimespan) => Promise<void>;
    stopTimer: (timer: TaggedTimespan) => void;
    continueTimer: (timer: TaggedTimespan) => void;
    // Saves an edit; rejects with the API error so the edit dialog can show it.
    saveTimespan: (timer: TblUserTimespan) => Promise<void>;
    deleteTimer: (timer: TaggedTimespan) => void;
};

export const ActiveTimerPanel = ({
    timeformat,
    namespaces,
    setNamespaces,
    tagColors,
    timers,
    updateTimespan,
    updateTags,
    saveTags,
    stopTimer,
    continueTimer,
    saveTimespan,
    deleteTimer,
}: ActiveTimerPanelProps) => {
    if (timers.length <= 0) {
        return;
    }

    return (
        <div className="grid gap-2">
            {timers.map((ts: TaggedTimespan) => (
                <TimerPanel
                    key={ts.timespan.id}
                    timeformat={timeformat}
                    namespaces={namespaces}
                    setNamespaces={setNamespaces}
                    tagColors={tagColors}
                    timer={ts}
                    locked={false}
                    updateTimespan={updateTimespan}
                    updateTags={updateTags}
                    saveTags={saveTags}
                    continueTimer={continueTimer}
                    deleteTimer={deleteTimer}
                    saveTimespan={saveTimespan}
                    stopTimer={stopTimer}
                />
            ))}
        </div>
    );
};
