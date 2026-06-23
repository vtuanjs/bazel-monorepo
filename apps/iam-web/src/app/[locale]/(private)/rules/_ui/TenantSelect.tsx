"use client";

import { OrganizationQuery } from "@vtuanjsorg/api-client";
import { useQuery } from "@connectrpc/connect-query";
import { Select } from "antd";
import { useTranslations } from "next-intl";

interface TenantSelectProps {
  value?: string;
  onChange?: (value: string) => void;
  placeholder?: string;
}

/**
 * TenantSelect fetches organizations and renders a searchable Select where each
 * option's value is the org code (which maps to tenant_id in rules).
 */
export function TenantSelect({ value, onChange, placeholder }: TenantSelectProps) {
  const tRules = useTranslations("Rules");

  const { data, isLoading } = useQuery(OrganizationQuery.listOrganizations, {
    pagination: { page: 1, limit: 200, skip: 0, offset: "" },
  });

  const options = (data?.organizations ?? []).map((org) => ({
    value: org.code,
    label: `${org.name} (${org.code})`,
  }));

  return (
    <Select
      value={value || undefined}
      onChange={onChange}
      options={options}
      loading={isLoading}
      showSearch
      allowClear
      placeholder={placeholder ?? tRules("Global")}
      filterOption={(input, option) =>
        String(option?.label ?? "")
          .toLowerCase()
          .includes(input.toLowerCase())
      }
      style={{ width: "100%" }}
    />
  );
}
