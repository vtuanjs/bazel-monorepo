import { locators } from '../testIds';

const { I } = inject();

export default {
  url: '/organizations',

  open() {
    I.amOnPage(this.url);
    I.waitForElement(locators.organizationsPage, 10);
  },

  seePage() {
    I.seeElement(locators.organizationsPage);
  },

  seeCreateButton() {
    I.seeElement(locators.organizationsCreateButton);
  },

  // A table data row only renders once ListOrganizations returns data; an
  // auth/RPC failure leaves an empty/error table. Verifies data actually loaded.
  seeDataLoaded() {
    I.waitForElement('.ant-table-row', 15);
  },
};
