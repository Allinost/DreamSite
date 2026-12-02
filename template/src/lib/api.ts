export interface AuthUser {
  id: string;
  email: string;
  displayName: string;
  emailVerified: boolean;
  createdAt: string;
}

export interface AuthSite {
  id: string;
  slug: string;
  name: string;
  role: string;
  createdAt: string;
}

export interface AuthSession {
  authenticated: boolean;
  user: AuthUser;
  sites: AuthSite[];
  emailSent?: boolean;
  actionUrl?: string;
}

const SITE_KEY = 'dreamsite.siteSlug';
const ADMIN_TOKEN_KEY = 'dreamsite.adminToken';

export function getCurrentSite(): string {
  if (typeof window === 'undefined') {
    return '';
  }

  return localStorage.getItem(SITE_KEY) ?? '';
}

export function setCurrentSite(slug: string) {
  localStorage.setItem(SITE_KEY, slug);
}

export function clearCurrentSite() {
  localStorage.removeItem(SITE_KEY);
}

export function publicSiteSuffix(): string {
  if (typeof window === 'undefined') {
    return '';
  }

  const site = new URLSearchParams(window.location.search).get('site') || getCurrentSite();

  return site ? `?site=${encodeURIComponent(site)}` : '';
}

export function getAdminToken(): string {
  if (typeof window === 'undefined') {
    return '';
  }

  return sessionStorage.getItem(ADMIN_TOKEN_KEY) ?? '';
}

export function setAdminToken(token: string) {
  sessionStorage.setItem(ADMIN_TOKEN_KEY, token);
}

export async function apiFetch(path: string, init?: RequestInit): Promise<Response> {
  const headers = new Headers(init?.headers);
  const site = getCurrentSite();
  const token = getAdminToken();

  if (init?.body && !headers.has('content-type')) {
    headers.set('content-type', 'application/json');
  }

  if (site) {
    headers.set('X-DS-Site', site);
  }

  if (token) {
    headers.set('X-Admin-Token', token);
  }

  return fetch(path, {
    ...init,
    headers,
    credentials: 'include',
  });
}

export async function readApiError(response: Response): Promise<string> {
  try {
    const data = (await response.json()) as { error?: { message?: string }; message?: string };
    return data.error?.message ?? data.message ?? `HTTP ${response.status}`;
  } catch {
    return `HTTP ${response.status}`;
  }
}

export async function fetchSession(): Promise<AuthSession | null> {
  try {
    const response = await apiFetch('/api/v1/auth/session');

    if (!response.ok) {
      return null;
    }

    const data = (await response.json()) as AuthSession;

    return data.authenticated ? data : null;
  } catch {
    return null;
  }
}

export async function login(email: string, password: string): Promise<AuthSession> {
  const response = await apiFetch('/api/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }

  return (await response.json()) as AuthSession;
}

export async function register(
  email: string,
  password: string,
  displayName: string,
): Promise<AuthSession> {
  const response = await apiFetch('/api/v1/auth/register', {
    method: 'POST',
    body: JSON.stringify({ email, password, displayName }),
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }

  return (await response.json()) as AuthSession;
}

export async function logout(): Promise<void> {
  await apiFetch('/api/v1/auth/logout', { method: 'POST' });
  clearCurrentSite();
}

export async function verifyEmail(token: string): Promise<void> {
  const response = await apiFetch('/api/v1/auth/verify-email', {
    method: 'POST',
    body: JSON.stringify({ token }),
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }
}

export async function sendVerification(): Promise<{ emailSent: boolean; actionUrl?: string }> {
  const response = await apiFetch('/api/v1/auth/send-verification', { method: 'POST' });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }

  return (await response.json()) as { emailSent: boolean; actionUrl?: string };
}

export async function forgotPassword(
  email: string,
): Promise<{ emailSent: boolean; actionUrl?: string }> {
  const response = await apiFetch('/api/v1/auth/forgot-password', {
    method: 'POST',
    body: JSON.stringify({ email }),
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }

  return (await response.json()) as { emailSent: boolean; actionUrl?: string };
}

export async function resetPassword(token: string, password: string): Promise<void> {
  const response = await apiFetch('/api/v1/auth/reset-password', {
    method: 'POST',
    body: JSON.stringify({ token, password }),
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }
}

export async function createSite(
  name: string,
  slug: string,
): Promise<{ site: AuthSite; sites: AuthSite[] }> {
  const response = await apiFetch('/api/v1/me/sites', {
    method: 'POST',
    body: JSON.stringify({ name, slug }),
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }

  return (await response.json()) as { site: AuthSite; sites: AuthSite[] };
}

export function firstSiteSlug(session: AuthSession): string {
  return session.sites[0]?.slug ?? '';
}

export interface OAuthProvider {
  provider: string;
  label: string;
}

export interface SiteMember {
  userId: string;
  email: string;
  displayName: string;
  role: string;
  createdAt: string;
}

export interface SiteInvitation {
  id: string;
  siteSlug: string;
  siteName: string;
  email: string;
  role: string;
  expiresAt: string;
  createdAt: string;
}

export async function fetchMembers(): Promise<{
  members: SiteMember[];
  invitations: SiteInvitation[];
  site: string;
}> {
  const response = await apiFetch('/api/v1/admin/members');

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }

  return (await response.json()) as {
    members: SiteMember[];
    invitations: SiteInvitation[];
    site: string;
  };
}

export async function inviteMember(
  email: string,
  role: string,
): Promise<{ added: boolean; inviteUrl?: string; emailSent?: boolean; devToken?: string }> {
  const response = await apiFetch('/api/v1/admin/members/invite', {
    method: 'POST',
    body: JSON.stringify({ email, role }),
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }

  return (await response.json()) as {
    added: boolean;
    inviteUrl?: string;
    emailSent?: boolean;
    devToken?: string;
  };
}

export async function updateMemberRole(userId: string, role: string): Promise<void> {
  const response = await apiFetch(`/api/v1/admin/members/${encodeURIComponent(userId)}`, {
    method: 'PATCH',
    body: JSON.stringify({ role }),
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }
}

export async function removeMember(userId: string): Promise<void> {
  const response = await apiFetch(`/api/v1/admin/members/${encodeURIComponent(userId)}`, {
    method: 'DELETE',
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }
}

export async function fetchInvitation(token: string): Promise<{
  invitation: SiteInvitation;
  authenticated: boolean;
  userEmail: string;
  canAccept: boolean;
}> {
  const response = await apiFetch(`/api/v1/auth/invitations/${encodeURIComponent(token)}`);

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }

  return (await response.json()) as {
    invitation: SiteInvitation;
    authenticated: boolean;
    userEmail: string;
    canAccept: boolean;
  };
}

export async function acceptInvitation(token: string): Promise<{ site: string }> {
  const response = await apiFetch(`/api/v1/auth/invitations/${encodeURIComponent(token)}/accept`, {
    method: 'POST',
  });

  if (!response.ok) {
    throw new Error(await readApiError(response));
  }

  return (await response.json()) as { site: string };
}

export async function fetchOAuthProviders(): Promise<OAuthProvider[]> {
  try {
    const response = await apiFetch('/api/v1/auth/oauth/providers');

    if (!response.ok) {
      return [];
    }

    const data = (await response.json()) as { providers?: OAuthProvider[] };

    return data.providers ?? [];
  } catch {
    return [];
  }
}
