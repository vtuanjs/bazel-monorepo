/**
 * Cloned copy of apps/iam-web/src/testIds.ts.
 *
 * The CodeceptJS project is a separate package and CANNOT import iam-web source,
 * so the testid registry is mirrored here. KEEP THIS FILE IN SYNC with
 * apps/iam-web/src/testIds.ts whenever a testid is added or renamed.
 *
 * Page objects use `locators.*` (CodeceptJS `{ css }` locator shape) so the
 * selectors stay centralized instead of being hardcoded across files.
 *
 * Naming convention: BEM-style `Block` / `Block__element`.
 */

/** Raw `data-testid` attribute values, keyed by a friendly logical name. */
export const testIds = {
  // --- Locale ---
  localeSwitcher: 'LocaleSwitcher',

  // --- Login (LoginTenantForm + LoginCard) ---
  loginCard: 'LoginCard__content',
  loginForm: 'LoginTenantForm',
  usernameField: 'LoginTenantForm__textFieldUsername',
  passwordField: 'LoginTenantForm__textFieldPassword',
  loginButton: 'LoginTenantForm__buttonLogin',
  forgotPasswordLink: 'LoginTenantForm__linkForgotPassword',
  resendLink: 'LoginTenantForm__linkResend',

  // --- App shell ---
  appDrawer: 'MfeAppDrawer',
  appDrawerMenu: 'MfeAppDrawer__menu',
  appDrawerProfile: 'MfeAppDrawer__profile',
  appLayout: 'MfeAppLayout',
  appContent: 'MfeAppLayout__content',
  publicLayout: 'PublicLayout',

  // --- Forgot password page ---
  forgotPasswordPage: 'ForgotPasswordPage',
  forgotPasswordForm: 'ForgotPasswordPage__form',
  forgotPasswordEmailInput: 'ForgotPasswordPage__textFieldEmail',
  forgotPasswordSubmitButton: 'ForgotPasswordPage__buttonSubmit',
  forgotPasswordBackLink: 'ForgotPasswordPage__linkBack',
  forgotPasswordSuccess: 'ForgotPasswordPage__success',

  // --- Reset password page ---
  resetPasswordPage: 'ResetPasswordPage',
  resetPasswordForm: 'ResetPasswordPage__form',
  resetPasswordNewInput: 'ResetPasswordPage__textFieldNewPassword',
  resetPasswordConfirmInput: 'ResetPasswordPage__textFieldConfirmPassword',
  resetPasswordSubmitButton: 'ResetPasswordPage__buttonSubmit',

  // --- Resend verification page ---
  resendPage: 'ResendPage',
  resendForm: 'ResendPage__form',
  resendEmailInput: 'ResendPage__textFieldEmail',
  resendSubmitButton: 'ResendPage__buttonSubmit',
  resendBackLink: 'ResendPage__linkBack',

  // --- Verify page ---
  verifyLoading: 'VerifyPage__loading',
  verifySuccess: 'VerifyPage__success',
  verifyFailed: 'VerifyPage__failed',
  verifyInvalid: 'VerifyPage__invalid',

  // --- Success page ---
  successPage: 'SuccessPage',
  successLoginLink: 'SuccessPage__linkLogin',

  // --- Access denied page ---
  accessDeniedPage: 'AccessDeniedPage',
  accessDeniedLoginLink: 'AccessDeniedPage__linkLogin',

  // --- Not found page ---
  notFoundPage: 'NotFoundPage',
  notFoundDashboardLink: 'NotFoundPage__linkDashboard',

  // --- Token exchange page ---
  tokenPage: 'TokenPage',

  // --- Dashboard ---
  dashboardPage: 'DashboardPage',
  dashboardRecentUsersTable: 'DashboardPage__tableRecentUsers',

  // --- Users page ---
  usersPage: 'UsersPage',
  usersRegisterButton: 'UsersPage__buttonRegister',
  registerUserModal: 'RegisterUserModal',
  userDetailDrawer: 'UserDetailDrawer',
  userActivateBtn: 'UserDetailDrawer__buttonActivate',
  userBlockBtn: 'UserDetailDrawer__buttonBlock',
  userUnlockBtn: 'UserDetailDrawer__buttonUnlock',

  // --- Organizations ---
  organizationsPage: 'OrganizationsPage',
  organizationsCreateButton: 'OrganizationsPage__buttonCreate',
  orgForm: 'OrganizationForm',
  orgFieldCode: 'OrganizationForm__textFieldCode',
  orgFieldName: 'OrganizationForm__textFieldName',
  orgDetailPage: 'OrgDetailPage',
  orgDetailBackBtn: 'OrgDetailPage__buttonBack',
  orgDetailTab: 'OrgDetailTab',
  orgDetailForm: 'OrgDetailTab__form',
  orgDetailSaveBtn: 'OrgDetailTab__buttonSave',
  orgDetailCancelBtn: 'OrgDetailTab__buttonCancel',
  orgDetailEditBtn: 'OrgDetailTab__buttonEdit',
  orgMembersTab: 'OrgMembersTab',
  orgMemberAddBtn: 'OrgMembersTab__buttonAdd',
  orgMemberModal: 'OrgMemberModal',
  orgRolesTab: 'OrgRolesTab',
  orgRoleCreateBtn: 'OrgRolesTab__buttonCreate',
  orgRoleModal: 'OrgRoleModal',

  // --- Roles page ---
  rolesPage: 'RolesPage',
  rolesCreateButton: 'RolesPage__buttonCreate',

  // --- Feature flags ---
  featureFlagsPage: 'FeatureFlagsPage',
  featureFlagEditButton: 'FeatureFlagsPage__buttonEdit',
  featureFlagEditModal: 'FeatureFlagEditModal',
  featureFlagOrgPicker: 'FeatureFlagEditModal__orgPicker',

  // --- Org configs ---
  configsPage: 'OrgConfigsPage',
  configsTable: 'OrgConfigsPage__table',
  configViewBtn: 'OrgConfigsPage__buttonView',
  orgConfigOrgsTable: 'OrgConfigDetailPage__tableOrgs',

  // --- Rules ---
  rulesPage: 'RulesPage',
  rulesCreateButton: 'RulesPage__buttonCreate',
  rulesTable: 'RulesPage__table',
  ruleLabelViewBtn: 'RulesPage__buttonViewLabel',
  ruleLabelDetailPage: 'RuleLabelDetailPage',
  fieldsTable: 'RuleLabelDetailPage__tableFields',
  fieldAddButton: 'RuleLabelDetailPage__buttonAddField',
  ruleAddButton: 'RuleLabelDetailPage__buttonAddRule',
  rulesDetailTable: 'RuleLabelDetailPage__tableRules',
  ruleModal: 'RuleFormModal',
  ruleFieldModal: 'FieldFormModal',
  ruleLabelModal: 'RuleLabelFormModal',
  ruleOrgSelect: 'RuleOrgSelect',
  ruleEvaluateForm: 'RuleEvaluatePanel__form',
  ruleEvaluateRun: 'RuleEvaluatePanel__buttonRun',
  ruleEvaluateResult: 'RuleEvaluatePanel__result',
  celGuideModal: 'CelGuideModal',
  clauseRow: 'ClauseBuilder__row',
  clauseAdd: 'ClauseBuilder__buttonAdd',
  clauseRemove: 'ClauseBuilder__buttonRemove',
} as const;

/**
 * Parameterized testids for per-row elements (one element per record id).
 * Each builder returns a BEM `Block__element-<id>` string.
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

/** Build a `[data-testid="..."]` CSS selector from a raw testid value. */
export const byTestId = (id: string): string => `[data-testid="${id}"]`;

/**
 * CodeceptJS-style locators: `{ css: '[data-testid="..."]' }`.
 *
 * @example
 *   import { locators } from '../testIds';
 *   I.fillField(locators.usernameField, 'admin');
 *   I.click(locators.loginButton);
 */
export const locators = Object.fromEntries(
  (Object.keys(testIds) as TestIdKey[]).map((key) => [key, { css: byTestId(testIds[key]) }]),
) as Record<TestIdKey, { css: string }>;
