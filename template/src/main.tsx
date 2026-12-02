import { DreamSiteApp } from '@dreamsite/baseline';
import { whackJioModule } from '@dreamsite/games';
import { calendarModule, chatModule, quotaModule, socialFeedModule } from '@dreamsite/modules';
import { lazy, type ReactNode, StrictMode, Suspense } from 'react';
import { createRoot } from 'react-dom/client';
import { IdentityBootstrap } from './components/IdentityBootstrap';
import { TemplateHomePage } from './pages/TemplateHomePage';
import { siteConfig } from './site.config';
import './styles.css';

const ManagePage = lazy(() =>
  import('./pages/ManagePage').then((module) => ({ default: module.ManagePage })),
);
const ModulesPage = lazy(() =>
  import('./pages/ModulesPage').then((module) => ({ default: module.ModulesPage })),
);
const StartPage = lazy(() =>
  import('./pages/StartPage').then((module) => ({ default: module.StartPage })),
);
const ThemesPage = lazy(() =>
  import('./pages/ThemesPage').then((module) => ({ default: module.ThemesPage })),
);
const AuthPage = lazy(() =>
  import('./pages/AuthPage').then((module) => ({ default: module.AuthPage })),
);
const SitesPage = lazy(() =>
  import('./pages/SitesPage').then((module) => ({ default: module.SitesPage })),
);
const ForgotPasswordPage = lazy(() =>
  import('./pages/AccountFlowPages').then((module) => ({ default: module.ForgotPasswordPage })),
);
const ResetPasswordPage = lazy(() =>
  import('./pages/AccountFlowPages').then((module) => ({ default: module.ResetPasswordPage })),
);
const VerifyEmailPage = lazy(() =>
  import('./pages/AccountFlowPages').then((module) => ({ default: module.VerifyEmailPage })),
);
const InvitePage = lazy(() =>
  import('./pages/InvitePage').then((module) => ({ default: module.InvitePage })),
);

function RouteFallback() {
  return (
    <div className="mx-auto max-w-3xl px-6 py-20 text-center text-sm text-[var(--ds-color-text-muted)]">
      正在打开页面…
    </div>
  );
}

function withFallback(element: ReactNode) {
  return <Suspense fallback={<RouteFallback />}>{element}</Suspense>;
}

const root = document.getElementById('root');

if (!root) {
  throw new Error('Root element #root was not found.');
}

createRoot(root).render(
  <StrictMode>
    <DreamSiteApp
      config={siteConfig}
      modules={[chatModule, socialFeedModule, calendarModule, whackJioModule, quotaModule]}
      home={<TemplateHomePage />}
      bootstrap={<IdentityBootstrap />}
      extraRoutes={[
        { path: '/login', element: withFallback(<AuthPage mode="login" />) },
        { path: '/register', element: withFallback(<AuthPage mode="register" />) },
        { path: '/sites', element: withFallback(<SitesPage />) },
        { path: '/forgot-password', element: withFallback(<ForgotPasswordPage />) },
        { path: '/reset-password', element: withFallback(<ResetPasswordPage />) },
        { path: '/verify-email', element: withFallback(<VerifyEmailPage />) },
        { path: '/invite', element: withFallback(<InvitePage />) },
        { path: '/modules', element: withFallback(<ModulesPage />) },
        { path: '/themes', element: withFallback(<ThemesPage />) },
        { path: '/start', element: withFallback(<StartPage />) },
        { path: '/manage', element: withFallback(<ManagePage />) },
      ]}
    />
  </StrictMode>,
);
