import type { MessageInitShape } from "@bufbuild/protobuf";
import type {
  ListProductGroupsResponseSchema,
  CreateProductGroupResponseSchema,
  DeleteProductGroupResponseSchema,
} from "@vtuanjsorg/api-client";

export const mockListProductGroupsResponse: MessageInitShape<
  typeof ListProductGroupsResponseSchema
> = {
  productGroups: [
    {
      id: "pg-0001",
      orgId: "org-e2e",
      code: "GRP-01",
      name: "Beverages",
      remark: "",
    },
    {
      id: "pg-0002",
      orgId: "org-e2e",
      code: "GRP-02",
      name: "Frozen",
      remark: "Cold items",
    },
  ],
  total: 2,
};

export const mockCreateProductGroupResponse: MessageInitShape<
  typeof CreateProductGroupResponseSchema
> = {
  productGroup: {
    id: "pg-9001",
    orgId: "org-e2e",
    code: "GRP-99",
    name: "Snacks",
    remark: "",
  },
};

export const mockDeleteProductGroupResponse: MessageInitShape<
  typeof DeleteProductGroupResponseSchema
> = {
  success: true,
};
