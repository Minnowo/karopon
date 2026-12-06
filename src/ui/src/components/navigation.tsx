// The app's navigation: a bottom navigation bar on phones and tablets, a
// navigation rail on wide windows
// (https://m3.material.io/components/navigation-bar/guidelines,
// https://m3.material.io/components/navigation-rail/guidelines). The bar has
// four pages and "More", which opens a bottom sheet with the other pages and
// the account pages; the rail has every page and the account menu.

import {useEffect, useRef} from 'preact/hooks';
import {TblUser} from '../api/types';
import {DropdownButton} from './drop_down_button';
import {Icon, IconName} from './icons';
import {messages as t} from '@i18n';

type NavPage = {
    href: string;
    label: string;
    icon: IconName;
    // Shown in the phone bar; the others are under More.
    inBar: boolean;
};

export const NAV_PAGES: NavPage[] = [
    {href: '#food', label: t.nav_food, icon: 'restaurant', inBar: true},
    {href: '#time', label: t.nav_time, icon: 'timer', inBar: true},
    {href: '#goals', label: t.nav_goals, icon: 'flag', inBar: false},
    {href: '#body', label: t.nav_body, icon: 'monitorWeight', inBar: false},
    {href: '#stats', label: t.nav_stats, icon: 'barChart', inBar: true},
    {href: '#activity', label: t.nav_activity, icon: 'directionsRun', inBar: false},
    {href: '#workout', label: t.nav_workout, icon: 'fitnessCenter', inBar: true},
];

export const ACCOUNT_PAGES = [
    {href: '#settings', label: t.nav_settings},
    {href: '#sessions', label: t.nav_sessions},
    {href: '#tags', label: t.nav_tags},
    {href: '#body-metrics', label: t.nav_body_metrics},
    {href: '#data-export', label: t.nav_data_export},
    {href: '#logout', label: t.nav_log_out},
];

// CurrentPage returns the href of the nav or account page that route shows.
// A page's tabs (#food/library) belong to it; an empty or unknown route shows
// the food page, the start page.
export function CurrentPage(route: string): string {
    for (const p of [...NAV_PAGES, ...ACCOUNT_PAGES]) {
        if (route === p.href || route.startsWith(`${p.href}/`)) {
            return p.href;
        }
    }
    return '#food';
}

// PageTitle returns the document title for route.
export function PageTitle(route: string): string {
    const current = CurrentPage(route);
    const page = [...NAV_PAGES, ...ACCOUNT_PAGES].find((p) => p.href === current);
    return t.nav_page_title(page?.label ?? t.nav_food);
}

type NavItemProps = {
    page: NavPage;
    current: boolean;
    rail: boolean;
};

function NavItem({page, current, rail}: NavItemProps) {
    return (
        <a
            className={rail ? 'nav-rail-item' : 'nav-bar-item'}
            href={page.href}
            aria-current={current ? 'page' : undefined}
            onClick={() => {
                // MD3: choosing the current destination again scrolls to the top.
                if (current) {
                    window.scrollTo({top: 0});
                }
            }}
        >
            <span className={rail ? 'flex items-center justify-center' : 'nav-bar-indicator'}>
                <Icon name={page.icon} filled={current} />
            </span>
            {/* The padding spaces neighbouring labels once they are wider than the
                pill; on the label, so items with short labels stay pill-wide. */}
            <span className={rail ? undefined : 'px-1 wsnw'}>{page.label}</span>
        </a>
    );
}

type NavigationProps = {
    user: TblUser;
    // The hash route shown, to mark the current page.
    route: string;
};

