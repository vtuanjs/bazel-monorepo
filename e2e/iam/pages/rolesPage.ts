const { I } = inject();

export default {
  url: '/roles',

  open() {
    I.amOnPage(this.url);
    I.waitForElement('[data-testid="roles-page"]', 10);
  },

  seePage() {
    I.seeElement('[data-testid="roles-page"]');
  },

  seeCreateButton() {
    I.seeElement('[data-testid="roles-create-button"]');
  },
};
