import {useEffect} from 'preact/hooks';
import {PlayReminderSound} from '../../utils/sound';
import {CueEvent, RunStep} from './run_state';
import {CueSettings} from './structure';
import {SpokenUnit} from '../../utils/workout_units';
import {messages as t} from '@i18n';
import {LOCALE} from '../../i18n/locale';

// e.g. "Push-ups, 12 reps" or "Squat, 8 reps, 60 kg".
const spokenStep = (st: RunStep): string => {
    const target = st.target;
    if (st.between) {
        return t.workout_cue_starts_in(st.name, target.seconds);
    }
    switch (st.kind) {
        case 'timed':
            return t.workout_cue_timed(st.name, target.seconds);
        case 'reps':
            return t.workout_cue_reps(st.name, target.reps);
        case 'weighted':
            return t.workout_cue_weighted(st.name, target.reps, target.weight, SpokenUnit(target.unit, target.weight));
        case 'distance':
            return t.workout_cue_distance(st.name, target.distance, SpokenUnit(target.unit, target.distance));
    }
};

const setName = (st: RunStep): string => st.set_name || t.workout_set_default(st.set + 1);

// interrupt drops anything still being said, so the new line is on time.
const speak = (text: string, interrupt: boolean): void => {
    if (window.AndroidTts) {
        window.AndroidTts.setLanguage?.(LOCALE);
        window.AndroidTts.speak(text, interrupt);
        return;
    }
    if (!('speechSynthesis' in window)) {
        return;
    }
    if (interrupt) {
        speechSynthesis.cancel();
    }
    const utterance = new SpeechSynthesisUtterance(text);
    utterance.lang = LOCALE;
    speechSynthesis.speak(utterance);
};

export const StopSpeaking = (): void => {
    if (window.AndroidTts) {
        window.AndroidTts.stop();
        return;
    }
    if ('speechSynthesis' in window) {
        speechSynthesis.cancel();
    }
};

// The one place run events become sound, as the workout's cue settings allow.
export const Cue = (e: CueEvent, cues: CueSettings): void => {
    switch (e.type) {
        case 'next':
            if (cues.sayNext) {
                speak(t.workout_cue_next(e.next.name), true);
            }
            break;
        case 'countdown':
            if (cues.beeps) {
                PlayReminderSound('beep');
            }
            if (cues.sayCountdown) {
                speak(String(e.secondsLeft), false);
            }
            break;
        case 'start':
        case 'step': {
            if (cues.beeps) {
                PlayReminderSound('chime');
            }
            const lines: string[] = [];
            if (e.type === 'start' && cues.sayStep) {
                lines.push(t.workout_cue_begin);
            }
            if (e.type === 'step' && e.setEnded && cues.saySetEnd) {
                lines.push(t.workout_cue_set_complete(setName(e.setEnded)));
            }
            if (e.type === 'step' && e.setStarted && cues.saySetStart) {
                lines.push(t.workout_cue_set_starting(setName(e.step)));
            }
            if (cues.sayStep) {
                lines.push(spokenStep(e.step));
            }
            if (e.step.between && e.next && cues.sayNext) {
                lines.push(t.workout_cue_next(e.next.name));
            }
            if (lines.length > 0) {
                speak(lines.join('. '), true);
            }
            break;
        }
        case 'done': {
            if (cues.beeps) {
                PlayReminderSound('ding');
            }
            const lines: string[] = [];
            if (cues.saySetEnd) {
                lines.push(t.workout_cue_set_complete(setName(e.last)));
            }
            if (cues.sayDone) {
                lines.push(t.workout_complete);
            }
            if (lines.length > 0) {
                speak(lines.join('. '), true);
            }
            break;
        }
    }
};

// Keeps the screen on while active. Does nothing where unsupported.
export const useWakeLock = (active: boolean): void => {
    useEffect(() => {
        if (!active || !('wakeLock' in navigator)) {
            return;
        }

        let lock: WakeLockSentinel | null = null;
        let released = false;

        const request = () => {
            navigator.wakeLock
                .request('screen')
                .then((l) => {
                    if (released) {
                        l.release().catch(() => {});
                    } else {
                        lock = l;
                    }
                })
                .catch(() => {});
        };

        // The browser drops the lock when the tab is hidden.
        const onVisible = () => {
            if (document.visibilityState === 'visible') {
                request();
            }
        };

        request();
        document.addEventListener('visibilitychange', onVisible);

        return () => {
            released = true;
            document.removeEventListener('visibilitychange', onVisible);
            lock?.release().catch(() => {});
        };
    }, [active]);
};
