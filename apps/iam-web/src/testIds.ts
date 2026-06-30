/**
 * Central registry of stable `data-testid` values for iam-web.
 *
 * Single source of truth, imported by BOTH the app and the tests so the two
 * never drift:
 *  - Components set `data-testid={testIds.loginButton}` instead of hardcoding
 *    the string literal.
 *  - Playwright specs use `testIds.*` with `page.getByTestId(...)`, or `css.*`
 *    for raw selectors.
 *  - CodeceptJS specs use `locators.*`, which are
 *    `{ css: '[data-testid="..."]' }` objects in the shape CodeceptJS expects.
 *    (CodeceptJS can't import iam-web, so it keeps a clone at e2e/iam/testIds.ts
 *    — keep the two in sync.)
 *
 * Naming convention: BEM-style `Block` / `Block__element`, where `Block` is the
 * PascalCase page/modal/drawer and `element` is a camelCase child.
 * Add or rename an id here once and every consumer stays in sync.
 */

/** Raw `data-testid` attribute values, keyed by a friendly logical name. */
export const testIds = {
  // --- Locale ---
  localeSwitcher: "LocaleSwitcher", // language item in the app-drawer profile menu

  // --- Login (LoginTenantForm + LoginCard) ---
  loginCard: "LoginCard__content",
  loginForm: "LoginTenantForm",
  usernameField: "LoginTenantForm__textFieldUsername",
  passwordField: "LoginTenantForm__textFieldPassword",
  loginButton: "LoginTenantForm__buttonLogin",
  forgotPasswordLink: "LoginTenantForm__linkForgotPassword",
  resendLink: "LoginTenantForm__linkResend",

  // --- App shell ---
  appDrawer: "MfeAppDrawer",
  appDrawerMenu: "MfeAppDrawer__menu",
  appDrawerProfile: "MfeAppDrawer__profile",
  appLayout: "MfeAppLayout",
  appContent: "MfeAppLayout__content",
  publicLayout: "PublicLayout",

  // --- Forgot password page ---
  forgotPasswordPage: "ForgotPasswordPage",
  forgotPasswordForm: "ForgotPasswordPage__form",
  forgotPasswordEmailInput: "ForgotPasswordPage__textFieldEmail",
  forgotPasswordSubmitButton: "ForgotPasswordPage__buttonSubmit",
  forgotPasswordBackLink: "ForgotPasswordPage__linkBack",
  forgotPasswordSuccess: "ForgotPasswordPage__success",

  // --- Reset password page ---
  resetPasswordPage: "ResetPasswordPage",
  resetPasswordForm: "ResetPasswordPage__form",
  resetPasswordNewInput: "ResetPasswordPage__textFieldNewPassword",
  resetPasswordConfirmInput: "ResetPasswordPage__textFieldConfirmPassword",
  resetPasswordSubmitButton: "ResetPasswordPage__buttonSubmit",

  // --- Resend verification page ---
  resendPage: "ResendPage",
  resendForm: "ResendPage__form",
  resendEmailInput: "ResendPage__textFieldEmail",
  resendSubmitButton: "ResendPage__buttonSubmit",
  resendBackLink: "ResendPage__linkBack",

  // --- Verify page ---
  verifyLoading: "VerifyPage__loading",
  verifySuccess: "VerifyPage__success",
  verifyFailed: "VerifyPage__failed",
  verifyInvalid: "VerifyPage__invalid",

  // --- Success page ---
  successPage: "SuccessPage",
  successLoginLink: "SuccessPage__linkLogin",

  // --- Access denied page ---
  accessDeniedPage: "AccessDeniedPage",
  accessDeniedLoginLink: "AccessDeniedPage__linkLogin",

  // --- Not found page ---
  notFoundPage: "NotFoundPage",
  notFoundDashboardLink: "NotFoundPage__linkDashboard",

  // --- Token exchange page ---
  tokenPage: "TokenPage",

  // --- Dashboard ---
  dashboardPage: "DashboardPage",
  dashboardRecentUsersTable: "DashboardPage__tableRecentUsers",

  // --- Users page ---
  usersPage: "UsersPage",
  usersRegisterButton: "UsersPage__buttonRegister",
  registerUserModal: "RegisterUserModal",
  userDetailDrawer: "UserDetailDrawer",
  userActivateBtn: "UserDetailDrawer__buttonActivate",
  userBlockBtn: "UserDetailDrawer__buttonBlock",
  userUnlockBtn: "UserDetailDrawer__buttonUnlock",

  // --- Organizations ---
  organizationsPage: "OrganizationsPage",
  organizationsCreateButton: "OrganizationsPage__buttonCreate",
  orgForm: "OrganizationForm",
  orgFieldCode: "OrganizationForm__textFieldCode",
  orgFieldName: "OrganizationForm__textFieldName",
  orgDetailPage: "OrgDetailPage",
  orgDetailBackBtn: "OrgDetailPage__buttonBack",
  orgDetailTab: "OrgDetailTab",
  orgDetailForm: "OrgDetailTab__form",
  orgDetailSaveBtn: "OrgDetailTab__buttonSave",
  orgDetailCancelBtn: "OrgDetailTab__buttonCancel",
  orgDetailEditBtn: "OrgDetailTab__buttonEdit",
  orgMembersTab: "OrgMembersTab",
  orgMemberAddBtn: "OrgMembersTab__buttonAdd",
  orgMemberModal: "OrgMemberModal",
  orgRolesTab: "OrgRolesTab",
  orgRoleCreateBtn: "OrgRolesTab__buttonCreate",
  orgRoleModal: "OrgRoleModal",

  // --- Apps page ---
  appsPage: "AppsPage",

  // --- Roles page ---
  rolesPage: "RolesPage",
  rolesCreateButton: "RolesPage__buttonCreate",

  // --- Feature flags ---
  featureFlagsPage: "FeatureFlagsPage",
  featureFlagEditButton: "FeatureFlagsPage__buttonEdit",
  featureFlagEditModal: "FeatureFlagEditModal",
  featureFlagOrgPicker: "FeatureFlagEditModal__orgPicker",

  // --- Org configs ---
  configsPage: "OrgConfigsPage",
  configsTable: "OrgConfigsPage__table",
  configViewBtn: "OrgConfigsPage__buttonView",
  orgConfigOrgsTable: "OrgConfigDetailPage__tableOrgs",

  // --- Rules ---
  rulesPage: "RulesPage",
  rulesCreateButton: "RulesPage__buttonCreate",
  rulesTable: "RulesPage__table",
  ruleLabelViewBtn: "RulesPage__buttonViewLabel",
  ruleLabelDetailPage: "RuleLabelDetailPage",
  fieldsTable: "RuleLabelDetailPage__tableFields",
  fieldAddButton: "RuleLabelDetailPage__buttonAddField",
  ruleAddButton: "RuleLabelDetailPage__buttonAddRule",
  rulesDetailTable: "RuleLabelDetailPage__tableRules",
  ruleModal: "RuleFormModal",
  ruleFieldModal: "FieldFormModal",
  ruleLabelModal: "RuleLabelFormModal",
  ruleOrgSelect: "RuleOrgSelect",
  ruleEvaluateForm: "RuleEvaluatePanel__form",
  ruleEvaluateRun: "RuleEvaluatePanel__buttonRun",
  ruleEvaluateResult: "RuleEvaluatePanel__result",
  celGuideModal: "CelGuideModal",
  clauseRow: "ClauseBuilder__row",
  clauseAdd: "ClauseBuilder__buttonAdd",
  clauseRemove: "ClauseBuilder__buttonRemove",
} as const;

