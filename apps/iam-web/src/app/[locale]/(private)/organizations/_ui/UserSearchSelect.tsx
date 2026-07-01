"use client";

import { useQuery } from "@connectrpc/connect-query";
import { UserQuery } from "@vtuanjsorg/api-client";
import { Select } from "antd";
import type { SelectProps } from "antd";
import { useTranslations } from "next-intl";
import * as React from "react";
import { useEffect, useMemo, useRef, useState } from "react";

const SEARCH_DELAY = 400;
const MIN_SEARCH_LENGTH = 2;

interface UserOption {
  value: string;
  label: string;
}

interface UserSearchSelectProps {
  value?: string;
  onChange?: (userId: string) => void;
  disabled?: boolean;
  /** Label to show for `value` when it's already known (e.g. editing an existing member) and won't come back from a search. */
  initialLabel?: string;
}

/**
 * UserSearchSelect looks users up by email/name instead of asking the caller
 * to know a raw user id. It keeps the last picked option around so the label
 * survives once the search text that produced it changes or is cleared.
 */
export function UserSearchSelect({
  value,
  onChange,
  disabled,
  initialLabel,
}: UserSearchSelectProps) {
  const tOrg = useTranslations("Organizations");
  const [search, setSearch] = useState("");
  const [pickedOption, setPickedOption] = useState<UserOption | null>(
    value && initialLabel ? { value, label: initialLabel } : null,
  );
  const timerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  // `value` can arrive after mount (e.g. Modal.afterOpenChange calling
  // form.setFieldsValue once the Form exists) — resync the label then too,
  // not just from the initial state.
  useEffect(() => {
    if (value && initialLabel) {
      setPickedOption((prev) => (prev?.value === value ? prev : { value, label: initialLabel }));
    }
  }, [value, initialLabel]);

  const listQuery = useQuery(
    UserQuery.listUsers,
    { filter: { search }, pagination: { skip: 0, limit: 20 } },
    { enabled: search.trim().length >= MIN_SEARCH_LENGTH },
  );

  const fetchedOptions: UserOption[] = useMemo(
    () =>
      (listQuery.data?.users ?? []).map((u) => ({
        value: u.id,
        label: u.name ? `${u.email} (${u.name})` : u.email,
      })),
    [listQuery.data],
  );

  const options: SelectProps["options"] = useMemo(() => {
    if (!pickedOption || fetchedOptions.some((o) => o.value === pickedOption.value)) {
      return fetchedOptions;
    }
    return [pickedOption, ...fetchedOptions];
  }, [fetchedOptions, pickedOption]);

  const handleSearch = (text: string) => {
    if (timerRef.current) clearTimeout(timerRef.current);
    timerRef.current = setTimeout(() => setSearch(text), SEARCH_DELAY);
  };

  const handleChange: SelectProps["onChange"] = (nextValue, option) => {
    const picked = Array.isArray(option) ? option[0] : option;
    if (picked && typeof picked.value === "string" && typeof picked.label === "string") {
      setPickedOption({ value: picked.value, label: picked.label });
    }
    onChange?.(nextValue as string);
  };

  return (
    <Select
      showSearch
      allowClear
      value={value}
      onChange={handleChange}
      onSearch={handleSearch}
      filterOption={false}
      options={options}
      loading={listQuery.isFetching}
      disabled={disabled}
      placeholder={tOrg("SelectUserPlaceholder")}
      notFoundContent={
        search.trim().length < MIN_SEARCH_LENGTH ? tOrg("SelectUserHint") : null
      }
    />
  );
}
