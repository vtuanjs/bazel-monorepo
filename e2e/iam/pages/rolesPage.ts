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

  // A table data row only renders once ListRoles returns data; an auth/RPC
  // failure renders a full-page error instead. Verifies data actually loaded.
  seeDataLoaded() {
    I.waitForElement('.ant-table-row', 15);
  },
};
