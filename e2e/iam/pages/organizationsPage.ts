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

  // A table data row only renders once ListOrganizations returns data; an
  // auth/RPC failure leaves an empty/error table. Verifies data actually loaded.
  seeDataLoaded() {
    I.waitForElement('.ant-table-row', 15);
  },
};
