import type { MessageInitShape } from "@bufbuild/protobuf";
import type { ListOrganizationsResponseSchema } from "@vtuanjsorg/api-client";

export const mockListOrganizationsResponse: MessageInitShape<
  typeof ListOrganizationsResponseSchema
> = {
  organizations: [
    {
      id: "org-1",
      code: "ORG001",
      name: "Test Organisation",
      locked: false,
    },
  ],
  pagination: { total: 1, skip: 0, limit: 10, offset: "" },
};
