import {messages as t} from '@i18n';

export function NotFound() {
    return (
        <section>
            <h1>{t.notfound_title}</h1>
            <p>{t.notfound_text}</p>
        </section>
    );
}
