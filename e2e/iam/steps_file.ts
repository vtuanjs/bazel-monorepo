import { actor } from 'codeceptjs';

export default function () {
  return actor({
    // Canonical login referenced by the `auth` plugin and "Given I am logged in".
    // Delegates to loginPage so the flow has a single source of truth.
    async login() {
      const { loginPage } = inject();
      await loginPage.signIn(
        process.env.IAM_USERNAME ?? 'internal.admin@vtuan.js',
        process.env.IAM_PASSWORD ?? '123456',
      );
    },
  });
}
