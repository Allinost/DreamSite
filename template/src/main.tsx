import { DreamSiteApp } from '@dreamsite/baseline';
import { whackJioModule } from '@dreamsite/games';
import { calendarModule, chatModule, quotaModule, socialFeedModule } from '@dreamsite/modules';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { IdentityBootstrap } from './components/IdentityBootstrap';
import { ManagePage, ModulesPage, StartPage, ThemesPage } from './pages';
import { TemplateHomePage } from './pages/TemplateHomePage';
import { siteConfig } from './site.config';
import './styles.css';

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
        { path: '/modules', element: <ModulesPage /> },
        { path: '/themes', element: <ThemesPage /> },
        { path: '/start', element: <StartPage /> },
        { path: '/manage', element: <ManagePage /> },
      ]}
    />
  </StrictMode>,
);
