import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import freshRow from "@/styles/freshRow.module.scss";

/**
 * How long a freshly created/updated row stays flagged in `pendingIds`. The
 * flag is time-based, not lag-based, so it is visible even when the read replica
 * has no lag (e.g. local dev), where the override otherwise reconciles instantly.
 */
const HIGHLIGHT_DURATION_MS = 3000;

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

export interface FreshOverrides<T> {
  /** The list with pending create/update/delete operations applied. */
  records: T[];
  /**
   * Ids of records flagged as freshly created/updated. An id is added by
   * `remember` and removed after `HIGHLIGHT_DURATION_MS` (or immediately by
   * `forget`). Use it to visually highlight just-mutated rows; unlike the
   * override masking, this is time-based so it shows even without replica lag.
   */
  pendingIds: ReadonlySet<string>;
  /**
   * Record a created or updated entity returned by a mutation. If the id is not
   * yet in the list it is inserted (prepended) as a pending create; if it is, a
   * newer copy overrides the stale row. Reconciled automatically once the list
   * catches up.
   */
  remember: (record: T) => void;
  /**
   * Tombstone a deleted id so it is hidden from the list until the replica stops
   * returning it. Also discards any pending create/update for that id.
   */
  forget: (id: string) => void;
}

/**
 * useFreshOverrides masks read-replica replication lag in list views.
 *
 * A mutation's response (the created/updated entity, with a fresh `updatedAt`)
 * is fed to `remember`; a deleted id is fed to `forget`. Until the lagging list
 * query catches up, these pending operations are applied on top of the fetched
 * data — created rows are inserted, updated rows override their stale copy by
 * id, and deleted rows are filtered out. Each pending op drops itself as soon
 * as the refetched list reflects it (`updatedAt` caught up, row present for a
 * create, or row gone for a delete), handing authority back to the server.
 *
 * `list` must be a stable reference (memoize it) so reconciliation only runs
 * when the data actually changes.
 *
 * Caveats: with server-side pagination an inserted create or hidden delete only
 * reconciles on the page that actually contains (or drops) the row; the
 * server's `total` count is not adjusted.
 */
export function useFreshOverrides<T extends Versioned>(
  list: T[],
): FreshOverrides<T> {
  // Upserts (create + update) keyed by id; tombstones for deletes.
  const [overrides, setOverrides] = useState<Record<string, T>>({});
  const [tombstones, setTombstones] = useState<ReadonlySet<string>>(
    () => new Set(),
  );

  // Time-based highlight flags, independent of the override/tombstone masking.
  const [pendingIds, setPendingIds] = useState<ReadonlySet<string>>(
    () => new Set(),
  );
  const highlightTimers = useRef<Map<string, ReturnType<typeof setTimeout>>>(
    new Map(),
  );

  const clearHighlight = useCallback((id: string) => {
    const handle = highlightTimers.current.get(id);
    if (handle) {
      clearTimeout(handle);
      highlightTimers.current.delete(id);
    }
    setPendingIds((prev) => {
      if (!prev.has(id)) return prev;
      const next = new Set(prev);
      next.delete(id);
      return next;
    });
  }, []);

  const remember = useCallback(
    (record: T) => {
      setOverrides((prev) => ({ ...prev, [record.id]: record }));
      // A re-created id is no longer deleted.
      setTombstones((prev) => {
        if (!prev.has(record.id)) return prev;
        const next = new Set(prev);
        next.delete(record.id);
        return next;
      });
      // Flag the row as fresh, then auto-clear after the highlight window.
      setPendingIds((prev) => {
        if (prev.has(record.id)) return prev;
        const next = new Set(prev);
        next.add(record.id);
        return next;
      });
      const existing = highlightTimers.current.get(record.id);
      if (existing) clearTimeout(existing);
      highlightTimers.current.set(
        record.id,
        setTimeout(() => clearHighlight(record.id), HIGHLIGHT_DURATION_MS),
      );
    },
    [clearHighlight],
  );

  const forget = useCallback(
    (id: string) => {
      // A deleted row should not stay highlighted.
      clearHighlight(id);
      setTombstones((prev) => {
        if (prev.has(id)) return prev;
        const next = new Set(prev);
        next.add(id);
        return next;
      });
      // A deleted id supersedes any pending create/update for it.
      setOverrides((prev) => {
        if (!(id in prev)) return prev;
        const next = { ...prev };
        delete next[id];
        return next;
      });
    },
    [clearHighlight],
  );

  // Clear any outstanding highlight timers on unmount.
  useEffect(() => {
    const timers = highlightTimers.current;
    return () => {
      timers.forEach((handle) => clearTimeout(handle));
      timers.clear();
    };
  }, []);

  // Drop pending ops the server list has caught up to (replica no longer lagging).
  useEffect(() => {
    const listIds = new Set(list.map((row) => row.id));

    setOverrides((prev) => {
      if (Object.keys(prev).length === 0) return prev;
      let changed = false;
      const next = { ...prev };
      for (const row of list) {
        const override = next[row.id];
        // Caught up when the fetched row is at least as fresh (covers both an
        // update reflected and a create now present with its creation stamp).
        if (override && !isNewer(override.updatedAt, row.updatedAt)) {
          delete next[row.id];
          changed = true;
        }
      }
      return changed ? next : prev;
    });

    setTombstones((prev) => {
      if (prev.size === 0) return prev;
      let changed = false;
      const next = new Set(prev);
      for (const id of prev) {
        if (!listIds.has(id)) {
          // Replica stopped returning the row — deletion has propagated.
          next.delete(id);
          changed = true;
        }
      }
      return changed ? next : prev;
    });
  }, [list]);

  const records = useMemo(() => {
    if (Object.keys(overrides).length === 0 && tombstones.size === 0) {
      return list;
    }

    const listIds = new Set(list.map((row) => row.id));

    // Existing rows: hide tombstoned ids, override stale rows with newer copies.
    const merged = list
      .filter((row) => !tombstones.has(row.id))
      .map((row) => {
        const override = overrides[row.id];
        return override && isNewer(override.updatedAt, row.updatedAt)
          ? override
          : row;
      });

    // Pending creates: remembered records the list has not surfaced yet.
    const pendingCreates = Object.values(overrides).filter(
      (record) => !listIds.has(record.id) && !tombstones.has(record.id),
    );

    return pendingCreates.length > 0
      ? [...pendingCreates, ...merged]
      : merged;
  }, [list, overrides, tombstones]);

  return { records, remember, forget, pendingIds };
}

export function freshRowClassName(pendingIds: ReadonlySet<string>) {
  return (record: { id: string }) =>
    pendingIds.has(record.id) ? (freshRow.fresh ?? "") : "";
}
