import type { MessageInitShape } from "@bufbuild/protobuf";
import type { ListRolesResponseSchema } from "@vtuanjsorg/api-client";

export const mockListRolesResponse: MessageInitShape<
  typeof ListRolesResponseSchema
> = {
  roles: [
    {
      id: "role-1",
      name: "Admin",
      description: "System administrator",
    },
  ],
};
