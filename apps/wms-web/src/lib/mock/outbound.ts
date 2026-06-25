// In-memory seed data for the Outbound module.

export interface OutboundOrder {
  id: string;
  code: string;
  type: "B2B" | "B2C" | "B2B_BATCH";
  priority: "URGENT" | "HIGH" | "NORMAL";
  status:
    | "DRAFT"
    | "NEW"
    | "ACCEPTED"
    | "PICKING"
    | "PICKED"
    | "PACKING"
    | "PACKED"
    | "COMPLETED"
    | "CANCELLED";
  customer: string;
  totalValue: number;
  etd: string;
}

export interface Picklist {
  id: string;
  code: string;
  status: "NEW" | "IN_PROGRESS" | "COMPLETED" | "CANCELLED";
  itemCount: number;
  assignee: string;
}

export interface Packing {
  id: string;
  code: string;
  status: "NEW" | "IN_PROGRESS" | "COMPLETED";
  itemCount: number;
}

export interface DeliveryNote {
  id: string;
  code: string;
  type: "B2B" | "B2C";
  status: "WAITING_FOR_DELIVER" | "DELIVERED";
  customer: string;
}

export const outboundOrders: OutboundOrder[] = [
  { id: "ob-0001", code: "OB-2406-001", type: "B2C", priority: "URGENT", status: "PICKING", customer: "GreenMart", totalValue: 5400000, etd: "2026-06-25" },
  { id: "ob-0002", code: "OB-2406-002", type: "B2B", priority: "HIGH", status: "NEW", customer: "Acme Foods", totalValue: 88000000, etd: "2026-06-26" },
  { id: "ob-0003", code: "OB-2406-003", type: "B2B_BATCH", priority: "NORMAL", status: "PACKING", customer: "GreenMart", totalValue: 23000000, etd: "2026-06-27" },
  { id: "ob-0004", code: "OB-2406-004", type: "B2C", priority: "NORMAL", status: "COMPLETED", customer: "BlueSpring", totalValue: 1200000, etd: "2026-06-23" },
  { id: "ob-0005", code: "OB-2406-005", type: "B2B", priority: "HIGH", status: "ACCEPTED", customer: "Nordic Cold", totalValue: 64000000, etd: "2026-06-28" },
  { id: "ob-0006", code: "OB-2406-006", type: "B2C", priority: "URGENT", status: "CANCELLED", customer: "GreenMart", totalValue: 800000, etd: "2026-06-22" },
];

export const picklists: Picklist[] = [
  { id: "pl-0001", code: "PL-2406-001", status: "IN_PROGRESS", itemCount: 14, assignee: "Tran Van A" },
  { id: "pl-0002", code: "PL-2406-002", status: "NEW", itemCount: 6, assignee: "Le Thi B" },
  { id: "pl-0003", code: "PL-2406-003", status: "COMPLETED", itemCount: 9, assignee: "Tran Van A" },
  { id: "pl-0004", code: "PL-2406-004", status: "CANCELLED", itemCount: 2, assignee: "Pham Van C" },
];

export const packings: Packing[] = [
  { id: "pk-0001", code: "PK-2406-001", status: "IN_PROGRESS", itemCount: 14 },
  { id: "pk-0002", code: "PK-2406-002", status: "NEW", itemCount: 6 },
  { id: "pk-0003", code: "PK-2406-003", status: "COMPLETED", itemCount: 9 },
];

export const deliveryNotes: DeliveryNote[] = [
  { id: "dn-0001", code: "DN-2406-001", type: "B2C", status: "WAITING_FOR_DELIVER", customer: "GreenMart" },
  { id: "dn-0002", code: "DN-2406-002", type: "B2B", status: "DELIVERED", customer: "Acme Foods" },
  { id: "dn-0003", code: "DN-2406-003", type: "B2C", status: "DELIVERED", customer: "BlueSpring" },
];
