import { locators } from '../testIds';

const { I } = inject();

export default {
  url: '/feature-flags',

  open() {
    I.amOnPage(this.url);
    I.waitForElement(locators.featureFlagsPage, 10);
  },

  seePage() {
    I.seeElement(locators.featureFlagsPage);
  },

  // A table data row only renders once ListFeatureFlags returns data; an
  // auth/RPC failure renders a full-page error instead. Verifies data loaded.
  seeDataLoaded() {
    I.waitForElement('.ant-table-row', 15);
  },
};
