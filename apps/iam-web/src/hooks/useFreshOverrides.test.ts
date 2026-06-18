import { act, renderHook } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { Timestamp } from "@bufbuild/protobuf/wkt";

import { useFreshOverrides } from "./useFreshOverrides";

interface Row {
  id: string;
  enabled: boolean;
  updatedAt?: Timestamp;
}

const ts = (seconds: number): Timestamp =>
  ({ seconds: BigInt(seconds), nanos: 0 }) as Timestamp;

const row = (id: string, enabled: boolean, seconds: number): Row => ({
  id,
  enabled,
  updatedAt: ts(seconds),
});

describe("useFreshOverrides", () => {
  it("returns the list unchanged when nothing is remembered", () => {
    const list = [row("a", false, 100)];
    const { result } = renderHook(({ l }) => useFreshOverrides(l), {
      initialProps: { l: list },
    });
    expect(result.current.records).toBe(list);
  });

  it("masks a stale row with the remembered copy until the list catches up", () => {
    const stale = [row("a", false, 100)];
    const { result, rerender } = renderHook(({ l }) => useFreshOverrides(l), {
      initialProps: { l: stale },
    });

    // Server returned the updated row (enabled=true, newer timestamp).
    act(() => result.current.remember(row("a", true, 200)));
    expect(result.current.records[0]?.enabled).toBe(true);

    // A refetch still hits the lagging replica → keep the fresh copy.
    rerender({ l: [row("a", false, 100)] });
    expect(result.current.records[0]?.enabled).toBe(true);

    // Replica caught up (timestamp >= remembered) → defer to the server row.
    rerender({ l: [row("a", true, 200)] });
    expect(result.current.records[0]?.enabled).toBe(true);

    // A later, genuinely different server value now wins (override dropped).
    rerender({ l: [row("a", false, 300)] });
    expect(result.current.records[0]?.enabled).toBe(false);
  });

  it("leaves other rows untouched", () => {
    const list = [row("a", false, 100), row("b", true, 100)];
    const { result, rerender } = renderHook(({ l }) => useFreshOverrides(l), {
      initialProps: { l: list },
    });

    act(() => result.current.remember(row("a", true, 200)));
    rerender({ l: [row("a", false, 100), row("b", true, 100)] });

    expect(result.current.records[0]?.enabled).toBe(true);
    expect(result.current.records[1]?.enabled).toBe(true);
    expect(result.current.records).toHaveLength(2);
  });

  it("inserts a created row until the list surfaces it", () => {
    const { result, rerender } = renderHook(({ l }) => useFreshOverrides(l), {
      initialProps: { l: [row("a", true, 100)] },
    });

    // Server returned the new row; the lagging list does not have it yet.
    act(() => result.current.remember(row("new", true, 200)));
    expect(result.current.records.map((r) => r.id)).toEqual(["new", "a"]);

    // Refetch still misses it → keep showing the created row.
    rerender({ l: [row("a", true, 100)] });
    expect(result.current.records.map((r) => r.id)).toEqual(["new", "a"]);

    // Replica caught up → the inserted copy is dropped (no duplicate).
    rerender({ l: [row("new", true, 200), row("a", true, 100)] });
    expect(result.current.records.map((r) => r.id)).toEqual(["new", "a"]);
  });

  it("hides a deleted row until the replica stops returning it", () => {
    const { result, rerender } = renderHook(({ l }) => useFreshOverrides(l), {
      initialProps: { l: [row("a", true, 100), row("b", true, 100)] },
    });

    act(() => result.current.forget("a"));
    expect(result.current.records.map((r) => r.id)).toEqual(["b"]);

    // Refetch still returns the deleted row → keep it hidden.
    rerender({ l: [row("a", true, 100), row("b", true, 100)] });
    expect(result.current.records.map((r) => r.id)).toEqual(["b"]);

    // Replica caught up (row gone) → tombstone cleared.
    rerender({ l: [row("b", true, 100)] });
    expect(result.current.records.map((r) => r.id)).toEqual(["b"]);
  });

  it("lets a delete supersede a pending update for the same id", () => {
    const { result, rerender } = renderHook(({ l }) => useFreshOverrides(l), {
      initialProps: { l: [row("a", false, 100)] },
    });

    act(() => result.current.remember(row("a", true, 200)));
    act(() => result.current.forget("a"));
    expect(result.current.records.map((r) => r.id)).toEqual([]);

    rerender({ l: [row("a", false, 100)] });
    expect(result.current.records.map((r) => r.id)).toEqual([]);
  });
});
