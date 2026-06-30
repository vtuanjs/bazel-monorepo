"use client";

import { OrganizationQuery } from "@vtuanjsorg/api-client";
import {
  createConnectQueryKey,
  useMutation,
  useQuery,
  useTransport,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import { App } from "antd";
import { useCallback } from "react";

import { useConnectError } from "@/lib/connect-error";

export interface OrgDetailFormValues {
  name: string;
  logoUrl: string;
  address: string;
  metadata: string;
  apps: string[];
}

/**
 * useOrganizationDetail loads a single organization and exposes an update
 * mutation. After a successful update both the detail and list caches are
 * invalidated so the table stays in sync.
 */
export function useOrganizationDetail(orgId: string) {
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

  const detailQuery = useQuery(OrganizationQuery.getOrganization, { id: orgId });
  const organization = detailQuery.data?.organization;

  const appsQuery = useQuery(OrganizationQuery.listApps, {});

  const updateMutation = useMutation(OrganizationQuery.updateOrganization, { onError: (err) => handleError(err) });

  const updateOrg = useCallback(
    async (values: OrgDetailFormValues) => {
      await updateMutation.mutateAsync({
        id: orgId,
        name: values.name,
        logoUrl: values.logoUrl,
        address: values.address,
        metadata: values.metadata,
        apps: values.apps ?? [],
      });
      message.success("Organization updated");
      await Promise.all([
        queryClient.invalidateQueries({
          queryKey: createConnectQueryKey({
            schema: OrganizationQuery.getOrganization,
            transport,
            cardinality: "finite",
          }),
        }),
        queryClient.invalidateQueries({
          queryKey: createConnectQueryKey({
            schema: OrganizationQuery.listOrganizations,
            transport,
            cardinality: "finite",
          }),
        }),
      ]);
    },
    [updateMutation, orgId, message, queryClient, transport],
  );

  return {
    organization,
    isLoading: detailQuery.isLoading,
    error: detailQuery.error,
    updateOrg,
    isUpdating: updateMutation.isPending,
    availableApps: appsQuery.data?.apps ?? [],
  };
}
