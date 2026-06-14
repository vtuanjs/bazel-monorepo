import type { MessageInitShape } from "@bufbuild/protobuf";
import type {
  LoginByCodeResponseSchema,
  LoginResponseSchema,
} from "@vtuanjsorg/api-client";

export const mockLoginResponse: MessageInitShape<typeof LoginResponseSchema> = {
  code: "e2e-code",
};

export function mockLoginByCodeResponse(
  token: string,
): MessageInitShape<typeof LoginByCodeResponseSchema> {
  return {
    token,
    id: "user-e2e",
    name: "E2E Admin",
    email: "e2e@example.com",
    role: "admin",
    changePassRequired: false,
  };
}
