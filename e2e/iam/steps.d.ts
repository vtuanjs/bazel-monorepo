/// <reference types='codeceptjs' />
type steps_file = typeof import('./steps_file').default;
type loginPage = typeof import('./pages/loginPage').default;
type dashboardPage = typeof import('./pages/dashboardPage').default;
type usersPage = typeof import('./pages/usersPage').default;
type organizationsPage = typeof import('./pages/organizationsPage').default;
type rolesPage = typeof import('./pages/rolesPage').default;
type featureFlagsPage = typeof import('./pages/featureFlagsPage').default;

declare namespace CodeceptJS {
  interface SupportObject {
    I: I,
    current: any,
    loginPage: loginPage,
    dashboardPage: dashboardPage,
    usersPage: usersPage,
    organizationsPage: organizationsPage,
    rolesPage: rolesPage,
    featureFlagsPage: featureFlagsPage,
  }
  interface Methods extends Playwright {}
  interface I extends ReturnType<steps_file> {}
  namespace Translation {
    interface Actions {}
  }
}
