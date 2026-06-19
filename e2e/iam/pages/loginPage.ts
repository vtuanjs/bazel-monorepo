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
};
