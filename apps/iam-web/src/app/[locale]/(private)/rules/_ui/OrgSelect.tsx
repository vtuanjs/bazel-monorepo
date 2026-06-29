"use client";

import { OrganizationQuery } from "@vtuanjsorg/api-client";
import { useQuery } from "@connectrpc/connect-query";
import { Select } from "antd";
import { useTranslations } from "next-intl";

import { testIds } from "@/testIds";

interface OrgSelectProps {
  value?: string;
  onChange?: (value: string) => void;
  placeholder?: string;
}

/**
 * OrgSelect fetches organizations and renders a searchable Select where each
 * option's value is the org ID (which maps to org_id in rules).
 */
export function OrgSelect({ value, onChange, placeholder }: OrgSelectProps) {
  const tRules = useTranslations("Rules");

  const { data, isLoading } = useQuery(OrganizationQuery.listOrganizations, {
    pagination: { page: 1, limit: 200, skip: 0, cursor: "" },
  });

  const options = (data?.organizations ?? []).map((org) => ({
    value: org.id,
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
      data-testid={testIds.ruleOrgSelect}
    />
  );
}
