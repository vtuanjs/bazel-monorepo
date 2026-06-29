import type { MessageInitShape } from "@bufbuild/protobuf";
import type { ListConfigsResponseSchema } from "@vtuanjsorg/api-client";

export const mockListConfigsResponse: MessageInitShape<
  typeof ListConfigsResponseSchema
> = {
  configs: [],
  pagination: { total: 0, skip: 0, limit: 20 },
};
