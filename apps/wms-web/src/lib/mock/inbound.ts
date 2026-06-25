// In-memory seed data for the Inbound module.

export interface InboundOrder {
  id: string;
  code: string;
  warehouseCode: string;
  transporter: string;
  status: "DRAFT" | "NEW" | "RECEIVING" | "RECEIVED" | "COMPLETED" | "CANCELLED";
  source: "WMS" | "OMS";
  totalValue: number;
  eta: string;
}

export interface ReceiptNote {
  id: string;
  code: string;
  inboundCode: string;
  lotNo: string;
  status: "NEW" | "IN_PROGRESS" | "COMPLETED" | "CANCELLED";
  itemCount: number;
}

export interface PutAwayNote {
  id: string;
  code: string;
  inboundLocation: string;
  status: "NEW" | "IN_PROGRESS" | "COMPLETED";
  itemCount: number;
  isDispatch: boolean;
}

export const inboundOrders: InboundOrder[] = [
  { id: "ib-0001", code: "IB-2406-001", warehouseCode: "WH-HCM", transporter: "Giao Hàng Nhanh", status: "NEW", source: "OMS", totalValue: 125000000, eta: "2026-06-26" },
  { id: "ib-0002", code: "IB-2406-002", warehouseCode: "WH-HCM", transporter: "Self Delivery", status: "RECEIVING", source: "WMS", totalValue: 48000000, eta: "2026-06-25" },
  { id: "ib-0003", code: "IB-2406-003", warehouseCode: "WH-HN", transporter: "Lalamove", status: "RECEIVED", source: "OMS", totalValue: 92000000, eta: "2026-06-24" },
  { id: "ib-0004", code: "IB-2406-004", warehouseCode: "WH-HCM", transporter: "Giao Hàng Nhanh", status: "COMPLETED", source: "WMS", totalValue: 17500000, eta: "2026-06-22" },
  { id: "ib-0005", code: "IB-2406-005", warehouseCode: "WH-HN", transporter: "Ninja Van", status: "DRAFT", source: "WMS", totalValue: 0, eta: "2026-06-28" },
  { id: "ib-0006", code: "IB-2406-006", warehouseCode: "WH-HCM", transporter: "Self Delivery", status: "CANCELLED", source: "OMS", totalValue: 30000000, eta: "2026-06-20" },
];

export const receiptNotes: ReceiptNote[] = [
  { id: "rn-0001", code: "RN-2406-001", inboundCode: "IB-2406-002", lotNo: "LOT-A1", status: "IN_PROGRESS", itemCount: 8 },
  { id: "rn-0002", code: "RN-2406-002", inboundCode: "IB-2406-003", lotNo: "LOT-A2", status: "COMPLETED", itemCount: 12 },
  { id: "rn-0003", code: "RN-2406-003", inboundCode: "IB-2406-004", lotNo: "LOT-A3", status: "COMPLETED", itemCount: 5 },
  { id: "rn-0004", code: "RN-2406-004", inboundCode: "IB-2406-002", lotNo: "LOT-A4", status: "NEW", itemCount: 3 },
];

export const putAwayNotes: PutAwayNote[] = [
  { id: "pa-0001", code: "PA-2406-001", inboundLocation: "IN-DOCK-01", status: "NEW", itemCount: 8, isDispatch: false },
  { id: "pa-0002", code: "PA-2406-002", inboundLocation: "IN-DOCK-01", status: "IN_PROGRESS", itemCount: 12, isDispatch: false },
  { id: "pa-0003", code: "PA-2406-003", inboundLocation: "IN-DOCK-02", status: "COMPLETED", itemCount: 5, isDispatch: true },
];
