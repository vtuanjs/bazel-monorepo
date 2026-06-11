import type { Timestamp } from "@bufbuild/protobuf/wkt";

/**
 * formatTimestamp renders a protobuf Timestamp as a locale date-time string.
 * Returns "-" when the value is missing.
 */
export function formatTimestamp(ts?: Timestamp): string {
  if (!ts) return "-";
  const millis = Number(ts.seconds) * 1000 + Math.floor(ts.nanos / 1e6);
  if (!Number.isFinite(millis)) return "-";
  return new Date(millis).toLocaleString();
}
