"use client";

// Token storage is shared (@vtuanjsorg/lib); this app only registers its runtime
// config (via ./web-runtime) and names its localStorage keys.
import "./web-runtime";

export {
  getToken,
  setToken,
  setTokenExpires,
  setSessionExpires,
  hasValidSession,
  hydrateAccessToken,
  clearToken,
  isAuthenticated,
  isTokenExpiringSoon,
  useAuth,
} from "@vtuanjsorg/lib";
export type { UseAuth } from "@vtuanjsorg/lib";

// App-namespaced storage keys. The shared lib derives identical strings from the
// registered `storageKeyPrefix` ("wms"); these constants are kept for callers
// (e.g. the context provider) and tests that reference the keys directly.
export const SESSION_EXPIRES_KEY = "wms_session_expires";
export const USER_INFO_KEY = "wms_user_info";
export const ACCESS_TOKEN_KEY = "wms_access_token";
export const ACCESS_TOKEN_EXPIRES_KEY = "wms_access_token_expires";
