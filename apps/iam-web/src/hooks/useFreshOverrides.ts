import { useCallback, useEffect, useMemo, useState } from "react";
import type { Timestamp } from "@bufbuild/protobuf/wkt";

/**
 * A record that can be merged: identified by `id` and versioned by `updatedAt`.
 */
interface Versioned {
  id: string;
  updatedAt?: Timestamp;
}

/** Milliseconds since epoch for a protobuf Timestamp (0 when absent). */
function toMillis(ts?: Timestamp): number {
  if (!ts) return 0;
  return Number(ts.seconds) * 1000 + Math.floor(ts.nanos / 1e6);
}

/** True when `a` is strictly newer than `b`. */
function isNewer(a?: Timestamp, b?: Timestamp): boolean {
  return toMillis(a) > toMillis(b);
}

/**
 * useFreshOverrides masks read-replica replication lag in list views.
 *
 * After a mutation the server returns the updated entity (with a fresh
 * `updatedAt`). Pass it to `remember`; until the (possibly lagging) list query
 * catches up, the remembered copy is merged over the matching list row by id.
 * Once a refetched row's `updatedAt` is >= the remembered one, the replica has
 * caught up and the override is dropped automatically.
 *
 * `list` must be a stable reference (memoize it) so reconciliation only runs
 * when the data actually changes.
 */
export function useFreshOverrides<T extends Versioned>(
  list: T[],
): { records: T[]; remember: (record: T) => void } {
  const [overrides, setOverrides] = useState<Record<string, T>>({});

  const remember = useCallback((record: T) => {
    setOverrides((prev) => ({ ...prev, [record.id]: record }));
  }, []);

  // Drop overrides the server list has caught up to (replica no longer lagging).
  useEffect(() => {
    setOverrides((prev) => {
      if (Object.keys(prev).length === 0) return prev;
      let changed = false;
      const next = { ...prev };
      for (const row of list) {
        const override = next[row.id];
        if (override && !isNewer(override.updatedAt, row.updatedAt)) {
          delete next[row.id];
          changed = true;
        }
      }
      return changed ? next : prev;
    });
  }, [list]);

  const records = useMemo(() => {
    if (Object.keys(overrides).length === 0) return list;
    return list.map((row) => {
      const override = overrides[row.id];
      return override && isNewer(override.updatedAt, row.updatedAt)
        ? override
        : row;
    });
  }, [list, overrides]);

  return { records, remember };
}
