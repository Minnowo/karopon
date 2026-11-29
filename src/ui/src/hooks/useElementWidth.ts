// Tracks an element's width as it changes, for charts that draw to their container's size.

import {RefObject} from 'preact';
import {useLayoutEffect, useState} from 'preact/hooks';

// useElementWidth returns ref's clientWidth. A width of 0 (the element hidden, or not laid out yet) is ignored, keeping the last
// real width, or initial before there is one, so callers never draw at zero or negative sizes.
export function useElementWidth(ref: RefObject<HTMLElement>, initial: number): number {
    const [width, setWidth] = useState(initial);

    useLayoutEffect(() => {
        const el = ref.current;
        if (!el) {
            return undefined;
        }

        const measure = () => {
            if (el.clientWidth > 0) {
                setWidth(el.clientWidth);
            }
        };

        measure();
        const observer = new ResizeObserver(measure);
        observer.observe(el);

        return () => observer.disconnect();
    }, [ref]);

    return width;
}