export function Navigation({user, route}: NavigationProps) {
    const current = CurrentPage(route);
    const moreRef = useRef<HTMLDialogElement>(null);
    const barRef = useRef<HTMLElement>(null);
    const barListRef = useRef<HTMLUListElement>(null);
    const morePages = NAV_PAGES.filter((p) => !p.inBar);
    const moreIsCurrent = !NAV_PAGES.some((p) => p.inBar && p.href === current);

    const closeMore = () => moreRef.current?.close();

    // The bar scrolls sideways when its labels don't fit (large system font);
    // keep the current page's item in view.
    useEffect(() => {
        const item = barListRef.current?.querySelector('[aria-current="page"]');
        item?.scrollIntoView({block: 'nearest', inline: 'nearest'});
    }, [current]);

    // Publishes the bar's height as --nav-bar-height (0 on wide windows, where
    // it is hidden), so things pinned to the bottom of a page, like the
    // settings save bar, can sit above it at any font size.
    useEffect(() => {
        const bar = barRef.current;
        if (bar === null) {
            return;
        }
        const publish = () => {
            document.documentElement.style.setProperty('--nav-bar-height', `${bar.getBoundingClientRect().height}px`);
        };
        publish();
        const observer = new ResizeObserver(publish);
        observer.observe(bar);
        return () => observer.disconnect();
    }, []);

    return (
        <>
            {/* Phone and tablet: bottom bar. With a large system font the labels
                don't fit the width: then each item keeps its full label and the
                bar scrolls sideways, the cut off item at the edge showing there is
                more. When they fit, the items share the width equally. */}
            <nav
                ref={barRef}
                aria-label={t.nav_main}
                className="fixed inset-x-0 bottom-0 z-30 bg-c-surface-container-2 pb-[env(safe-area-inset-bottom)] expanded:hidden"
            >
                <ul ref={barListRef} className="flex overflow-x-auto [scrollbar-width:none]">
                    {NAV_PAGES.filter((p) => p.inBar).map((p) => (
                        <li key={p.href} className="flex shrink-0 grow basis-0">
                            <NavItem page={p} current={current === p.href} rail={false} />
                        </li>
                    ))}
                    <li className="flex shrink-0 grow basis-0">
                        <button
                            type="button"
                            className="nav-bar-item"
                            aria-haspopup="dialog"
                            aria-current={moreIsCurrent ? 'page' : undefined}
                            onClick={() => moreRef.current?.showModal()}
                        >
                            <span className="nav-bar-indicator">
                                <Icon name="moreHoriz" filled={moreIsCurrent} />
                            </span>
                            <span className="px-1 wsnw">{t.nav_more}</span>
                        </button>
                    </li>
                </ul>
            </nav>

            {/* The More sheet: a modal dialog anchored to the bottom of the window. */}
            <dialog
                ref={moreRef}
                className={
                    'mx-0 mt-auto mb-0 max-h-[80vh] w-full max-w-none rounded-t-md bg-c-surface-container-1 px-3 pt-3 ' +
                    'pb-[calc(0.75rem+env(safe-area-inset-bottom))] text-c-on-surface backdrop:bg-black/40'
                }
                aria-labelledby="nav-sheet-title"
                // A click on the backdrop lands on the dialog itself.
                onClick={(e) => {
                    if (e.target === e.currentTarget) {
                        closeMore();
                    }
                }}
            >
                <div className="flex flex-col gap-4">
                    <div className="flex items-center gap-2">
                        <h2 id="nav-sheet-title" className="flex-1">
                            {t.nav_more}
                        </h2>
                        <button type="button" aria-label={t.common_close} onClick={closeMore}>
                            <Icon name="close" />
                        </button>
                    </div>
                    <ul className="flex flex-col">
                        {morePages.map((p) => (
                            <li key={p.href}>
                                <a
                                    className="nav-sheet-item"
                                    href={p.href}
                                    aria-current={current === p.href ? 'page' : undefined}
                                    onClick={closeMore}
                                >
                                    <Icon name={p.icon} filled={current === p.href} />
                                    {p.label}
                                </a>
                            </li>
                        ))}
                    </ul>
                    <hr />
                    <div className="flex flex-col gap-1">
                        <small>{t.nav_signed_in_as(user.name)}</small>
                        <ul className="flex flex-col">
                            {ACCOUNT_PAGES.map((p) => (
                                <li key={p.href}>
                                    <a
                                        className="nav-sheet-item"
                                        href={p.href}
                                        aria-current={current === p.href ? 'page' : undefined}
                                        onClick={closeMore}
                                    >
                                        {p.label}
                                    </a>
                                </li>
                            ))}
                        </ul>
                    </div>
                </div>
            </dialog>

            {/* Wide windows: rail with every page, the account menu at the bottom.
                A column of rows beside the page, not pinned to the window edge: it
                scrolls with nothing and stays in view (sticky). */}
            <nav
                aria-label={t.nav_main}
                className="sticky top-0 hidden h-screen w-56 shrink-0 flex-col justify-between pt-12 pb-6 pl-4 expanded:flex"
            >
                <ul className="flex flex-col gap-1">
                    {NAV_PAGES.map((p) => (
                        <li key={p.href}>
                            <NavItem page={p} current={current === p.href} rail={true} />
                        </li>
                    ))}
                </ul>
                {/* A row like the pages, full width, so it is as easy to hit. */}
                <DropdownButton
                    className="w-full"
                    label={user.name}
                    icon={<Icon name="accountCircle" />}
                    buttonClassName="nav-rail-item w-full"
                    actions={ACCOUNT_PAGES}
                />
            </nav>
        </>
    );
}
