import type { MessageInitShape } from "@bufbuild/protobuf";
import type {
  DirectLoginResponseSchema,
  LoginByCodeResponseSchema,
  LoginResponseSchema,
} from "@vtuanjsorg/api-client";

export const mockLoginResponse: MessageInitShape<typeof LoginResponseSchema> = {
  code: "e2e-code",
};

export function mockDirectLoginResponse(
  token: string,
): MessageInitShape<typeof DirectLoginResponseSchema> {
  const nowMs = Date.now();
  return {
    token,
    expired: BigInt(nowMs + 3600 * 1000),
    refreshTokenExpired: BigInt(nowMs + 7 * 86400 * 1000),
    id: "user-e2e",
    name: "E2E Admin",
    email: "e2e@example.com",
    role: "admin",
    changePassRequired: false,
  };
}

export function mockLoginByCodeResponse(
  token: string,
): MessageInitShape<typeof LoginByCodeResponseSchema> {
  const nowMs = Date.now();
  return {
    token,
    expired: BigInt(nowMs + 3600 * 1000),
    refreshTokenExpired: BigInt(nowMs + 7 * 86400 * 1000),
    id: "user-e2e",
    name: "E2E Admin",
    email: "e2e@example.com",
    role: "admin",
    changePassRequired: false,
  };
}
