---
paths: ["**/browser-tests/specs/**"]
---

# Browser Test Specs

Playwright specs for `apps/<domain>-web`. Tests intercept Connect-RPC calls with `stubConnect()` and assert rendered UI via Playwright selectors.

## Typed mocks — mandatory

Never pass a bare `{}` or an untyped object literal to `stubConnect`. All mock response bodies must be typed constants imported from `browser-tests/mocks/`.

```ts
// BAD — no type safety, silent when proto changes
await stubConnect(authedPage, "iam.v1.UserService/ListUsers", {});
await stubConnect(authedPage, "iam.v1.UserService/ListUsers", { users: [{ id: "1" }] });

// GOOD — typed, breaks at compile time when proto changes
import { mockListUsersResponse } from "../mocks";
await stubConnect(authedPage, "iam.v1.UserService/ListUsers", mockListUsersResponse);
```

## Adding a new mock

Add a file per service under `browser-tests/mocks/<service>.ts`, then re-export it from `browser-tests/mocks/index.ts`.

Each mock is typed with `MessageInitShape<typeof SomeResponseSchema>` from `@bufbuild/protobuf`:

```ts
// browser-tests/mocks/user.ts
import type { MessageInitShape } from "@bufbuild/protobuf";
import type { ListUsersResponseSchema } from "@vtuanjsorg/api-client";

export const mockListUsersResponse: MessageInitShape<
  typeof ListUsersResponseSchema
> = {
  users: [
    {
      id: "user-1",
      email: "alice@example.com",
      name: "Alice",
      role: "admin",
      activated: true,
      locked: false,
      changePassRequired: false,
    },
  ],
  pagination: { total: 1, skip: 0, limit: 10, offset: "" },
};
```

- Import `type { SomeResponseSchema }` (type-only) from `@vtuanjsorg/api-client` — all `*Schema` descriptors are exported from the barrel.
- `MessageInitShape<typeof Schema>` makes all fields optional and validates nested messages recursively — no `$typeName` or `$unknown` needed.
- Include realistic field values, not empty strings or zeros, so render assertions can verify actual content.
- When a response type needs a runtime-generated value (e.g. a minted JWT token), export a factory function instead of a constant.

## Mock folder layout

```
browser-tests/
  mocks/
    auth.ts          — LoginResponse, LoginByCodeResponse
    feature-flag.ts  — ListFeatureFlagsResponse
    organization.ts  — ListOrganizationsResponse
    role.ts          — ListRolesResponse
    user.ts          — ListUsersResponse
    index.ts         — barrel re-export
  specs/
    *.spec.ts        — import from "../mocks"
```

One file per proto service. Add a new file when a spec targets a service not yet covered; never put mocks inline in spec files.

## Spec conventions

- Use `authedPage` (pre-authenticated fixture) for private-route specs; use bare `page` only for public flows (login, etc.).
- Stub RPCs **before** `goto()` — `page.route()` must be registered before the navigation triggers requests.
- Prefer `getByTestId` for structural anchors (`data-testid="users-page"`) and `getByRole` for interactive elements (table, dialog, button).
- Assert rendered data from the mock when adding new tests — e.g. check that a user's name or email appears in the table row, not just that the table exists.
- `smoke.spec.ts` and `org-configs.spec.ts` intentionally have no RPC stubs; keep them that way unless the page behaviour changes.

## Locale & selectors

- Selectors must be locale-agnostic: `getByRole`, `getByTestId`, `type=submit`. Never target translated label text.
- Default locale is `vi`; use the `/en` route prefix to test in English.
- Add `data-testid` to app elements when a stable hook is needed — prefer it over AntD CSS classes.

## Don't

- Don't put e2e under Bazel or in `just check` — too slow and browsers aren't hermetic; run via `just browser` only.
- Don't assert on translated text strings.
- Don't use `sleep` — rely on Playwright's web-first auto-waiting assertions.
