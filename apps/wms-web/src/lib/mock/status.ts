import type { StatusTone } from "@vtuanjsorg/ui";

/**
 * Maps a WMS status/enum string to a StatusTag tone. Unknown values fall back
 * to "default". Keeps the colour vocabulary consistent across every list.
 */
const TONE_BY_STATUS: Record<string, StatusTone> = {
  // generic / lifecycle
  DRAFT: "default",
  NEW: "processing",
  IN_PROGRESS: "processing",
  RECEIVING: "processing",
  PICKING: "processing",
  PACKING: "processing",
  RECEIVED: "success",
  PICKED: "success",
  PACKED: "success",
  COMPLETED: "success",
  ACCEPTED: "success",
  DELIVERED: "success",
  HANDOVER: "success",
  CANCELLED: "error",
  // master data
  ACTIVATED: "success",
  ACTIVE: "success",
  DEACTIVATE: "error",
  INACTIVE: "default",
  // locations
  AVAILABLE: "success",
  OCCUPIED: "processing",
  UNAVAILABLE: "error",
  // unit loads
  LOADED: "success",
  EMPTY: "default",
  // delivery
  WAITING_FOR_DELIVER: "warning",
  // priority
  URGENT: "error",
  HIGH: "warning",
  NORMAL: "default",
};

export function statusTone(status: string): StatusTone {
  return TONE_BY_STATUS[status] ?? "default";
}
