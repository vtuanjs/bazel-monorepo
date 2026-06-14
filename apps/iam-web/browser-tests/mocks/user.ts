import type { MessageInitShape } from "@bufbuild/protobuf";
import type { ListUsersResponseSchema } from "@vtuanjsorg/api-client";

export const mockListUsersResponse: MessageInitShape<
  typeof ListUsersResponseSchema
> = {
  users: [
    {
      id: "user-1",
      email: "alice@example.com",
      name: "Alice",
      firstName: "Alice",
      lastName: "",
      role: "admin",
      activated: true,
      locked: false,
      changePassRequired: false,
    },
  ],
  pagination: { total: 1, skip: 0, limit: 10, offset: "" },
};
