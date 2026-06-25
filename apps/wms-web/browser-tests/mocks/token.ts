import type { MessageInitShape } from "@bufbuild/protobuf";
import type { GenerateTokenResponseSchema } from "@vtuanjsorg/api-client";

/**
 * GenerateToken response. A factory (not a constant) because the access token
 * is a runtime-minted JWT and the expiries are relative to now. Used to satisfy
 * the route guard's on-load refresh when access-token persistence is off.
 */
export function mockGenerateTokenResponse(
  token: string,
): MessageInitShape<typeof GenerateTokenResponseSchema> {
  return {
    accessToken: token,
    accessTokenExpiresAt: BigInt(Date.now() + 3600 * 1000),
    refreshToken: "",
    refreshTokenExpiresAt: BigInt(Date.now() + 7 * 24 * 3600 * 1000),
  };
}
