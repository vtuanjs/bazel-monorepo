const { usersPage, organizationsPage, rolesPage, featureFlagsPage } = inject();

When('I navigate to the users page', () => {
  usersPage.open();
});

When('I navigate to the organizations page', () => {
  organizationsPage.open();
});

When('I navigate to the roles page', () => {
  rolesPage.open();
});

When('I navigate to the feature flags page', () => {
  featureFlagsPage.open();
});

Then('I should see the users page', () => {
  usersPage.seePage();
});

Then('I should see the register user button', () => {
  usersPage.seeRegisterButton();
});

Then('I should see the organizations page', () => {
  organizationsPage.seePage();
});

Then('I should see the create organization button', () => {
  organizationsPage.seeCreateButton();
});

Then('I should see the roles page', () => {
  rolesPage.seePage();
});

Then('I should see the create role button', () => {
  rolesPage.seeCreateButton();
});

Then('I should see the feature flags page', () => {
  featureFlagsPage.seePage();
});
