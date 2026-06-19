const { I } = inject();

export default {
  url: '/feature-flags',

  open() {
    I.amOnPage(this.url);
    I.waitForElement('[data-testid="feature-flags-page"]', 10);
  },

  seePage() {
    I.seeElement('[data-testid="feature-flags-page"]');
  },
};
