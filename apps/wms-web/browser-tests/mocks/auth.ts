import type { MessageInitShape } from "@bufbuild/protobuf";
import type { LoginByCodeResponseSchema } from "@vtuanjsorg/api-client";

export function mockLoginByCodeResponse(
  token: string,
): MessageInitShape<typeof LoginByCodeResponseSchema> {
  return {
    token,
    id: "user-e2e",
    name: "E2E User",
    email: "e2e@example.com",
    role: "USER",
    changePassRequired: false,
    expired: BigInt(Date.now() + 3600 * 1000),
    refreshTokenExpired: BigInt(Date.now() + 7 * 24 * 3600 * 1000),
    orgs: [
      {
        id: "org-e2e",
        name: "E2E Organization",
        code: "E2E",
        logoUrl: "",
      },
    ],
  };
}

export function mockLoginByCodeMultiOrgResponse(
  token: string,
): MessageInitShape<typeof LoginByCodeResponseSchema> {
  return {
    token,
    id: "user-e2e",
    name: "E2E User",
    email: "e2e@example.com",
    role: "USER",
    changePassRequired: false,
    expired: BigInt(Date.now() + 3600 * 1000),
    refreshTokenExpired: BigInt(Date.now() + 7 * 24 * 3600 * 1000),
    orgs: [
      { id: "org-alpha", name: "Alpha Corporation", code: "ALPHA", logoUrl: "" },
      { id: "org-beta", name: "Beta Technologies", code: "BETA", logoUrl: "" },
    ],
  };
}

export function mockLoginByCodeNoOrgResponse(
  token: string,
): MessageInitShape<typeof LoginByCodeResponseSchema> {
  return {
    token,
    id: "user-e2e",
    name: "E2E Admin",
    email: "admin@example.com",
    role: "INTERNAL_ADMIN",
    changePassRequired: false,
    expired: BigInt(Date.now() + 3600 * 1000),
    refreshTokenExpired: BigInt(Date.now() + 7 * 24 * 3600 * 1000),
    orgs: [],
  };
}
