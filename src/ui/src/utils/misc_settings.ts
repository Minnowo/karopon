// Reads and writes the user's misc_settings, a JSON object of client-only settings kept on the server.

// Settings stored in misc_settings. Unknown keys are kept as they are when one setting changes.
export type MiscSettings = {
    // Stopped timers older than this many hours show their tags read-only. 0 turns it off.
    lock_timers_after_hours: number;
};

const DEFAULT_MISC_SETTINGS: MiscSettings = {
    lock_timers_after_hours: 0,
};

// parseObject returns raw as a plain object, or an empty one if it isn't a JSON object.
function parseObject(raw: string): Record<string, unknown> {
    try {
        const v: unknown = JSON.parse(raw);
        if (v !== null && typeof v === 'object' && !Array.isArray(v)) {
            return v as Record<string, unknown>;
        }
    } catch {
        // Treated as empty: the server only stores valid JSON, but it may not be an object.
    }
    return {};
}

// ParseMiscSettings reads raw, falling back to the default for anything missing, malformed or out of range.
export function ParseMiscSettings(raw: string): MiscSettings {
    const obj = parseObject(raw);
    const out: MiscSettings = {...DEFAULT_MISC_SETTINGS};

    const hours = obj.lock_timers_after_hours;
    if (typeof hours === 'number' && Number.isFinite(hours) && hours > 0) {
        out.lock_timers_after_hours = hours;
    }

    return out;
}

// SetMiscSetting returns raw with key set to value, keeping every other key.
export function SetMiscSetting<K extends keyof MiscSettings>(raw: string, key: K, value: MiscSettings[K]): string {
    const obj = parseObject(raw);
    obj[key] = value;
    return JSON.stringify(obj);
}
