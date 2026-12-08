import {ComponentChildren} from 'preact';

type Props = {
    summary: ComponentChildren;
    children: ComponentChildren;
};

// HelpDetails is a collapsed "how to" box at the top of a form.
export function HelpDetails({summary, children}: Props) {
    return (
        <details className="surface-2 w-full">
            <summary className="cursor-pointer">{summary}</summary>
            <div className="help-body">{children}</div>
        </details>
    );
}
