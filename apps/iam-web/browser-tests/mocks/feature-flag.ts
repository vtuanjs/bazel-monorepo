import type { MessageInitShape } from "@bufbuild/protobuf";
import type { ListFeatureFlagsResponseSchema } from "@vtuanjsorg/api-client";

export const mockListFeatureFlagsResponse: MessageInitShape<
  typeof ListFeatureFlagsResponseSchema
> = {
  featureFlags: [
    {
      id: "ff-1",
      name: "feature-a",
      description: "Test feature flag",
      enabled: true,
      orgPercentage: 100,
    },
  ],
  pagination: { total: 1, skip: 0, limit: 10, offset: "" },
};
