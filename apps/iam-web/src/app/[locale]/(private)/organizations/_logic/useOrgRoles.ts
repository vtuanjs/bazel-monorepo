"use client";

import {
  OrganizationQuery,
  type OrgRoleMessage,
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

export interface RoleFormValues {
  name: string;
  description: string;
}

/**
 * useOrgRoles drives the Roles tab: paginated listOrgRoles plus
 * create / update / delete role mutations scoped to a single organization.
 */
export function useOrgRoles(orgId: string) {
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE);

  const listQuery = useQuery(OrganizationQuery.listOrgRoles, {
    orgId,
    pagination: { page, limit: pageSize, skip: 0, cursor: "" },
  });

  const roles: OrgRoleMessage[] = useMemo(
    () => listQuery.data?.roles ?? [],
    [listQuery.data],
  );
  const total = listQuery.data?.pagination?.total ?? 0;

  const invalidateList = useCallback(() => {
    return queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: OrganizationQuery.listOrgRoles,
        transport,
        cardinality: "finite",
      }),
    });
  }, [queryClient, transport]);

  const createMutation = useMutation(OrganizationQuery.createOrgRole, { onError: (err) => handleError(err) });
  const updateMutation = useMutation(OrganizationQuery.updateOrgRole, { onError: (err) => handleError(err) });
  const deleteMutation = useMutation(OrganizationQuery.deleteOrgRole, { onError: (err) => handleError(err) });

  const createRole = useCallback(
    async (values: RoleFormValues) => {
      await createMutation.mutateAsync({
        orgId,
        name: values.name,
        description: values.description,
      });
      message.success("Role created");
      await invalidateList();
    },
    [createMutation, orgId, invalidateList, message],
  );

  const updateRole = useCallback(
    async (roleId: string, values: RoleFormValues) => {
      await updateMutation.mutateAsync({
        orgId,
        roleId,
        name: values.name,
        description: values.description,
      });
      message.success("Role updated");
      await invalidateList();
    },
    [updateMutation, orgId, invalidateList, message],
  );

  const deleteRole = useCallback(
    async (roleId: string) => {
      await deleteMutation.mutateAsync({ orgId, roleId });
      message.success("Role deleted");
      await invalidateList();
    },
    [deleteMutation, orgId, invalidateList, message],
  );

  return {
    roles,
    total,
    page,
    pageSize,
    setPage,
    setPageSize,
    isLoading: listQuery.isLoading,
    error: listQuery.error,
    createRole,
    updateRole,
    deleteRole,
    isCreating: createMutation.isPending,
    isUpdating: updateMutation.isPending,
    isDeleting: deleteMutation.isPending,
  };
}
