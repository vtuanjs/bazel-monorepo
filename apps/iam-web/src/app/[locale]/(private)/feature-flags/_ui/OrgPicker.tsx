"use client";

import { useEffect, useMemo, useState } from "react";
import { useQuery } from "@connectrpc/connect-query";
import { FeatureFlagQuery } from "@vtuanjsorg/api-client";
import { Select, Spin } from "antd";
import type { SelectProps } from "antd";

const PAGE_SIZE = 20;

interface OrgPickerProps {
  /** Flag whose org membership is being edited; drives the `selected` flag from ListOrgs. */
  featureFlagId: string;
  /** Controlled selection. Injected by an enclosing AntD `Form.Item` when used in a form. */
  value?: string[];
  onChange?: (ids: string[]) => void;
  placeholder?: string;
  "data-testid"?: string;
}

/**
 * OrgPicker is a lazy-loading multi-select backed by FeatureFlagService.ListOrgs.
 * Pages are fetched on demand as the dropdown scrolls to the bottom and merged
 * into a de-duplicated id→name map, so the option list grows without refetching
 * earlier pages. The current selection is controlled by the parent (the form
 * field), pre-seeded from the flag's existing org ids.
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

  const { data, isFetching } = useQuery(
    FeatureFlagQuery.listOrgs,
    {
      featureFlagId,
      percentage: 0,
      pagination: { page, limit: PAGE_SIZE, skip: 0, offset: "" },
    },
    { enabled: featureFlagId !== "" },
  );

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
  }, [data]);

  const total = data?.pagination?.total ?? 0;
  const hasMore = options.size < total;

  const selectOptions = useMemo(() => {
    const opts = Array.from(options, ([id, name]) => ({ value: id, label: name }));
    // Keep tags readable for already-selected ids whose page hasn't loaded yet.
    for (const id of value) {
      if (!options.has(id)) {
        opts.push({ value: id, label: id });
      }
    }
    return opts;
  }, [options, value]);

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
      notFoundContent={isFetching ? <Spin size="small" /> : null}
    />
  );
}
