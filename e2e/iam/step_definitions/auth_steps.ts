const { I, loginPage, dashboardPage } = inject();

Given('I am logged in', () => {
  const { login } = inject();
  return login('admin');
});

Given('I am on the login page', () => {
  loginPage.open();
});

When('I sign in with my credentials', () => loginPage.signIn(
  `${process.env.IAM_USERNAME}`,
  `${process.env.IAM_PASSWORD}`,
));

When('I open the dashboard', () => {
  dashboardPage.open();
});

Then('I should land on the dashboard', () => {
  I.waitInUrl('/dashboard', 15);
  I.seeInCurrentUrl('/dashboard');
});

Then('I should see the dashboard statistics', () => {
  dashboardPage.seeLoaded();
});

Then('I should see the total users count', () => {
  dashboardPage.seeTotalUsersCard();
});

Then('I should see the total organizations count', () => {
  dashboardPage.seeTotalOrgsCard();
});
