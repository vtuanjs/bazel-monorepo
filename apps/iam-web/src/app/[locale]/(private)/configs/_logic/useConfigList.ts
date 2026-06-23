"use client";

import {
  OrgConfigQuery,
  type ConfigKeyMessage,
} from "@vtuanjsorg/api-client";
import { useQuery } from "@connectrpc/connect-query";
import { useMemo } from "react";

import { useListPageState } from "@/hooks";

const PAGE_SIZE = 20;

export function useConfigList() {
  const { page, pageSize, onPaginationChange } = useListPageState(PAGE_SIZE);

  const listQuery = useQuery(OrgConfigQuery.listConfigs, {
    pagination: { page, limit: pageSize, skip: 0, cursor: "" },
  });

  const configs: ConfigKeyMessage[] = useMemo(
    () => listQuery.data?.configs ?? [],
    [listQuery.data],
  );
  const total = listQuery.data?.pagination?.total ?? 0;

  return {
    configs,
    total,
    page,
    pageSize,
    onPaginationChange,
    isLoading: listQuery.isLoading,
    error: listQuery.error,
  };
}
