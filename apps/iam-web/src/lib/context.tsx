"use client";

import "./web-runtime";

import type { UserMessage } from "@vtuanjsorg/api-client";
import { UserMessageSchema } from "@vtuanjsorg/api-client";
import { createCommonContext } from "@vtuanjsorg/lib";
import type {
  Breadcrumb,
  BreadcrumbItem,
  CommonContextValue as CommonContextValueBase,
} from "@vtuanjsorg/lib";

import { USER_INFO_KEY } from "@/lib/auth";

// The current user is the signed-in UserMessage, persisted to localStorage
// (under `iam_user_info`) so the UI re-hydrates on reload.
const common = createCommonContext({
  userInfoKey: USER_INFO_KEY,
  schema: UserMessageSchema,
});

export const CommonProvider = common.CommonProvider;
export const useCommon = common.useCommon;
export const usePageMeta = common.usePageMeta;

export type CommonContextValue = CommonContextValueBase<UserMessage>;
export type { Breadcrumb, BreadcrumbItem };
