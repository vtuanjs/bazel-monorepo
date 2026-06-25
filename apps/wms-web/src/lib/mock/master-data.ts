// In-memory seed data for the Master Data module. Flat records keyed by `id`,
// shaped for direct table rendering. Replaced by wms-service (:4001) later.

export interface Product {
  id: string;
  code: string;
  name: string;
  sku: string;
  barcode: string;
  type: "SINGLE" | "COMBO";
  group: string;
  uom: string;
  storageType: "NORMAL" | "AIR_CONDITION";
  customer: string;
  isUsed: boolean;
}

export interface ProductGroup {
  id: string;
  code: string;
  name: string;
  status: "ACTIVE" | "INACTIVE";
  customer: string;
}

export interface Partner {
  id: string;
  code: string;
  name: string;
  companyName: string;
  phone: string;
  email: string;
  status: "ACTIVATED" | "DEACTIVATE";
  source: "WAREFLEX" | "NON_WAREFLEX";
}

export interface Zone {
  id: string;
  code: string;
  name: string;
  prefix: string;
  type: "FLOOR" | "RACK";
  function: "INBOUND" | "OUTBOUND" | "STORAGE" | "DAMAGED" | "PACKING";
  capacityByTon: number;
  remark: string;
}

export interface WarehouseLocation {
  id: string;
  code: string;
  zoneCode: string;
  function: "INBOUND" | "OUTBOUND" | "STORAGE" | "DAMAGED" | "PACKING";
  status: "AVAILABLE" | "OCCUPIED" | "UNAVAILABLE";
  capacityByTon: number;
  itemCount: number;
}

export interface UnitLoad {
  id: string;
  code: string;
  name: string;
  status: "LOADED" | "EMPTY";
  itemCount: number;
}

export const products: Product[] = [
  { id: "p-0001", code: "ITM-1001", name: "Coca-Cola 330ml Can", sku: "CC-330", barcode: "8935001100012", type: "SINGLE", group: "Beverages", uom: "Can", storageType: "NORMAL", customer: "Acme Foods", isUsed: true },
  { id: "p-0002", code: "ITM-1002", name: "Pepsi 1.5L Bottle", sku: "PP-1500", barcode: "8935001100029", type: "SINGLE", group: "Beverages", uom: "Bottle", storageType: "NORMAL", customer: "Acme Foods", isUsed: true },
  { id: "p-0003", code: "ITM-1003", name: "Frozen Chicken Breast 1kg", sku: "FC-1000", barcode: "8935001100036", type: "SINGLE", group: "Frozen", uom: "Pack", storageType: "AIR_CONDITION", customer: "Nordic Cold", isUsed: true },
  { id: "p-0004", code: "ITM-1004", name: "Combo Snack Box", sku: "CSB-001", barcode: "8935001100043", type: "COMBO", group: "Snacks", uom: "Box", storageType: "NORMAL", customer: "Acme Foods", isUsed: true },
  { id: "p-0005", code: "ITM-1005", name: "Mineral Water 500ml", sku: "MW-500", barcode: "8935001100050", type: "SINGLE", group: "Beverages", uom: "Bottle", storageType: "NORMAL", customer: "BlueSpring", isUsed: false },
  { id: "p-0006", code: "ITM-1006", name: "Ice Cream Tub 1L", sku: "IC-1000", barcode: "8935001100067", type: "SINGLE", group: "Frozen", uom: "Tub", storageType: "AIR_CONDITION", customer: "Nordic Cold", isUsed: true },
  { id: "p-0007", code: "ITM-1007", name: "Instant Noodles 75g", sku: "IN-075", barcode: "8935001100074", type: "SINGLE", group: "Dry Goods", uom: "Pack", storageType: "NORMAL", customer: "Acme Foods", isUsed: true },
  { id: "p-0008", code: "ITM-1008", name: "Potato Chips 150g", sku: "PC-150", barcode: "8935001100081", type: "SINGLE", group: "Snacks", uom: "Bag", storageType: "NORMAL", customer: "Acme Foods", isUsed: true },
];

export const productGroups: ProductGroup[] = [
  { id: "pg-0001", code: "GRP-01", name: "Beverages", status: "ACTIVE", customer: "Acme Foods" },
  { id: "pg-0002", code: "GRP-02", name: "Frozen", status: "ACTIVE", customer: "Nordic Cold" },
  { id: "pg-0003", code: "GRP-03", name: "Snacks", status: "ACTIVE", customer: "Acme Foods" },
  { id: "pg-0004", code: "GRP-04", name: "Dry Goods", status: "ACTIVE", customer: "Acme Foods" },
  { id: "pg-0005", code: "GRP-05", name: "Seasonal", status: "INACTIVE", customer: "BlueSpring" },
];

