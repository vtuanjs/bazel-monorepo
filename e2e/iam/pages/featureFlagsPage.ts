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

  // A table data row only renders once ListFeatureFlags returns data; an
  // auth/RPC failure renders a full-page error instead. Verifies data loaded.
  seeDataLoaded() {
    I.waitForElement('.ant-table-row', 15);
  },
};
