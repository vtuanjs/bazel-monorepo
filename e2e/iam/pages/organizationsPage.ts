const { I } = inject();

export default {
  url: '/organizations',

  open() {
    I.amOnPage(this.url);
    I.waitForElement('[data-testid="organizations-page"]', 10);
  },

  seePage() {
    I.seeElement('[data-testid="organizations-page"]');
  },

  seeCreateButton() {
    I.seeElement('[data-testid="organizations-create-button"]');
  },
};
