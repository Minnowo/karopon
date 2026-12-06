import {Dispatch, StateUpdater, useId, useRef} from 'preact/hooks';
import {GetApiBase, IsCrossOrigin, SetApiBase, SetAuthToken} from '../api/api';
import {Problem, ProblemContentType} from '../api/types_problem';
import {ProblemText} from '../api/problem_text';
import {ErrorDiv, ErrorDivMsg} from '../components/error_div';
import {NoServerMessage, UnreachableMessage} from '../utils/error';
import {messages as t} from '@i18n';

// loginFailureMessage returns the message for a failed login
// or a generatic message if the server returns an unexpected error.
async function loginFailureMessage(res: Response): Promise<string> {
    const isProblem = (res.headers.get('content-type') ?? '').trim().toLowerCase().startsWith(ProblemContentType);
    if (!isProblem) {
        if (res.status === 502 || res.status === 503 || res.status === 504) {
            return UnreachableMessage;
        }
        return NoServerMessage;
    }
    try {
        const problem = JSON.parse(await res.text()) as Problem;
        const detail = typeof problem.detail === 'string' ? problem.detail : '';
        const text = ProblemText(problem.code, problem.params, detail);
        if (text !== '') {
            return text;
        }
    } catch {
        return NoServerMessage;
    }
    return t.login_failed;
}

type Props = {
    error: ErrorDivMsg | null;
    setErrorMsg: Dispatch<StateUpdater<ErrorDivMsg | null>>;
    doRefresh: () => void;
};
export function LoginDialog({error, setErrorMsg, doRefresh}: Props) {
    const serverInputRef = useRef<HTMLInputElement>(null);
    const usernameId = useId();
    const passwordId = useId();

    const handleSubmit = async (e: Event) => {
        e.preventDefault();

        if (serverInputRef.current?.value !== undefined) {
            SetApiBase(serverInputRef.current?.value);
        }

        const form = e.currentTarget as HTMLFormElement;
        const formData = new FormData(form);
        const wantToken = IsCrossOrigin(GetApiBase());

        if (wantToken) {
            formData.set('pon_token_type', 'token');
        }
        try {
            const res = await fetch(`${GetApiBase()}/api/login`, {
                method: 'POST',
                body: formData,
            });

            if (!res.ok) {
                setErrorMsg(await loginFailureMessage(res));
            } else {
                if (wantToken) {
                    const js: {token: string; expires: number} = await res.json();
                    SetAuthToken(js.token);
                } else {
                    SetAuthToken('');
                }
                doRefresh();
            }
        } catch (err: unknown) {
            if (err instanceof Error) {
                setErrorMsg(err);
            } else {
                setErrorMsg(String(err));
            }
        }
    };

    return (
        <>
            <h1>Karopon</h1>
            <form className="flex flex-col align-middle items-center" encType="multipart/form-data" onSubmit={handleSubmit}>
                <table className="table-auto table-padded table-borderless mb-2 w-fit">
                    <tbody className="text-right">
                        <tr title={t.login_username_title}>
                            <td className="px-2">
                                <label htmlFor={usernameId}>{t.login_username}</label>
                            </td>
                            <td>
                                <input id={usernameId} type="text" name="pon_username" required autofocus />
                            </td>
                        </tr>

                        <tr title={t.login_password_title}>
                            <td className="px-2">
                                <label htmlFor={passwordId}>{t.login_password}</label>
                            </td>
                            <td>
                                <input id={passwordId} type="password" name="pon_password" required />
                            </td>
                        </tr>

                        <tr title={t.login_submit}>
                            <td colSpan={2}>
                                <input className="w-full" type="submit" value={t.login_submit} />
                            </td>
                        </tr>

                        <tr>
                            <td colSpan={2} className="text-left">
                                <details className="w-full">
                                    <summary className="cursor-pointer">{t.login_advanced}</summary>

                                    <div className="flex flex-col pt-2">
                                        <label className="flex flex-row items-center gap-2">
                                            {t.login_server}
                                            <input
                                                className="w-full"
                                                ref={serverInputRef}
                                                type="text"
                                                placeholder={t.login_server_placeholder}
                                                value={GetApiBase()}
                                            />
                                        </label>
                                    </div>
                                </details>
                            </td>
                        </tr>
                    </tbody>
                </table>
                <ErrorDiv errorMsg={error} />
            </form>
        </>
    );
}

export function LoginPage(p: Props) {
    return (
        <div className="flex flex-col items-center text-center my-32">
            <LoginDialog {...p} />
        </div>
    );
}
