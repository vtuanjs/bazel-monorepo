"use client";

import {
  FeatureFlagQuery,
  type FeatureFlagMessage,
} from "@vtuanjsorg/api-client";
import {
  createConnectQueryKey,
  useMutation,
  useQuery,
  useTransport,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import { App } from "antd";
import { useCallback, useMemo, useState } from "react";
import { useTranslations } from "next-intl";

import { useListPageState } from "@/hooks";
import { useConnectError } from "@/lib/connect-error";

import type { EditFlagFormValues } from "../_ui/EditFlagModal";

const PAGE_SIZE = 20;

export function useFeatureFlags() {
  const t = useTranslations();
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

  const { page, pageSize, onPaginationChange } = useListPageState(PAGE_SIZE);
  const [editing, setEditing] = useState<FeatureFlagMessage | null>(null);

  const listQuery = useQuery(FeatureFlagQuery.listFeatureFlags, {
    pagination: { page, limit: pageSize, skip: 0, offset: "" },
  });

  const featureFlags: FeatureFlagMessage[] = useMemo(
    () => listQuery.data?.featureFlags ?? [],
    [listQuery.data],
  );
  const total = listQuery.data?.pagination?.total ?? 0;

  const invalidateList = useCallback(
    () =>
      queryClient.invalidateQueries({
        queryKey: createConnectQueryKey({
          schema: FeatureFlagQuery.listFeatureFlags,
          transport,
          cardinality: "finite",
        }),
      }),
    [queryClient, transport],
  );

  const updateFlag = useMutation(FeatureFlagQuery.updateFeatureFlag, {
    onSuccess: async () => {
      message.success(t("FeatureFlags.UpdatedSuccess"));
      setEditing(null);
      await invalidateList();
    },
    onError: (err) => handleError(err, t("Common.Error")),
  });

  const saveEdit = useCallback(
    (values: EditFlagFormValues) => {
      if (!editing) {
        return;
      }
      updateFlag.mutate({
        id: editing.id,
        description: values.description,
        enabled: values.enabled,
        inverse: values.inverse,
        orgIds: values.orgIds,
      });
    },
    [editing, updateFlag],
  );

  return {
    featureFlags,
    total,
    page,
    pageSize,
    onPaginationChange,
    isLoading: listQuery.isLoading,
    error: listQuery.error,
    editing,
    openEdit: setEditing,
    closeEdit: useCallback(() => setEditing(null), []),
    saveEdit,
    isUpdating: updateFlag.isPending,
  };
}
