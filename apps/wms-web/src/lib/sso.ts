// SSO redirect helpers. wms-web is an SSO *client* of iam-web (the identity
// provider): it has no login page of its own. An unauthenticated user is sent
// to iam-web's `/login` with an absolute `callbackUrl` pointing back at this
// app's `/callback`. iam-web authenticates the user, mints a one-time code, and
// redirects to `${callbackUrl}?code=...`, which `/callback` exchanges for a
// session (see `app/[locale]/(public)/callback/page.tsx`).

import { config, queryParams, routes } from "@/config";

/**
 * buildIamLoginUrl returns the absolute iam-web login URL with a `callbackUrl`
 * that round-trips back to this app's `/callback`. Must run in the browser —
 * the callback origin is taken from `window.location.origin`.
 */
export function buildIamLoginUrl(): string {
  const callbackUrl = `${window.location.origin}${routes.callback}`;
  const url = new URL("/login", config.iamWebUrl);
  url.searchParams.set(queryParams.callbackUrl, callbackUrl);
  return url.toString();
}

/** redirectToIamLogin sends the browser to the iam-web login page. No-op on the server. */
export function redirectToIamLogin(): void {
  if (typeof window === "undefined") return;
  window.location.href = buildIamLoginUrl();
}
