import { useEffect } from 'react';
import { Outlet, useLocation } from 'react-router-dom';
import { SiteFooter } from './SiteFooter';
import { SiteHeader } from './SiteHeader';

function ScrollToTop() {
  const { pathname } = useLocation();

  useEffect(() => {
    if (pathname.startsWith('/')) {
      window.scrollTo(0, 0);
    }
  }, [pathname]);

  return null;
}

export function SiteLayout() {
  const { pathname } = useLocation();

  return (
    <div className="relative min-h-screen">
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-[100] focus:rounded-[var(--ds-radius-pill)] focus:bg-[var(--ds-color-bg-elevated)] focus:px-4 focus:py-2 focus:text-sm"
      >
        跳到主要内容
      </a>
      <div className="ds-ambient" aria-hidden="true" />
      <div className="ds-noise" aria-hidden="true" />
      <ScrollToTop />
      <SiteHeader />
      <main id="main" className="relative z-10" data-route={pathname}>
        <Outlet />
      </main>
      <SiteFooter />
    </div>
  );
}
