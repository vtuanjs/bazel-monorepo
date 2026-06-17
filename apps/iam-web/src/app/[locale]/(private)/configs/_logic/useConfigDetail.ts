"use client";

import {
  OrgConfigQuery,
  type OrgConfigMessage,
} from "@vtuanjsorg/api-client";
import { useQuery } from "@connectrpc/connect-query";
import { useMemo } from "react";

import { useListPageState } from "@/hooks";

const PAGE_SIZE = 20;

export function useConfigDetail(key: string) {
  const configQuery = useQuery(OrgConfigQuery.getConfig, { keyId: key });
  const config = configQuery.data?.config;

  const { page, pageSize, onPaginationChange } = useListPageState(PAGE_SIZE);

  const orgConfigsQuery = useQuery(
    OrgConfigQuery.listOrgConfigs,
    { keyId: key, pagination: { page, limit: pageSize, skip: 0, offset: "" } },
    { enabled: !!config },
  );

  const orgConfigs: OrgConfigMessage[] = useMemo(
    () => orgConfigsQuery.data?.configs ?? [],
    [orgConfigsQuery.data],
  );
  const orgConfigsTotal = orgConfigsQuery.data?.pagination?.total ?? 0;

  return {
    config,
    isLoading: configQuery.isLoading,
    error: configQuery.error,
    orgConfigs,
    orgConfigsTotal,
    orgConfigsPage: page,
    orgConfigsPageSize: pageSize,
    onOrgConfigsPaginationChange: onPaginationChange,
    isOrgConfigsLoading: orgConfigsQuery.isLoading,
  };
}
