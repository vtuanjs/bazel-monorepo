const { I } = inject();

export default {
  url: '/users',

  open() {
    I.amOnPage(this.url);
    I.waitForElement('[data-testid="users-page"]', 10);
  },

  seePage() {
    I.seeElement('[data-testid="users-page"]');
  },

  seeRegisterButton() {
    I.seeElement('[data-testid="users-register-button"]');
  },

  clickRegister() {
    I.click('[data-testid="users-register-button"]');
  },
};
