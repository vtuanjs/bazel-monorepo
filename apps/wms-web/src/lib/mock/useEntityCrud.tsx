"use client";

import { useMemo, useState } from "react";

import type { FieldDef } from "@vtuanjsorg/components";
import { useFormModal, useListPageState } from "@/hooks";

import { useMockCrud } from "./store";
import type { MockRecord } from "./store";

export interface EntityCrudOptions<T extends MockRecord, V extends object> {
  seed: T[];
  fields: FieldDef[];
  /** Returns true when `row` matches the lowercased search query. */
  matches: (row: T, query: string) => boolean;
  /** Map an existing record to the form values for editing. */
  toValues: (record: T) => Partial<V>;
  /** Build a record from submitted form values (create) or merge (edit). */
  fromValues: (values: V, editing: T | null) => T;
}

export interface EntityCrud<T extends MockRecord> {
  /** The current page slice after search + pagination. */
  records: T[];
  /** Total matching the current search (drives pagination). */
  total: number;
  search: string;
  onSearch: (value: string) => void;
  page: number;
  pageSize: number;
  onPaginationChange: (page: number, size: number) => void;
  remove: (id: string) => void;
  modal: ReturnType<typeof useFormModal<Record<string, unknown>, T>>;
  fields: FieldDef[];
}

/**
 * useEntityCrud is the engine behind every mock list page: it owns the
 * in-memory list, client-side search + pagination, and the create/edit modal
 * (wired to useFormModal). A page supplies a declarative config and renders
 * <EntityListPage> with the returned bundle.
 */
export function useEntityCrud<T extends MockRecord, V extends object>(
  opts: EntityCrudOptions<T, V>,
): EntityCrud<T> {
  const { records: all, create, update, remove } = useMockCrud(opts.seed);
  const [search, setSearch] = useState("");
  const { page, pageSize, onPaginationChange, resetPage } = useListPageState();

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return q ? all.filter((row) => opts.matches(row, q)) : all;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [all, search]);

  const pageData = useMemo(
    () => filtered.slice((page - 1) * pageSize, page * pageSize),
    [filtered, page, pageSize],
  );

  const modal = useFormModal<V, T>({
    onSubmit: async (values, editing) => {
      const record = opts.fromValues(values, editing);
      if (editing) update(editing.id, record);
      else create(record);
    },
    getInitialValues: opts.toValues,
  });

  const onSearch = (value: string) => {
    setSearch(value);
    resetPage();
  };

  return {
    records: pageData,
    total: filtered.length,
    search,
    onSearch,
    page,
    pageSize,
    onPaginationChange,
    remove,
    // The page's value type V is erased here; callers narrow via the page config.
    modal: modal as unknown as EntityCrud<T>["modal"],
    fields: opts.fields,
  };
}
