"use client";

import {
  OrganizationQuery,
  type OrganizationMessage,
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

import { useFreshOverrides } from "@/hooks";
import { useConnectError } from "@/lib/connect-error";

const DEFAULT_PAGE_SIZE = 10;

export interface OrgFormValues {
  code: string;
  name: string;
  logoUrl: string;
  address: string;
  metadata: string;
  adminEmail: string;
  adminFirstName: string;
  adminLastName: string;
  apps: string[];
}

/**
 * useOrganizations drives the organizations list page: paginated query plus
 * create / update / delete mutations with cache invalidation and AntD feedback.
 */
export function useOrganizations() {
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE);

  const listQuery = useQuery(OrganizationQuery.listOrganizations, {
    pagination: { page, limit: pageSize, skip: 0, cursor: "" },
  });

  const appsQuery = useQuery(OrganizationQuery.listApps, {});

  const listedOrgs: OrganizationMessage[] = useMemo(
    () => listQuery.data?.organizations ?? [],
    [listQuery.data],
  );
  // Mask read-replica lag: keep a freshly-updated org visible until the list
  // query catches up. See useFreshOverrides.
  const {
    records: organizations,
    remember: rememberOrg,
    forget: forgetOrg,
    pendingIds,
  } = useFreshOverrides(listedOrgs);
  const total = listQuery.data?.pagination?.total ?? 0;

  const invalidateList = useCallback(() => {
    return queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: OrganizationQuery.listOrganizations,
        transport,
        cardinality: "finite",
      }),
    });
  }, [queryClient, transport]);

  const createMutation = useMutation(OrganizationQuery.createOrganization, { onError: (err) => handleError(err) });
  const updateMutation = useMutation(OrganizationQuery.updateOrganization, { onError: (err) => handleError(err) });
  const deleteMutation = useMutation(OrganizationQuery.deleteOrganization, { onError: (err) => handleError(err) });

  const createOrg = useCallback(
    async (values: OrgFormValues) => {
      const res = await createMutation.mutateAsync({
        code: values.code,
        name: values.name,
        logoUrl: values.logoUrl,
        address: values.address,
        metadata: values.metadata,
        adminEmail: values.adminEmail,
        adminFirstName: values.adminFirstName,
        adminLastName: values.adminLastName,
        apps: values.apps ?? [],
      });
      message.success("Organization created");
      if (res.organization) rememberOrg(res.organization);
      await invalidateList();
    },
    [createMutation, invalidateList, message, rememberOrg],
  );

  const updateOrg = useCallback(
    async (id: string, values: Pick<OrgFormValues, "name" | "logoUrl" | "address" | "metadata" | "apps">) => {
      const res = await updateMutation.mutateAsync({
        id,
        name: values.name,
        logoUrl: values.logoUrl,
        address: values.address,
        metadata: values.metadata,
        apps: values.apps ?? [],
      });
      message.success("Organization updated");
      if (res.organization) rememberOrg(res.organization);
      await invalidateList();
    },
    [updateMutation, invalidateList, message, rememberOrg],
  );

  const deleteOrg = useCallback(
    async (id: string) => {
      await deleteMutation.mutateAsync({ id });
      message.success("Organization deleted");
      forgetOrg(id);
      await invalidateList();
    },
    [deleteMutation, invalidateList, message, forgetOrg],
  );

  return {
    organizations,
    pendingIds,
    total,
    page,
    pageSize,
    setPage,
    setPageSize,
    isLoading: listQuery.isLoading,
    error: listQuery.error,
    createOrg,
    updateOrg,
    deleteOrg,
    isCreating: createMutation.isPending,
    isUpdating: updateMutation.isPending,
    isDeleting: deleteMutation.isPending,
    availableApps: appsQuery.data?.apps ?? [],
  };
}
