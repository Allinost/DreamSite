import { type IdentityConfig, useSite } from '@dreamsite/baseline';
import { useEffect } from 'react';
import { publicSiteSuffix } from '../lib/api';

interface IdentityResponse {
  configured: boolean;
  identity?: IdentityConfig;
}

/**
 * Loads order-level identity from the Go backend. The static identity in
 * site.config/content/identity.json remains the fallback for static demos.
 */
export function IdentityBootstrap() {
  const { setIdentity } = useSite();

  useEffect(() => {
    const controller = new AbortController();

    fetch(`/api/v1/site/identity${publicSiteSuffix()}`, { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) {
          return null;
        }

        return (await response.json()) as IdentityResponse;
      })
      .then((data) => {
        if (data?.configured && data.identity) {
          setIdentity(data.identity);
        }
      })
      .catch(() => {
        // Static demo mode: keep the identity from site.config.
      });

    return () => controller.abort();
  }, [setIdentity]);

  return null;
}
