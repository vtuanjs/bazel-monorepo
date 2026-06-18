"use client";

import { App } from "antd";
import type { TableProps } from "antd";
import {
  createConnectQueryKey,
  useMutation,
  useQuery,
  useTransport,
} from "@connectrpc/connect-query";
import { useQueryClient } from "@tanstack/react-query";
import { UserQuery } from "@vtuanjsorg/api-client";
import type { UserMessage } from "@vtuanjsorg/api-client";
import { useTranslations } from "next-intl";
import { useCallback, useMemo, useState } from "react";

import { useFreshOverrides, useListPageState } from "@/hooks";
import { useConnectError } from "@/lib/connect-error";

import { buildUserColumns } from "../_ui/columns";

export type TriState = "any" | "true" | "false";

export interface UsersFilterState {
  role: string;
  activated: TriState;
  locked: TriState;
}

const DEFAULT_PAGE_SIZE = 10;

const EMPTY_FILTER: UsersFilterState = {
  role: "",
  activated: "any",
  locked: "any",
};

interface UserFilterInit {
  role?: string;
  activated?: boolean;
  locked?: boolean;
}

/**
 * buildFilter converts the local tri-state filter form into a UserFilter init
 * shape. Tri-state booleans (activated / locked) are only included when the
 * operator picks "true" or "false"; "any" leaves the field unset so the backend
 * does not constrain on it. role is included only when non-empty.
 */
function buildFilter(state: UsersFilterState): UserFilterInit {
  const filter: UserFilterInit = {};
  if (state.role.trim()) {
    filter.role = state.role.trim();
  }
  if (state.activated !== "any") {
    filter.activated = state.activated === "true";
  }
  if (state.locked !== "any") {
    filter.locked = state.locked === "true";
  }
  return filter;
}

/**
 * useUsers owns the list query (filter + pagination), the per-row lifecycle
 * mutations (activate / block / unlock) with list invalidation, and the AntD
 * table column definitions. The page component renders these.
 */
export function useUsers() {
  const t = useTranslations();
  const { message } = App.useApp();
  const handleError = useConnectError();
  const transport = useTransport();
  const queryClient = useQueryClient();

  const [filterForm, setFilterForm] = useState<UsersFilterState>(EMPTY_FILTER);
  const [appliedFilter, setAppliedFilter] = useState<UsersFilterState>(EMPTY_FILTER);
  const { page, pageSize, setPage, setPageSize, resetPage } =
    useListPageState(DEFAULT_PAGE_SIZE);

  const [detailUserId, setDetailUserId] = useState<string | null>(null);
  const [registerOpen, setRegisterOpen] = useState(false);

  const listInput = useMemo(
    () => ({
      filter: buildFilter(appliedFilter),
      pagination: {
        skip: (page - 1) * pageSize,
        limit: pageSize,
      },
    }),
    [appliedFilter, page, pageSize],
  );

  const listQuery = useQuery(UserQuery.listUsers, listInput);

  // Mask read-replica lag: keep a freshly-mutated user visible until the list
  // query catches up. See useFreshOverrides.
  const listedUsers = useMemo(
    () => listQuery.data?.users ?? [],
    [listQuery.data],
  );
  const {
    records: users,
    remember: rememberUser,
    pendingIds,
  } = useFreshOverrides(listedUsers);

  const invalidateList = useCallback(() => {
    // Partial key (no input) matches every filter / pagination variant of the
    // list query so any mutation refreshes the visible table.
    return queryClient.invalidateQueries({
      queryKey: createConnectQueryKey({
        schema: UserQuery.listUsers,
        transport,
        cardinality: "finite",
      }),
    });
  }, [queryClient, transport]);

  const activateMutation = useMutation(UserQuery.activateUser, {
    onSuccess: async (res) => {
      message.success(t("Users.ActivateSuccess"));
      if (res.user) rememberUser(res.user);
      await invalidateList();
    },
    onError: (err) => handleError(err),
  });

  const blockMutation = useMutation(UserQuery.blockUser, {
    onSuccess: async (res) => {
      message.success(t("Users.BlockSuccess"));
      if (res.user) rememberUser(res.user);
      await invalidateList();
    },
    onError: (err) => handleError(err),
  });

  const unlockMutation = useMutation(UserQuery.unlockUser, {
    onSuccess: async (res) => {
      message.success(t("Users.UnlockSuccess"));
      if (res.user) rememberUser(res.user);
      await invalidateList();
    },
    onError: (err) => handleError(err),
  });

  const handleActivate = useCallback(
    (id: string) => activateMutation.mutate({ id }),
    [activateMutation],
  );
  const handleBlock = useCallback(
    (id: string) => blockMutation.mutate({ id }),
    [blockMutation],
  );
  const handleUnlock = useCallback(
    (id: string) => unlockMutation.mutate({ id }),
    [unlockMutation],
  );

  const applyFilter = useCallback(() => {
    resetPage();
    setAppliedFilter(filterForm);
  }, [filterForm, resetPage]);

  const resetFilter = useCallback(() => {
    setFilterForm(EMPTY_FILTER);
    setAppliedFilter(EMPTY_FILTER);
    resetPage();
  }, [resetPage]);

  const onTableChange = useCallback<NonNullable<TableProps<UserMessage>["onChange"]>>(
    (pagination) => {
      if (pagination.current) setPage(pagination.current);
      if (pagination.pageSize) setPageSize(pagination.pageSize);
    },
    [setPage, setPageSize],
  );

  const actionPending =
    activateMutation.isPending ||
    blockMutation.isPending ||
    unlockMutation.isPending;

  const columns = useMemo<TableProps<UserMessage>["columns"]>(
    () =>
      buildUserColumns({
        t,
        actionPending,
        onActivate: handleActivate,
        onBlock: handleBlock,
        onUnlock: handleUnlock,
        onView: (id) => setDetailUserId(id),
      }),
    [t, actionPending, handleActivate, handleBlock, handleUnlock],
  );

  return {
    // data
    users,
    pendingIds,
    total: listQuery.data?.pagination?.total ?? 0,
    isLoading: listQuery.isLoading,
    isFetching: listQuery.isFetching,
    error: listQuery.error,
    refetch: listQuery.refetch,
    // table
    columns,
    page,
    pageSize,
    onTableChange,
    // filters
    filterForm,
    setFilterForm,
    applyFilter,
    resetFilter,
    // row actions
    handleActivate,
    handleBlock,
    handleUnlock,
    actionPending,
    // detail drawer
    detailUserId,
    openDetail: (id: string) => setDetailUserId(id),
    closeDetail: () => setDetailUserId(null),
    // register modal
    registerOpen,
    openRegister: () => setRegisterOpen(true),
    closeRegister: () => setRegisterOpen(false),
    invalidateList,
  };
}
