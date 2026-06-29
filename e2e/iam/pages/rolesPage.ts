import { locators } from '../testIds';

const { I } = inject();

export default {
  url: '/roles',

  open() {
    I.amOnPage(this.url);
    I.waitForElement(locators.rolesPage, 10);
  },

  seePage() {
    I.seeElement(locators.rolesPage);
  },

  seeCreateButton() {
    I.seeElement(locators.rolesCreateButton);
  },

  // A table data row only renders once ListRoles returns data; an auth/RPC
  // failure renders a full-page error instead. Verifies data actually loaded.
  seeDataLoaded() {
    I.waitForElement('.ant-table-row', 15);
  },
};
