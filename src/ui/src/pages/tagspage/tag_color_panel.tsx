import {useState} from 'preact/hooks';
import {EditorDialog} from '../../components/editor_dialog';
import {ErrorDiv, ErrorDivMsg} from '../../components/error_div';
import {TblUserTagColor} from '../../api/types';
import {FmtTagColor} from '../../utils/tags';
import {messages as t} from '@i18n';

// Color syntax and theme variables are code, the same in every language.
const COLOR_EXAMPLES = {short: '#rgb', long: '#rrggbb', variable: '--xyz'};
const CSS_COLOR_VARS = [
    '--color-c-pink',
    '--color-c-l-pink',
    '--color-c-d-pink',
    '--color-c-red',
    '--color-c-l-red',
    '--color-c-d-red',
    '--color-c-yellow',
    '--color-c-l-yellow',
    '--color-c-d-yellow',
    '--color-c-green',
    '--color-c-l-green',
    '--color-c-d-green',
    '--color-c-blue',
    '--color-c-l-blue',
    '--color-c-d-blue',
];

const reColorHex = /^#([0-9A-Fa-f]{3}|[0-9A-Fa-f]{6})$/;
const reColorCSSVar = /^--[a-zA-Z][a-zA-Z0-9-]*$/;
const isValidColor = (v: string) => v.length > 0 && (reColorHex.test(v) || reColorCSSVar.test(v));

type TagColorRowProps = {
    namespace: string;
    currentColor: string | undefined;
    value: string;
    onChange: (v: string) => void;
};

const TagColorRow = ({namespace, currentColor, value, onChange}: TagColorRowProps) => {
    const trimmed = value.trim();
    const invalid = trimmed !== '' && !isValidColor(trimmed);
    const previewColor = !invalid ? FmtTagColor(trimmed) : (currentColor ?? 'transparent');

    return (
        <div className="flex flex-wrap justify-between items-center gap-2">
            <div className="flex items-center gap-2 min-w-0">
                <span
                    className="w-6 h-6 rounded border border-c-outline-variant flex-shrink-0"
                    style={{backgroundColor: previewColor}}
                />
                <span className="text-sm font-mono break-all">{namespace}</span>
            </div>
            <div className="flex flex-col min-w-40 gap-1">
                <input
                    type="text"
                    className={`flex-1 w-64 px-2 py-1 text-sm font-mono ${invalid ? 'border-c-error' : ''}`}
                    placeholder={t.tags_color_placeholder}
                    aria-label={t.tags_color_for(namespace)}
                    value={value}
                    onInput={(e) => onChange(e.currentTarget.value)}
                />
                {invalid && <span className="text-xs text-c-error">{t.tags_color_invalid}</span>}
            </div>
        </div>
    );
};

type TagColorPanelProps = {
    namespaces: string[];
    tagColors: TblUserTagColor[];
    onCancel: () => void;
    // Saves the colors; rejects with the API error so the dialog can show it.
    onUpdate: (c: Record<string, string>) => Promise<void>;
};

export const TagColorPanel = ({namespaces, tagColors, onUpdate, onCancel}: TagColorPanelProps) => {
    const [colorInputs, setColorInputs] = useState<Record<string, string>>(() =>
        Object.fromEntries(namespaces.map((ns) => [ns, tagColors.find((c) => c.namespace === ns)?.color ?? '']))
    );

    const hasInvalid = namespaces.some((ns) => {
        const color = (colorInputs[ns] ?? '').trim();
        return color !== '' && !isValidColor(color);
    });

    const [saving, setSaving] = useState<boolean>(false);
    const [errorMsg, setErrorMsg] = useState<ErrorDivMsg | null>(null);

    const handleSave = () => {
        // An invalid color already says so on its row.
        if (saving || hasInvalid) {
            return;
        }
        setSaving(true);
        setErrorMsg(null);
        onUpdate(colorInputs)
            .catch((e: unknown) => setErrorMsg(e instanceof Error ? e : String(e)))
            .finally(() => setSaving(false));
    };

    return (
        <EditorDialog title={t.tags_colors} saveLabel={t.common_save} saving={saving} onSave={handleSave} onClose={onCancel}>
            <details className="w-full">
                <summary className="cursor-pointer">{t.tags_colors_help}</summary>

                <div className="flex flex-col gap-2 pt-2">
                    <p>
                        {t.tags_colors_help_accept(
                            <code>{COLOR_EXAMPLES.short}</code>,
                            <code>{COLOR_EXAMPLES.long}</code>,
                            <code>{COLOR_EXAMPLES.variable}</code>
                        )}
                    </p>

                    <p>{t.tags_colors_help_vars}</p>

                    <ul class="space-y-2">
                        {CSS_COLOR_VARS.map((name) => (
                            <li key={name} className="flex items-center gap-3">
                                <span className="w-6 h-6 rounded" style={{background: `var(${name})`}} />
                                <span>{name}</span>
                            </li>
                        ))}
                    </ul>
                </div>
            </details>

            {namespaces.map((ns) => (
                <TagColorRow
                    key={ns}
                    namespace={ns}
                    currentColor={tagColors.find((c) => c.namespace === ns)?.color}
                    value={colorInputs[ns] ?? ''}
                    onChange={(v) => setColorInputs((prev) => ({...prev, [ns]: v}))}
                />
            ))}
            <ErrorDiv errorMsg={errorMsg} />
        </EditorDialog>
    );
};
