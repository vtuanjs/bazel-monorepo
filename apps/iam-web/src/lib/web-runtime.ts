// Registers this app's runtime config with the shared web runtime
// (@vtuanjsorg/lib). Imported (for its side effect) by every `@/lib/*` shim, so
// the runtime is configured before any shared auth/transport/error code runs.
//
// iam-web has its own login page; a dead session navigates there.
import { configureWeb, hydrateAccessToken } from "@vtuanjsorg/lib";

import { config, routes } from "@/config";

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
  storageKeyPrefix: "iam",
  authChannelName: "iam-auth",
  refreshLockName: "iam-token-refresh",
  redirectToLogin: () => {
    if (typeof window !== "undefined") {
      window.location.href = `${routes.login}?reason=session-expired`;
    }
  },
});

// On a page reload this runs with empty in-memory state, so pull the persisted
// access token (if any) back into memory before anything reads it.
hydrateAccessToken();
