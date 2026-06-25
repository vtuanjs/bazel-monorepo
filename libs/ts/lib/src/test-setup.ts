declare global {
  interface ImportMeta {
    readonly env: Record<string, string | undefined>;
  }
}

import { configureWeb } from "./runtime-config";

configureWeb({
  apiUrl: "http://localhost:4000",
  appName: "test",
  isProduction: false,
  persistAccessToken: false,
  storageKeyPrefix: "test",
  authChannelName: "test-auth",
  refreshLockName: "iam-token-refresh",
  redirectToLogin: () => {
    if (typeof window !== "undefined") {
      window.location.href = "http://login.test/login";
    }
  },
});
