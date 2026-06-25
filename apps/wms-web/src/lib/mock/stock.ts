// In-memory seed data for the Stock Control module.

export interface InventoryRow {
  id: string;
  itemCode: string;
  itemName: string;
  batchNo: string;
  locationCode: string;
  quantity: number;
  uom: string;
  expiryDate: string;
}

export interface AdjustRequest {
  id: string;
  code: string;
  reason:
    | "GOODS_NOT_FOUND"
    | "SERIOUS_DAMAGE"
    | "DATA_ENTRY_ERROR"
    | "LIQUIDATION"
    | "OTHER";
  itemCount: number;
  remark: string;
}

export interface TransferRequest {
  id: string;
  code: string;
  fromLocation: string;
  toLocation: string;
  itemCount: number;
  remark: string;
}

export const inventories: InventoryRow[] = [
  { id: "iv-0001", itemCode: "ITM-1001", itemName: "Coca-Cola 330ml Can", batchNo: "LOT-A1", locationCode: "A-01-01-01", quantity: 480, uom: "Can", expiryDate: "2027-01-15" },
  { id: "iv-0002", itemCode: "ITM-1002", itemName: "Pepsi 1.5L Bottle", batchNo: "LOT-A1", locationCode: "A-01-02-01", quantity: 120, uom: "Bottle", expiryDate: "2026-12-01" },
  { id: "iv-0003", itemCode: "ITM-1003", itemName: "Frozen Chicken Breast 1kg", batchNo: "LOT-B2", locationCode: "B-01-01-01", quantity: 60, uom: "Pack", expiryDate: "2026-09-30" },
  { id: "iv-0004", itemCode: "ITM-1006", itemName: "Ice Cream Tub 1L", batchNo: "LOT-B3", locationCode: "B-01-01-01", quantity: 35, uom: "Tub", expiryDate: "2026-08-10" },
  { id: "iv-0005", itemCode: "ITM-1007", itemName: "Instant Noodles 75g", batchNo: "LOT-A4", locationCode: "A-01-02-01", quantity: 1500, uom: "Pack", expiryDate: "2027-03-20" },
  { id: "iv-0006", itemCode: "ITM-1008", itemName: "Potato Chips 150g", batchNo: "LOT-A4", locationCode: "A-01-01-03", quantity: 220, uom: "Bag", expiryDate: "2026-11-05" },
];

export const adjustRequests: AdjustRequest[] = [
  { id: "aj-0001", code: "ADJ-2406-001", reason: "SERIOUS_DAMAGE", itemCount: 3, remark: "Forklift damage in zone A" },
  { id: "aj-0002", code: "ADJ-2406-002", reason: "DATA_ENTRY_ERROR", itemCount: 1, remark: "Miscount on receiving" },
  { id: "aj-0003", code: "ADJ-2406-003", reason: "GOODS_NOT_FOUND", itemCount: 2, remark: "Cycle count discrepancy" },
];

export const transferRequests: TransferRequest[] = [
  { id: "tf-0001", code: "TRF-2406-001", fromLocation: "A-01-01-01", toLocation: "A-01-02-01", itemCount: 2, remark: "Consolidation" },
  { id: "tf-0002", code: "TRF-2406-002", fromLocation: "B-01-01-01", toLocation: "B-01-01-02", itemCount: 1, remark: "Rebalance cold storage" },
  { id: "tf-0003", code: "TRF-2406-003", fromLocation: "IN-DOCK-01", toLocation: "A-01-01-02", itemCount: 4, remark: "Move from dock" },
];
