import type { MessageInitShape } from "@bufbuild/protobuf";
import type {
  ListWarehouseZonesResponseSchema,
  CreateWarehouseZoneResponseSchema,
  DeleteWarehouseZoneResponseSchema,
} from "@vtuanjsorg/api-client";

export const mockListWarehouseZonesResponse: MessageInitShape<
  typeof ListWarehouseZonesResponseSchema
> = {
  warehouseZones: [
    {
      id: "zone-0001",
      orgId: "org-e2e",
      code: "Z-001",
      name: "Main Storage",
      remark: "Primary zone",
      totalRows: 5,
      totalColumns: 10,
      totalLevels: 3,
    },
    {
      id: "zone-0002",
      orgId: "org-e2e",
      code: "Z-002",
      name: "Cold Storage",
      remark: "",
      totalRows: 3,
      totalColumns: 6,
      totalLevels: 2,
    },
  ],
  total: 2,
};

export const mockCreateWarehouseZoneResponse: MessageInitShape<
  typeof CreateWarehouseZoneResponseSchema
> = {
  warehouseZone: {
    id: "zone-9001",
    orgId: "org-e2e",
    code: "Z-9001",
    name: "New Zone",
    remark: "",
    totalRows: 2,
    totalColumns: 4,
    totalLevels: 1,
  },
};

export const mockDeleteWarehouseZoneResponse: MessageInitShape<
  typeof DeleteWarehouseZoneResponseSchema
> = {
  success: true,
};
