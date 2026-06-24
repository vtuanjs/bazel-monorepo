import type { MessageInitShape } from "@bufbuild/protobuf";
import type { GetCurrentUserResponseSchema } from "@vtuanjsorg/api-client";

export const mockGetCurrentUserResponse: MessageInitShape<
  typeof GetCurrentUserResponseSchema
> = {
  user: {
    id: "user-e2e",
    email: "e2e@example.com",
    name: "E2E User",
    role: "USER",
    activated: true,
    locked: false,
    changePassRequired: false,
  },
  org: {
    id: "org-e2e",
    name: "E2E Organization",
    code: "E2E",
  },
  orgRoles: ["Developer"],
};
