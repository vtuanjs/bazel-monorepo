// Registers this app's runtime config with the shared web runtime
// (@vtuanjsorg/lib). Imported (for its side effect) by every `@/lib/*` shim, so
// the runtime is configured before any shared auth/transport/error code runs.
//
// wms-web has no login page of its own — a dead session bounces the user back to
// iam-web (the SSO identity provider) to re-authenticate.
import { configureWeb, hydrateAccessToken } from "@vtuanjsorg/lib";

import { config } from "@/config";

import { redirectToIamLogin } from "./sso";

configureWeb({
  // Getter-backed so values stay read-at-access-time (tests use vi.stubEnv).
  get apiUrl() {
    return config.apiUrl;
  },
  get appName() {
    return config.appName;
  },
  get isProduction() {
    return config.isProduction;
  },
  get persistAccessToken() {
    return config.persistAccessToken;
  },
  storageKeyPrefix: "wms",
  authChannelName: "wms-auth",
  refreshLockName: "iam-token-refresh",
  redirectToLogin: () => redirectToIamLogin(),
});

// On a page reload this runs with empty in-memory state, so pull the persisted
// access token (if any) back into memory before anything reads it.
hydrateAccessToken();
