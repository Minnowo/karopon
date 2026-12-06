// Copies text to the clipboard and confirms it with a short "Copied" snackbar, which is also
// announced to screen readers.

import {messages as t} from '@i18n';

const SNACKBAR_MS = 2000;
const SNACKBAR_ATTR = 'data-snackbar';

let clearTimer: ReturnType<typeof setTimeout> | undefined;

// The topmost open modal dialog, or the body. Content outside a modal dialog cannot be selected
// and is drawn under it.
const topContainer = (): HTMLElement => {
    const dialogs = document.querySelectorAll<HTMLDialogElement>('dialog[open]');
    return dialogs.length > 0 ? dialogs[dialogs.length - 1] : document.body;
};

const showSnackbar = (message: string): void => {
    const container = topContainer();
    let el = container.querySelector<HTMLElement>(`:scope > [${SNACKBAR_ATTR}]`);
    if (!el) {
        el = document.createElement('div');
        el.setAttribute(SNACKBAR_ATTR, '');
        el.setAttribute('role', 'status');
        el.className =
            'fixed bottom-24 left-1/2 z-50 -translate-x-1/2 rounded-sm bg-c-inverse-surface px-4 py-3 text-c-inverse-on-surface shadow-lg empty:hidden';
        container.appendChild(el);
    }
    const region = el;
    region.textContent = '';
    // Screen readers announce a live region's changes, not its first content, so fill it a tick
    // after it is (re)attached.
    setTimeout(() => {
        region.textContent = message;
    }, 50);
    clearTimeout(clearTimer);
    clearTimer = setTimeout(() => {
        region.textContent = '';
    }, SNACKBAR_MS);
};

const copyWithTextarea = (text: string): void => {
    const focused = document.activeElement as HTMLElement | null;
    const ta = document.createElement('textarea');
    ta.value = text;
    ta.setAttribute('readonly', '');
    ta.className = 'fixed -left-[9999px] top-0';
    topContainer().appendChild(ta);
    ta.select();
    ta.setSelectionRange(0, text.length);
    const ok = document.execCommand('copy');
    ta.remove();
    focused?.focus();
    if (!ok) {
        throw new Error(t.comp_clipboard_refused);
    }
};

// CopyText puts text on the clipboard and shows "Copied", or the reason it failed. The Clipboard
// API only exists on secure origins (https or localhost) and can refuse; then it falls back to
// the older copy command, as for a remote server over plain http.
export const CopyText = async (text: string): Promise<void> => {
    try {
        try {
            if (!navigator.clipboard) {
                throw new Error('no Clipboard API');
            }
            await navigator.clipboard.writeText(text);
        } catch {
            copyWithTextarea(text);
        }
        showSnackbar(t.common_copied);
    } catch (e: unknown) {
        showSnackbar(t.common_could_not_copy(e instanceof Error ? e.message : String(e)));
    }
};
