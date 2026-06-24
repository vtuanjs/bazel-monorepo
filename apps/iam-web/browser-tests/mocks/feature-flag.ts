import type { MessageInitShape } from "@bufbuild/protobuf";
import type {
  GetAllOrgsForFlagResponseSchema,
  ListFeatureFlagsResponseSchema,
  ListOrgsResponseSchema,
} from "@vtuanjsorg/api-client";

export const mockListFeatureFlagsResponse: MessageInitShape<
  typeof ListFeatureFlagsResponseSchema
> = {
  featureFlags: [
    {
      id: "ff-1",
      name: "feature-a",
      description: "Test feature flag",
      enabled: true,
      inverse: false,
      orgIds: ["org-1"],
    },
  ],
  pagination: { total: 1, skip: 0, limit: 10, offset: "" },
};

export const mockListOrgsResponse: MessageInitShape<
  typeof ListOrgsResponseSchema
> = {
  orgs: [
    { id: "org-1", name: "Acme Inc.", selected: true },
    { id: "org-2", name: "Globex", selected: false },
  ],
  pagination: { total: 2, skip: 0, limit: 20, offset: "" },
};

export const mockGetAllOrgsForFlagResponse: MessageInitShape<
  typeof GetAllOrgsForFlagResponseSchema
> = {
  orgs: [{ id: "org-1", name: "Acme Inc." }],
};
