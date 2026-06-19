import { setHeadlessWhen, setCommonPlugins } from '@codeceptjs/configure';
import { existsSync } from 'node:fs';

if (existsSync('.env') && typeof process.loadEnvFile === 'function') {
  process.loadEnvFile();
}

setHeadlessWhen(process.env.HEADLESS);

// IAM session uses localStorage.iam_session_expires (epoch-ms string) as a
// proxy for the HttpOnly refresh cookie's lifetime. Expired = must re-login.
const sessionValid = (expiresStr: string | undefined): boolean => {
  if (!expiresStr) return false;
  return Number(expiresStr) > Date.now() + 30_000; // 30s skew
};

setCommonPlugins();

export const config: CodeceptJS.MainConfig = {
  tests: './tests/*_test.ts',
  output: './output',
  helpers: {
    Playwright: {
      browser: 'chromium',
      url: process.env.BASE_URL ?? 'http://localhost:3000',
      show: true,
      trace: true,
      keepTraceForPassedTests: false,
    },
  },
  gherkin: {
    features: './features/*.feature',
    steps: [
      './step_definitions/auth_steps.ts',
      './step_definitions/navigation_steps.ts',
    ],
  },
  include: {
    I: './steps_file.ts',
    loginPage: './pages/loginPage.ts',
    dashboardPage: './pages/dashboardPage.ts',
    usersPage: './pages/usersPage.ts',
    organizationsPage: './pages/organizationsPage.ts',
    rolesPage: './pages/rolesPage.ts',
    featureFlagsPage: './pages/featureFlagsPage.ts',
  },
  noGlobals: true,
  plugins: {
    testomatio: {
      enabled: true,
      require: '@testomatio/reporter/codecept',
      html: true,
      csv: true,
      markdown: true,
    },
    auth: {
      enabled: true,
      inject: 'login',
      // saveToFile is intentionally omitted (defaults to false).
      // The refresh token is single-use: each API call rotates it to a new one in
      // the browser context. Persisting the cookie to disk would make it stale
      // after the first scenario — the next run would restore an already-rotated
      // token and fail. Logging in once per run (in-memory reuse) is the right model.
      users: {
        admin: {
          login: (I: CodeceptJS.I) => I.login(),
          check: async (I: CodeceptJS.I) => {
            const expiresStr = await I.executeScript(
              () => localStorage.getItem('iam_session_expires'),
            );
            if (!sessionValid(expiresStr ?? undefined)) {
              throw new Error('auth: session missing/expired — forcing fresh login');
            }
            // Do NOT navigate here. Navigating to a page that makes RPC calls
            // would consume the single-use refresh token before the scenario
            // even starts; trust the localStorage expiry timestamp instead.
          },
          // The access token is memory-only and not captured — the HttpOnly
          // refresh cookie in `cookies` is what the authInterceptor uses to
          // silently mint a fresh access token on the first RPC after restore.
          fetch: async (I: CodeceptJS.I) => ({
            cookies: await I.grabCookie(),
            storage: await I.executeScript(() => JSON.stringify({
              iam_session_expires: localStorage.getItem('iam_session_expires'),
              iam_user_info: localStorage.getItem('iam_user_info'),
            })),
          }),
          // The refresh token rotates on every use — the snapshot captured at
          // login time becomes stale as soon as any scenario triggers a refresh.
          // We navigate to /en/login (safe: the login page doesn't call
          // generateToken) then read localStorage to check if the browser's
          // current session is still alive. If it is, we keep the existing
          // (already-rotated) cookie and skip the overwrite; if not, we restore
          // from the snapshot so check() can force a fresh login.
          restore: async (I: CodeceptJS.I, session: { cookies?: any; storage?: string }) => {
            await I.amOnPage('/en/login');
            const expiresStr = await I.executeScript(
              () => localStorage.getItem('iam_session_expires'),
            );
            if (sessionValid(expiresStr ?? undefined)) {
              return; // Browser has a live rotated token — don't clobber it.
            }
            if (session?.cookies) I.setCookie(session.cookies);
            if (session?.storage) {
              I.executeScript((raw: string) => {
                const data = JSON.parse(raw);
                Object.keys(data).forEach((k) => {
                  if (data[k] !== null) localStorage.setItem(k, data[k]);
                });
              }, session.storage);
            }
          },
        },
      },
    },
  },
  name: 'e2e-iam',
};