export const partners: Partner[] = [
  { id: "pt-0001", code: "CUS-001", name: "Acme Foods", companyName: "Acme Foods Co., Ltd", phone: "+84 28 1234 5678", email: "ops@acmefoods.vn", status: "ACTIVATED", source: "WAREFLEX" },
  { id: "pt-0002", code: "CUS-002", name: "Nordic Cold", companyName: "Nordic Cold Chain JSC", phone: "+84 28 2345 6789", email: "logistics@nordiccold.vn", status: "ACTIVATED", source: "WAREFLEX" },
  { id: "pt-0003", code: "CUS-003", name: "BlueSpring", companyName: "BlueSpring Water Co.", phone: "+84 28 3456 7890", email: "contact@bluespring.vn", status: "DEACTIVATE", source: "NON_WAREFLEX" },
  { id: "pt-0004", code: "CUS-004", name: "GreenMart", companyName: "GreenMart Retail JSC", phone: "+84 28 4567 8901", email: "supply@greenmart.vn", status: "ACTIVATED", source: "NON_WAREFLEX" },
];

export const zones: Zone[] = [
  { id: "z-0001", code: "ZON-IN", name: "Inbound Staging", prefix: "IN", type: "FLOOR", function: "INBOUND", capacityByTon: 50, remark: "Receiving dock area" },
  { id: "z-0002", code: "ZON-A", name: "Storage A", prefix: "A", type: "RACK", function: "STORAGE", capacityByTon: 200, remark: "Ambient racking" },
  { id: "z-0003", code: "ZON-B", name: "Cold Storage B", prefix: "B", type: "RACK", function: "STORAGE", capacityByTon: 120, remark: "Refrigerated" },
  { id: "z-0004", code: "ZON-OUT", name: "Outbound Staging", prefix: "OUT", type: "FLOOR", function: "OUTBOUND", capacityByTon: 40, remark: "Dispatch area" },
  { id: "z-0005", code: "ZON-DMG", name: "Damaged Goods", prefix: "DMG", type: "FLOOR", function: "DAMAGED", capacityByTon: 10, remark: "Quarantine" },
];

export const locations: WarehouseLocation[] = [
  { id: "l-0001", code: "A-01-01-01", zoneCode: "ZON-A", function: "STORAGE", status: "OCCUPIED", capacityByTon: 2, itemCount: 3 },
  { id: "l-0002", code: "A-01-01-02", zoneCode: "ZON-A", function: "STORAGE", status: "AVAILABLE", capacityByTon: 2, itemCount: 0 },
  { id: "l-0003", code: "A-01-02-01", zoneCode: "ZON-A", function: "STORAGE", status: "OCCUPIED", capacityByTon: 2, itemCount: 5 },
  { id: "l-0004", code: "B-01-01-01", zoneCode: "ZON-B", function: "STORAGE", status: "OCCUPIED", capacityByTon: 1.5, itemCount: 2 },
  { id: "l-0005", code: "B-01-01-02", zoneCode: "ZON-B", function: "STORAGE", status: "UNAVAILABLE", capacityByTon: 1.5, itemCount: 0 },
  { id: "l-0006", code: "IN-DOCK-01", zoneCode: "ZON-IN", function: "INBOUND", status: "AVAILABLE", capacityByTon: 5, itemCount: 0 },
  { id: "l-0007", code: "OUT-DOCK-01", zoneCode: "ZON-OUT", function: "OUTBOUND", status: "OCCUPIED", capacityByTon: 5, itemCount: 8 },
];

export const unitLoads: UnitLoad[] = [
  { id: "ul-0001", code: "PLT-0001", name: "Pallet 0001", status: "LOADED", itemCount: 12 },
  { id: "ul-0002", code: "PLT-0002", name: "Pallet 0002", status: "EMPTY", itemCount: 0 },
  { id: "ul-0003", code: "PLT-0003", name: "Pallet 0003", status: "LOADED", itemCount: 6 },
  { id: "ul-0004", code: "PLT-0004", name: "Pallet 0004", status: "LOADED", itemCount: 20 },
  { id: "ul-0005", code: "PLT-0005", name: "Pallet 0005", status: "EMPTY", itemCount: 0 },
];
