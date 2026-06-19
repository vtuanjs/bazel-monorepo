const { I } = inject();

export default {
  url: '/dashboard',

  open() {
    I.amOnPage(this.url);
    I.waitInUrl('/dashboard', 10);
  },

  seeLoaded() {
    // The dashboard renders an <h1>Dashboard</h1> once its queries return.
    I.waitForText('Dashboard', 15, 'h1');
  },

  seeTotalUsersCard() {
    I.waitForText('Total users', 10);
  },

  seeTotalOrgsCard() {
    I.waitForText('Total organizations', 10);
  },
};
