"use client";

import { useEffect, useMemo, useState } from "react";
import { skipToken, useQuery } from "@connectrpc/connect-query";
import { FeatureFlagQuery } from "@vtuanjsorg/api-client";
import { Select, Spin } from "antd";
import type { SelectProps } from "antd";

const PAGE_SIZE = 20;

interface OrgPickerProps {
  /** Flag whose org membership is being edited. */
  featureFlagId: string;
  /** Controlled selection. Injected by an enclosing AntD `Form.Item` when used in a form. */
  value?: string[];
  onChange?: (ids: string[]) => void;
  placeholder?: string;
  "data-testid"?: string;
}

/**
 * OrgPicker is a lazy-loading multi-select backed by FeatureFlagService.ListOrgs.
 * The first API call fires when the dropdown opens (not on mount). Pages are
 * fetched on demand as the user scrolls to the bottom, merged into a
 * de-duplicated id→name map so the option list grows without refetching earlier
 * pages.
 *
 * On mount, GetAllOrgsForFlag is called eagerly so already-selected org IDs
 * resolve to names before the user opens the dropdown.
 */
export function OrgPicker({
  featureFlagId,
  value = [],
  onChange,
  placeholder,
  ...rest
}: OrgPickerProps) {
  const [page, setPage] = useState(1);
  const [options, setOptions] = useState<Map<string, string>>(new Map());
  const [total, setTotal] = useState(0);
  const [dropdownOpen, setDropdownOpen] = useState(false);

  // Eagerly resolve org names for already-selected IDs.
  const { data: allOrgsData } = useQuery(
    FeatureFlagQuery.getAllOrgsForFlag,
    featureFlagId !== "" ? { featureFlagId } : skipToken,
  );

  const resolvedNames = useMemo<Map<string, string>>(() => {
    if (!allOrgsData?.orgs) return new Map();
    return new Map(allOrgsData.orgs.map((o) => [o.id, o.name || o.id]));
  }, [allOrgsData]);

  const input =
    dropdownOpen && featureFlagId !== ""
      ? {
          featureFlagId,
          percentage: 0,
          pagination: { page, limit: PAGE_SIZE, skip: 0, cursor: "" },
        }
      : skipToken;

  const { data, isFetching } = useQuery(FeatureFlagQuery.listOrgs, input);

  useEffect(() => {
    if (!data?.orgs) {
      return;
    }
    setOptions((prev) => {
      const next = new Map(prev);
      for (const org of data.orgs) {
        next.set(org.id, org.name || org.id);
      }
      return next;
    });
    if (data.pagination?.total != null) {
      setTotal(data.pagination.total);
    }
  }, [data]);

  const hasMore = options.size < total;

  const selectOptions = useMemo(() => {
    const opts = Array.from(options, ([id, name]) => ({ value: id, label: name }));
    // Keep tags readable for already-selected ids whose page hasn't loaded yet.
    for (const id of value) {
      if (!options.has(id)) {
        opts.push({ value: id, label: resolvedNames.get(id) ?? id });
      }
    }
    return opts;
  }, [options, value, resolvedNames]);

  const handleScroll: SelectProps["onPopupScroll"] = (e) => {
    const target = e.currentTarget;
    const nearBottom =
      target.scrollTop + target.offsetHeight >= target.scrollHeight - 32;
    if (hasMore && !isFetching && nearBottom) {
      setPage((p) => p + 1);
    }
  };

  return (
    <Select
      {...rest}
      mode="multiple"
      style={{ width: "100%" }}
      value={value}
      onChange={onChange}
      options={selectOptions}
      placeholder={placeholder}
      loading={isFetching}
      optionFilterProp="label"
      onPopupScroll={handleScroll}
      onOpenChange={setDropdownOpen}
      notFoundContent={isFetching ? <Spin size="small" /> : null}
    />
  );
}
