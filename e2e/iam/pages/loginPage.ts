import { secret } from 'codeceptjs';

const { I } = inject();

// Selectors — keyed off stable HTML attributes rather than AntD-generated classes.
const usernameInput = 'input[autocomplete="username"]';
const passwordInput = 'input[autocomplete="current-password"]';
const submitButton = { xpath: '//button[@type="submit"]' };

export default {
  url: '/en/login',

  open() {
    I.amOnPage(this.url);
    I.waitForElement(usernameInput, 10);
  },

  async signIn(username: string, password: string) {
    this.open();
    I.fillField(usernameInput, username);
    I.fillField(passwordInput, secret(password));
    I.click(submitButton);
    // Wait until we land on the dashboard (the app redirects there on success).
    I.waitInUrl('/dashboard', 15);
    // Wait for the session expiry to be written — the auth plugin's `fetch`
    // depends on this key being present.
    I.waitForFunction(
      () => localStorage.getItem('iam_session_expires') !== null,
      [],
      10,
    );
  },

  // apiSignIn establishes an authenticated session WITHOUT driving the form:
  // it calls AuthService/DirectLogin directly, which sets the HttpOnly
  // `iam_refresh_token` cookie and returns the refresh expiry. We mirror that
  // expiry into localStorage exactly as the login page does (login/page.tsx),
  // so the route guard sees a live session and the authInterceptor silently
  // mints an access token from the cookie on the first RPC.
  //
  // The in-memory access token is intentionally NOT set — it's re-minted on
  // demand, so there's nothing to inject. We land on /en/login first so the
  // fetch runs in the app's origin (matching the API's CORS allowlist) and
  // localStorage is scoped to the app.
  async apiSignIn(username: string, password: string) {
    this.open();
    const apiUrl = process.env.API_URL ?? 'http://localhost:6000';
    await I.executeScript(
      async ({ apiUrl, username, password }) => {
        const res = await fetch(`${apiUrl}/iam.v1.AuthService/DirectLogin`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          credentials: 'include', // lets the HttpOnly refresh cookie land
          body: JSON.stringify({ username, password }),
        });
        if (!res.ok) {
          throw new Error(`DirectLogin ${res.status}: ${await res.text()}`);
        }
        const data = await res.json();
        localStorage.setItem('iam_session_expires', String(data.refreshTokenExpired));
        localStorage.setItem(
          'iam_user_info',
          JSON.stringify({
            id: data.id,
            name: data.name,
            email: data.email,
            role: data.role,
            changePassRequired: data.changePassRequired ?? false,
          }),
        );
      },
      { apiUrl, username, password },
    );
    // Same guard the form flow waits on — the auth plugin's `fetch` needs this.
    I.waitForFunction(
      () => localStorage.getItem('iam_session_expires') !== null,
      [],
      10,
    );
  },
};
