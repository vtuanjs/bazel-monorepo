// Runtime config injection
export { configureWeb, webRuntime } from "./runtime-config";
export type { WebRuntimeConfig } from "./runtime-config";

// Auth token storage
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
  sessionExpiresKey,
  userInfoKey,
  accessTokenKey,
  accessTokenExpiresKey,
} from "./auth";
export type { UseAuth } from "./auth";

// Cross-tab auth coordination
export { broadcastLogout, onAuthLogout } from "./auth-channel";

// Token refresh
export { refreshAccessToken } from "./refresh-token";

// Connect transport + interceptors
export { makeTransport, DEFAULT_TIMEOUT_MS } from "./transport";
export { authInterceptor, loggingInterceptor, resetRedirecting } from "./interceptors";
export { contextInterceptor, uuidv7 } from "./context-headers";

// Connect error helpers
export {
  toConnectError,
  connectCode,
  isCode,
  connectMessage,
  isCanceled,
  isUnauthenticated,
  useConnectError,
} from "./connect-error";

// App-shell context factory
export { createCommonContext } from "./context";
export type {
  Breadcrumb,
  BreadcrumbItem,
  CommonContextValue,
} from "./context";
