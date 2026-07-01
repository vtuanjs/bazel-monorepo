"use client";

import {
  OrganizationQuery,
  type OrgMemberMessage,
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

export interface MemberCreateValues {
  userId: string;
  roleId: string;
  jobTitle: string;
  isMainContact: boolean;
}

export interface MemberUpdateValues {
  roleId: string;
  jobTitle: string;
  isMainContact: boolean;
}

/**
 * useOrgMembers drives the Members tab: paginated listOrgMembers plus
 * create / update / delete member mutations scoped to a single organization.
 */
export function useOrgMembers(orgId: string) {
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE);

  const listQuery = useQuery(OrganizationQuery.listOrgMembers, {
    orgId,
    pagination: { page, limit: pageSize, skip: 0, cursor: "" },
  });

  const members: OrgMemberMessage[] = useMemo(
    () => listQuery.data?.members ?? [],
    [listQuery.data],
  );
  const total = listQuery.data?.pagination?.total ?? 0;

  const invalidateList = useCallback(() => {
    return queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: OrganizationQuery.listOrgMembers,
        transport,
        cardinality: "finite",
      }),
    });
  }, [queryClient, transport]);

  const createMutation = useMutation(OrganizationQuery.createOrgMember, { onError: (err) => handleError(err) });
  const updateMutation = useMutation(OrganizationQuery.updateOrgMember, { onError: (err) => handleError(err) });
  const deleteMutation = useMutation(OrganizationQuery.deleteOrgMember, { onError: (err) => handleError(err) });

  const createMember = useCallback(
    async (values: MemberCreateValues) => {
      await createMutation.mutateAsync({
        orgId,
        userId: values.userId,
        roleIds: [values.roleId],
        jobTitle: values.jobTitle,
        isMainContact: values.isMainContact,
      });
      message.success("Member added");
      await invalidateList();
    },
    [createMutation, orgId, invalidateList, message],
  );

  const updateMember = useCallback(
    async (memberId: string, values: MemberUpdateValues) => {
      await updateMutation.mutateAsync({
        orgId,
        memberId,
        roleIds: [values.roleId],
        jobTitle: values.jobTitle,
        isMainContact: values.isMainContact,
      });
      message.success("Member updated");
      await invalidateList();
    },
    [updateMutation, orgId, invalidateList, message],
  );

  const deleteMember = useCallback(
    async (memberId: string) => {
      await deleteMutation.mutateAsync({ orgId, memberId });
      message.success("Member removed");
      await invalidateList();
    },
    [deleteMutation, orgId, invalidateList, message],
  );

  return {
    members,
    total,
    page,
    pageSize,
    setPage,
    setPageSize,
    isLoading: listQuery.isLoading,
    error: listQuery.error,
    createMember,
    updateMember,
    deleteMember,
    isCreating: createMutation.isPending,
    isUpdating: updateMutation.isPending,
    isDeleting: deleteMutation.isPending,
  };
}
