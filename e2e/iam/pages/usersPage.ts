import { locators } from '../testIds';

const { I } = inject();

export default {
  url: '/users',

  open() {
    I.amOnPage(this.url);
    I.waitForElement(locators.usersPage, 10);
  },

  seePage() {
    I.seeElement(locators.usersPage);
  },

  seeRegisterButton() {
    I.seeElement(locators.usersRegisterButton);
  },

  // A table data row only renders once ListUsers actually returns data. On an
  // auth/RPC failure the page shows an empty/error table with no rows, so this
  // verifies real data loaded — not just the static page shell + button.
  seeDataLoaded() {
    I.waitForElement('.ant-table-row', 15);
  },

  clickRegister() {
    I.click(locators.usersRegisterButton);
  },
};
