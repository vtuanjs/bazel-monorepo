"use client";

import { WarehouseZoneQuery, type WarehouseZone } from "@vtuanjsorg/api-client";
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

export interface ZoneFormValues {
  name: string;
  remark?: string;
  totalRows: number;
  totalColumns: number;
  totalLevels: number;
}

export function useZones() {
  const { message } = App.useApp();
  const handleError = useConnectError();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);

  const listQuery = useQuery(
    WarehouseZoneQuery.listWarehouseZones,
    { input: { page, limit: pageSize } },
    { transport },
  );

  const zones: WarehouseZone[] = useMemo(
    () => listQuery.data?.warehouseZones ?? [],
    [listQuery.data],
  );
  const total = listQuery.data?.total ?? 0;

  const invalidateList = useCallback(
    () =>
      queryClient.invalidateQueries({
        queryKey: createConnectQueryKey({
          schema: WarehouseZoneQuery.listWarehouseZones,
          transport,
          cardinality: "finite",
        }),
      }),
    [queryClient],
  );

  const createMutation = useMutation(WarehouseZoneQuery.createWarehouseZone, {
    transport,
    onError: (err) => handleError(err),
  });
  const updateMutation = useMutation(WarehouseZoneQuery.updateWarehouseZone, {
    transport,
    onError: (err) => handleError(err),
  });
  const deleteMutation = useMutation(WarehouseZoneQuery.deleteWarehouseZone, {
    transport,
    onError: (err) => handleError(err),
  });

  const createZone = useCallback(
    async (values: ZoneFormValues) => {
      await createMutation.mutateAsync({
        name: values.name,
        remark: values.remark ?? "",
        totalRows: values.totalRows,
        totalColumns: values.totalColumns,
        totalLevels: values.totalLevels,
      });
      message.success("Zone created");
      await invalidateList();
    },
    [createMutation, invalidateList, message],
  );

  const updateZone = useCallback(
    async (id: string, values: ZoneFormValues) => {
      await updateMutation.mutateAsync({
        id,
        name: values.name,
        remark: values.remark ?? "",
        totalRows: values.totalRows,
        totalColumns: values.totalColumns,
        totalLevels: values.totalLevels,
        version: 0,
      });
      message.success("Zone updated");
      await invalidateList();
    },
    [updateMutation, invalidateList, message],
  );

  const deleteZone = useCallback(
    async (id: string) => {
      await deleteMutation.mutateAsync({ id, version: 0 });
      message.success("Zone deleted");
      await invalidateList();
    },
    [deleteMutation, invalidateList, message],
  );

  return {
    zones,
    total,
    page,
    pageSize,
    setPage,
    setPageSize,
    isLoading: listQuery.isLoading,
    error: listQuery.error,
    createZone,
    updateZone,
    deleteZone,
    isCreating: createMutation.isPending,
    isUpdating: updateMutation.isPending,
  };
}
