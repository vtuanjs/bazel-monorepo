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
    pagination: { page, limit: pageSize, skip: 0, offset: "" },
  });

  const organizations: OrganizationMessage[] = useMemo(
    () => listQuery.data?.organizations ?? [],
    [listQuery.data],
  );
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
      await createMutation.mutateAsync({
        code: values.code,
        name: values.name,
        logoUrl: values.logoUrl,
        address: values.address,
        metadata: values.metadata,
        adminEmail: values.adminEmail,
        adminFirstName: values.adminFirstName,
        adminLastName: values.adminLastName,
      });
      message.success("Organization created");
      await invalidateList();
    },
    [createMutation, invalidateList, message],
  );

  const updateOrg = useCallback(
    async (id: string, values: Pick<OrgFormValues, "name" | "logoUrl" | "address" | "metadata">) => {
      await updateMutation.mutateAsync({
        id,
        name: values.name,
        logoUrl: values.logoUrl,
        address: values.address,
        metadata: values.metadata,
      });
      message.success("Organization updated");
      await invalidateList();
    },
    [updateMutation, invalidateList, message],
  );

  const deleteOrg = useCallback(
    async (id: string) => {
      await deleteMutation.mutateAsync({ id });
      message.success("Organization deleted");
      await invalidateList();
    },
    [deleteMutation, invalidateList, message],
  );

  return {
    organizations,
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
  };
}
