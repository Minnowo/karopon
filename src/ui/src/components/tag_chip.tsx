import {useLayoutEffect, useRef, useState} from 'preact/hooks';
import {TblUserTag} from '../api/types';
import {Icon} from './icons';
import {messages as t} from '@i18n';

type Props = {
    tag: TblUserTag;
    onRemove?: () => void;
    color?: string;
    removeTabIndex?: number;
};

const luminance = (r: number, g: number, b: number): number => {
    const lin = (c: number) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
    return 0.2126 * lin(r / 255) + 0.7152 * lin(g / 255) + 0.0722 * lin(b / 255);
};

const hexContrastColor = (hex: string): string => {
    let h = hex.slice(1);
    if (h.length === 3) {
        h = h[0] + h[0] + h[1] + h[1] + h[2] + h[2];
    }
    return luminance(parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16)) > 0.179
        ? '#000000'
        : '#ffffff';
};

export const TagChip = ({tag, color = 'var(--color-c-pink)', onRemove = undefined, removeTabIndex = undefined}: Props) => {
    const showDeleteButton = onRemove !== undefined;
    const spanRef = useRef<HTMLSpanElement>(null);
    const [cssVarTextColor, setCssVarTextColor] = useState<string | undefined>(undefined);

    const isHex = color?.startsWith('#') ?? false;

    useLayoutEffect(() => {
        if (!color) {
            return;
        }
        if (isHex) {
            setCssVarTextColor(hexContrastColor(color));
            return;
        }
        if (!spanRef.current) {
            return;
        }
        const bg = getComputedStyle(spanRef.current).backgroundColor;
        const match = bg.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([\d.]+))?\)/);
        if (!match || (match[4] !== undefined && parseFloat(match[4]) === 0)) {
            setCssVarTextColor(undefined);
            return;
        }
        const L = luminance(parseInt(match[1], 10), parseInt(match[2], 10), parseInt(match[3], 10));
        setCssVarTextColor(L > 0.179 ? '#000000' : '#ffffff');
    }, [color, isHex]);

    // A theme color has an on-* pair made for text on it; the computed contrast color is the fallback.
    const themeRole = color?.match(/^var\(--color-c-([\w-]+)\)$/)?.[1];
    const textColor = themeRole
        ? `var(--color-c-on-${themeRole}${cssVarTextColor ? `, ${cssVarTextColor}` : ''})`
        : cssVarTextColor;

    const style = color ? {backgroundColor: color, ...(textColor ? {color: textColor} : {})} : undefined;

    return (
        <span ref={spanRef} className="flex items-center min-h-8 rounded w-fit max-w-full text-sm" style={style}>
            <span className={`min-w-0 pl-3 ${showDeleteButton ? 'mr-2' : 'pr-3'} word-break-word`}>
                {tag.namespace}:{tag.name}
            </span>
            {showDeleteButton && (
                <button
                    className="flex items-center px-1 mr-1 bg-transparent border-none rounded text-inherit focus:bg-current/12 hover:bg-current/12 active:bg-current/24"
                    type="button"
                    tabIndex={removeTabIndex}
                    aria-label={t.comp_tag_chip_remove(`${tag.namespace}:${tag.name}`)}
                    onClick={() => onRemove()}
                >
                    <Icon name="close" size={18} />
                </button>
            )}
        </span>
    );
};
