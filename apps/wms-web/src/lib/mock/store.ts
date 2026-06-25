"use client";

import { useCallback, useState } from "react";

let counter = 0;

/** Generate a stable-enough id for a freshly created mock record. */
export function mockId(prefix = "id"): string {
  counter += 1;
  return `${prefix}-${counter.toString().padStart(4, "0")}`;
}

export interface MockRecord {
  id: string;
}

/**
 * useMockCrud holds an in-memory list seeded from `seed` and exposes immutable
 * create/update/remove operations. This is the data layer behind every mock
 * page — there is no backend yet (wms-service lands later on :4001), so all
 * state lives in the component and resets on navigation.
 */
export function useMockCrud<T extends MockRecord>(seed: T[]) {
  const [records, setRecords] = useState<T[]>(seed);

  const create = useCallback((row: T) => {
    setRecords((prev) => [row, ...prev]);
  }, []);

  const update = useCallback((id: string, patch: Partial<T>) => {
    setRecords((prev) => prev.map((r) => (r.id === id ? { ...r, ...patch } : r)));
  }, []);

  const remove = useCallback((id: string) => {
    setRecords((prev) => prev.filter((r) => r.id !== id));
  }, []);

  return { records, setRecords, create, update, remove };
}
