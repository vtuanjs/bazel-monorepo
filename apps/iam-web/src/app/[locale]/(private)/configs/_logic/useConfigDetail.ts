"use client";

import { OrgConfigQuery } from "@vtuanjsorg/api-client";
import type { OrgConfigMessage } from "@vtuanjsorg/api-client";
import {
  useQuery,
  useMutation,
  createConnectQueryKey,
} from "@connectrpc/connect-query";
import { useTransport } from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import { App } from "antd";
import { useCallback, useMemo } from "react";
import { useTranslations } from "next-intl";

import { useConnectError } from "@/lib/connect-error";
import { useListPageState } from "@/hooks";

const PAGE_SIZE = 20;

export function useConfigDetail(key: string) {
  const t = useTranslations();
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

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

  const setOrgConfig = useMutation(OrgConfigQuery.setOrgConfig, {
    onSuccess: () => {
      message.success(t("OrgConfigs.UpdateSuccess"));
      queryClient.invalidateQueries({
        queryKey: createConnectQueryKey({
          schema: OrgConfigQuery.listOrgConfigs,
          transport,
          cardinality: "finite",
        }),
      });
    },
    onError: (err) => handleError(err),
  });

  const saveEdit = useCallback(
    (orgId: string, value: string) => {
      if (!value.trim()) return;
      setOrgConfig.mutate({ orgId, keyId: key, value });
    },
    [setOrgConfig, key],
  );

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
    saveEdit,
  };
}
