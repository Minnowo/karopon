import {messages as t} from '@i18n';

export const SOUND_OPTIONS: Array<{value: string; label: string}> = [
    {value: 'none', label: t.comp_sound_none},
    {value: 'chime', label: t.comp_sound_chime},
    {value: 'beep', label: t.comp_sound_beep},
    {value: 'ding', label: t.comp_sound_ding},
];

let sharedCtx: AudioContext | null = null;

const getAudioContext = (): AudioContext | null => {
    try {
        if (!sharedCtx) {
            sharedCtx = new AudioContext();
        }
        return sharedCtx;
    } catch {
        return null;
    }
};

export const UnlockAudioContext = (): void => {
    const ctx = getAudioContext();

    if (ctx && ctx.state === 'suspended') {
        ctx.resume().catch(() => {
            // ignore - still locked, will retry on the next interaction
        });
    }
};

const playTone = (ctx: AudioContext, startTime: number, freq: number, duration: number) => {
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();

    osc.frequency.value = freq;
    osc.connect(gain);
    gain.connect(ctx.destination);

    gain.gain.setValueAtTime(0.0001, startTime);
    gain.gain.exponentialRampToValueAtTime(0.2, startTime + 0.02);
    gain.gain.exponentialRampToValueAtTime(0.0001, startTime + duration);

    osc.start(startTime);
    osc.stop(startTime + duration);
};

const playSound = (ctx: AudioContext, sound: string): void => {
    const now = ctx.currentTime;

    switch (sound) {
        case 'chime':
            playTone(ctx, now, 660, 0.25);
            playTone(ctx, now + 0.15, 990, 0.3);
            break;
        case 'beep':
            playTone(ctx, now, 880, 0.15);
            break;
        case 'ding':
            playTone(ctx, now, 1320, 0.5);
            break;
    }
};

export const PlayReminderSound = (sound: string): void => {
    if (sound === 'none' || sound === '') {
        return;
    }

    try {
        const ctx = getAudioContext();

        if (!ctx) {
            return;
        }

        if (ctx.state === 'running') {
            playSound(ctx, sound);
            return;
        }

        // Audio stays locked until the user interacts with the page. Tones queued on a locked
        // context all play late, on the first tap, so they're dropped unless this call is part of
        // that tap (like the preview button or starting a workout), which can unlock it now.
        if (navigator.userActivation?.isActive) {
            ctx.resume()
                .then(() => playSound(ctx, sound))
                .catch(() => {
                    // ignore - still locked
                });
        }
    } catch {
        // ignore
    }
};
