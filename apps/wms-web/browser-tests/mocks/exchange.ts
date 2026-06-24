import type { MessageInitShape } from "@bufbuild/protobuf";
import type { ExchangeTokenResponseSchema } from "@vtuanjsorg/api-client";

export function mockExchangeTokenResponse(
  token: string,
): MessageInitShape<typeof ExchangeTokenResponseSchema> {
  return {
    accessToken: token,
    accessTokenExpiresAt: BigInt(Date.now() + 3600 * 1000),
    refreshToken: "",
    refreshTokenExpiresAt: BigInt(Date.now() + 7 * 24 * 3600 * 1000),
  };
}
