// The text shown for an API problem: the UI's own message for its code, in the UI language, or the
// server's English detail when the code is unknown (an older or newer server).
import {messages as t} from '@i18n';
import {ProblemParams} from './types_problem';

type CodeMessage = string | ((params: ProblemParams) => string);

// ProblemText returns the message for code filled with params, or fallback when there is none. A
// message that needs values falls back too when the server sent no params.
export const ProblemText = (code: unknown, params: unknown, fallback: string): string => {
    if (typeof code !== 'string' || !code.startsWith('api_err_')) {
        return fallback;
    }
    if (!Object.prototype.hasOwnProperty.call(t, code)) {
        return fallback;
    }
    const message = (t as unknown as Record<string, CodeMessage>)[code];
    if (typeof message === 'string') {
        return message;
    }
    if (typeof params !== 'object' || params === null || Array.isArray(params)) {
        return fallback;
    }
    return message(params as ProblemParams);
};
