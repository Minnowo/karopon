// JS interfaces the Android app adds to the webview's window. Undefined in a regular browser.

type AndroidAlarmsBridge = {
    schedule(id: number, whenMillis: number, title: string, body: string, isAlarm: boolean, sound: string): void;
    cancel(id: number): void;
};

// The Android WebView has no speechSynthesis.
type AndroidTtsBridge = {
    speak(text: string, interrupt: boolean): void;
    stop(): void;
    // The voice's language as a BCP 47 tag, such as "ja". Older apps lack it and speak in the
    // system language.
    setLanguage?(tag: string): void;
};

// colors is a JSON object of theme role (e.g. "on-primary") to "#rrggbb".
type AndroidThemeBridge = {
    setColors(colors: string): void;
};

// Whether the app's pull-to-refresh may reload the page.
type AndroidRefreshBridge = {
    setAllowed(allowed: boolean): void;
};

declare global {
    // eslint-disable-next-line @typescript-eslint/consistent-type-definitions -- global augmentation requires interface
    interface Window {
        AndroidAlarms?: AndroidAlarmsBridge;
        AndroidTts?: AndroidTtsBridge;
        AndroidTheme?: AndroidThemeBridge;
        AndroidRefresh?: AndroidRefreshBridge;
    }
}

// The --color-c-* roles the native UI uses: mapped onto its own theme, or for tag colors.
const THEME_ROLES = [
    'primary',
    'on-primary',
    'primary-container',
    'on-primary-container',
    'secondary',
    'on-secondary',
    'secondary-container',
    'on-secondary-container',
    'tertiary',
    'on-tertiary',
    'tertiary-container',
    'on-tertiary-container',
    'error',
    'on-error',
    'error-container',
    'on-error-container',
    'surface',
    'on-surface',
    'on-surface-variant',
    'surface-container-1',
    'surface-container-2',
    'surface-container-3',
    'surface-container-4',
    'surface-dim',
    'surface-bright',
    'outline',
    'outline-variant',
    'inverse-surface',
    'inverse-on-surface',
    'inverse-primary',
    // The palette tag colors can use (--color-c-pink and so on), so native tag chips match.
    ...['pink', 'red', 'yellow', 'green', 'blue'].flatMap((c) => [c, `l-${c}`, `d-${c}`]),
];

// Sends the page's current theme colors to the Android app, if running in it.
export const SyncAndroidTheme = (): void => {
    const bridge = window.AndroidTheme;
    if (!bridge) {
        return;
    }

    // Custom CSS can use any color syntax, so draw each one to get plain sRGB.
    const ctx = document.createElement('canvas').getContext('2d', {willReadFrequently: true});
    if (!ctx) {
        return;
    }

    const style = getComputedStyle(document.documentElement);
    const colors: Record<string, string> = {};

    for (const role of THEME_ROLES) {
        const value = style.getPropertyValue(`--color-c-${role}`).trim();
        if (value === '') {
            continue;
        }

        // An invalid color leaves fillStyle unchanged, so it draws nothing and is skipped.
        ctx.clearRect(0, 0, 1, 1);
        ctx.fillStyle = 'transparent';
        ctx.fillStyle = value;
        ctx.fillRect(0, 0, 1, 1);
        const [r, g, b, a] = ctx.getImageData(0, 0, 1, 1).data;
        if (a === 0) {
            continue;
        }
        colors[role] = `#${[r, g, b].map((x) => x.toString(16).padStart(2, '0')).join('')}`;
    }

    bridge.setColors(JSON.stringify(colors));
};

// Pages with their own unsaved edits; refresh stays off there even when nothing is edited.
const NO_REFRESH_PAGES = ['#settings'];

// WatchAndroidRefresh tells the app when its pull-to-refresh may reload the page: not while a
// dialog is open or on a NO_REFRESH_PAGES page, where a reload would lose what the user typed.
// Does nothing outside the Android app. Returns a function that stops watching.
export const WatchAndroidRefresh = (): (() => void) | undefined => {
    const bridge = window.AndroidRefresh;
    if (!bridge) {
        return undefined;
    }

    let last: boolean | null = null;
    const update = () => {
        const allowed = document.querySelector('dialog[open]') === null && !NO_REFRESH_PAGES.includes(location.hash);
        if (allowed !== last) {
            last = allowed;
            bridge.setAllowed(allowed);
        }
    };

    const observer = new MutationObserver(update);
    observer.observe(document.body, {subtree: true, childList: true, attributes: true, attributeFilter: ['open']});
    window.addEventListener('hashchange', update);
    update();

    return () => {
        observer.disconnect();
        window.removeEventListener('hashchange', update);
    };
};
