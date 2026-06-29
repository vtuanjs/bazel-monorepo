import { setHeadlessWhen, setCommonPlugins } from '@codeceptjs/configure';
import { existsSync } from 'node:fs';

if (existsSync('.env') && typeof process.loadEnvFile === 'function') {
  process.loadEnvFile();
}

setHeadlessWhen(process.env.HEADLESS);

// With NEXT_PUBLIC_PERSIST_ACCESS_TOKEN=true the app mirrors the access token to
// localStorage (iam_access_token / iam_access_token_expires) and rehydrates it
// into memory on page load. The auth plugin below captures and restores those
// keys so every scenario reuses the SAME access token: the authInterceptor sends
// it directly and never calls generateToken. Tests run with a long-lived access
// token, so check() just confirms one is present and unexpired — no skew buffer.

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
      // saveToFile stays off (defaults to false). The persisted access token is
      // short-lived, so a snapshot written to disk would be expired by the next
      // run and check() would force a re-login anyway — file persistence buys
      // nothing. Within a single run the snapshot is held in memory and reused
      // across every scenario, which is exactly the goal: log in once, no
      // per-test generateToken.
      users: {
        admin: {
          login: (I: CodeceptJS.I) => I.login(),
          // Reuse the session only while the captured access token is still
          // valid. That token is what the authInterceptor sends directly, so a
          // valid one means zero generateToken calls. Reading localStorage is
          // enough — no navigation, no RPC.
          check: async (I: CodeceptJS.I) => {
            const valid = await I.executeScript(() => {
              const token = localStorage.getItem('iam_access_token');
              const expires = localStorage.getItem('iam_access_token_expires');
              return Boolean(token) && Boolean(expires)
                && Number(expires) > Date.now();
            });
            if (!valid) {
              throw new Error('auth: access token missing/expired — forcing fresh login');
            }
          },
          // Capture the access token (+ its expiry) alongside the session/user
          // keys and the refresh cookie. The access token is the bit that lets a
          // restored scenario skip generateToken; the cookie rides along as a
          // fallback if the token expires mid-scenario.
          fetch: async (I: CodeceptJS.I) => ({
            cookies: await I.grabCookie(),
            storage: await I.executeScript(() => JSON.stringify({
              iam_session_expires: localStorage.getItem('iam_session_expires'),
              iam_user_info: localStorage.getItem('iam_user_info'),
              iam_access_token: localStorage.getItem('iam_access_token'),
              iam_access_token_expires: localStorage.getItem('iam_access_token_expires'),
            })),
          }),
          // Replay the captured session into the fresh per-scenario context. We
          // land on /en/login first (it makes no authed RPC) so cookies +
          // localStorage are scoped to the app origin; the scenario's first
          // navigation then reloads the app, and hydrateAccessToken() pulls the
          // restored token back into memory before the first RPC.
          restore: async (I: CodeceptJS.I, session: { cookies?: any; storage?: string }) => {
            await I.amOnPage('/en/login');
            if (session?.cookies) await I.setCookie(session.cookies);
            if (session?.storage) {
              await I.executeScript((raw: string) => {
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
