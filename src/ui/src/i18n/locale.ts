// The locale for formatting dates and numbers in this build's language.
import {lang} from '@i18n';

// LOCALE is the browser's most preferred locale in the UI language, such as en-GB for an English
// build in Britain, else the UI language itself. A Japanese UI shows Japanese dates on an English
// device, while an English UI keeps the device's regional English format.
export const LOCALE: string = (() => {
    for (const tag of navigator.languages) {
        if (tag.split('-')[0].toLowerCase() === lang) {
            return tag;
        }
    }
    return lang;
})();