/**
 * Parameterized testids for per-row elements (one element per record id).
 * Each builder returns a BEM `Block__element-<id>` string.
 *
 * @example
 *   <Button data-testid={dynamicTestIds.userViewBtn(record.id)} />
 *   // Playwright:  page.getByTestId(dynamicTestIds.userViewBtn(id))
 */
export const dynamicTestIds = {
  userViewBtn: (id: string) => `UsersPage__buttonView-${id}`,
  orgConfigEditBtn: (orgId: string) => `OrgConfigDetailPage__buttonEdit-${orgId}`,
  ruleEditBtn: (id: string) => `RuleLabelDetailPage__buttonEditRule-${id}`,
  ruleDeleteBtn: (id: string) => `RuleLabelDetailPage__buttonDeleteRule-${id}`,
  fieldEditBtn: (id: string) => `RuleLabelDetailPage__buttonEditField-${id}`,
  fieldDeleteBtn: (id: string) => `RuleLabelDetailPage__buttonDeleteField-${id}`,
} as const;

export type TestIdKey = keyof typeof testIds;
export type TestIdValue = (typeof testIds)[TestIdKey];

/** Build a `[data-testid="..."]` CSS selector from a raw testid value. */
export const byTestId = (id: string): string => `[data-testid="${id}"]`;

/** Raw CSS selector strings, keyed the same as `testIds` (handy for Playwright `page.locator`). */
export const css = Object.fromEntries(
  (Object.keys(testIds) as TestIdKey[]).map((key) => [key, byTestId(testIds[key])]),
) as Record<TestIdKey, string>;

/**
 * CodeceptJS-style locators: `{ css: '[data-testid="..."]' }`.
 *
 * @example
 *   import { locators } from "@/testIds";
 *   I.fillField(locators.usernameField, "admin");
 *   I.click(locators.loginButton);
 */
export const locators = Object.fromEntries(
  (Object.keys(testIds) as TestIdKey[]).map((key) => [key, { css: byTestId(testIds[key]) }]),
) as Record<TestIdKey, { css: string }>;

/**
 * Selectors from a tenant/organization-selection login flow that does NOT exist
 * in this single-page iam-web login. They are listed here for parity with the
 * shared selector contract; wire them to real `data-testid`s once (and if) that
 * flow is built. Until then they will not match any element.
 */
export const unimplemented = {
  orgFieldStep1: { css: byTestId("OrganizationForm__textFieldOrganizations") },
  orgNextButton: { css: byTestId("OrganizationForm__buttonNext") },
  orgFieldTenant: { css: byTestId("LoginTenantForm__textFieldOrganizations") },
} as const;
