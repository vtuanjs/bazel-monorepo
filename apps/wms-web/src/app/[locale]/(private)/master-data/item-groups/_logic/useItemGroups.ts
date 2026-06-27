"use client";

import { ProductGroupQuery, type ProductGroup } from "@vtuanjsorg/api-client";
import {
  createConnectQueryKey,
  useMutation,
  useQuery,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import { App } from "antd";
import { useCallback, useMemo, useState } from "react";

import { useConnectError } from "@/lib/connect-error";
import { makeWmsTransport } from "@/lib/wms-transport";

const transport = makeWmsTransport();

export interface ItemGroupFormValues {
  name: string;
  remark?: string;
}

export function useItemGroups() {
  const { message } = App.useApp();
  const handleError = useConnectError();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);

  const listQuery = useQuery(
    ProductGroupQuery.listProductGroups,
    { input: { page, limit: pageSize } },
    { transport },
  );

  const groups: ProductGroup[] = useMemo(
    () => listQuery.data?.productGroups ?? [],
    [listQuery.data],
  );
  const total = listQuery.data?.total ?? 0;

  const invalidateList = useCallback(
    () =>
      queryClient.invalidateQueries({
        queryKey: createConnectQueryKey({
          schema: ProductGroupQuery.listProductGroups,
          transport,
          cardinality: "finite",
        }),
      }),
    [queryClient],
  );

  const createMutation = useMutation(ProductGroupQuery.createProductGroup, {
    transport,
    onError: (err) => handleError(err),
  });
  const updateMutation = useMutation(ProductGroupQuery.updateProductGroup, {
    transport,
    onError: (err) => handleError(err),
  });
  const deleteMutation = useMutation(ProductGroupQuery.deleteProductGroup, {
    transport,
    onError: (err) => handleError(err),
  });

  const createGroup = useCallback(
    async (values: ItemGroupFormValues) => {
      await createMutation.mutateAsync({
        name: values.name,
        remark: values.remark ?? "",
      });
      message.success("Item group created");
      await invalidateList();
    },
    [createMutation, invalidateList, message],
  );

  const updateGroup = useCallback(
    async (id: string, values: ItemGroupFormValues) => {
      await updateMutation.mutateAsync({
        id,
        name: values.name,
        remark: values.remark ?? "",
        version: 0,
      });
      message.success("Item group updated");
      await invalidateList();
    },
    [updateMutation, invalidateList, message],
  );

  const deleteGroup = useCallback(
    async (id: string) => {
      await deleteMutation.mutateAsync({ id, version: 0 });
      message.success("Item group deleted");
      await invalidateList();
    },
    [deleteMutation, invalidateList, message],
  );

  return {
    groups,
    total,
    page,
    pageSize,
    setPage,
    setPageSize,
    isLoading: listQuery.isLoading,
    error: listQuery.error,
    createGroup,
    updateGroup,
    deleteGroup,
    isCreating: createMutation.isPending,
    isUpdating: updateMutation.isPending,
  };
}
