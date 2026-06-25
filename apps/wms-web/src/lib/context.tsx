"use client";

import "./web-runtime";

import type { GetCurrentUserResponse } from "@vtuanjsorg/api-client";
import { GetCurrentUserResponseSchema } from "@vtuanjsorg/api-client";
import { createCommonContext } from "@vtuanjsorg/lib";
import type {
  Breadcrumb,
  BreadcrumbItem,
  CommonContextValue as CommonContextValueBase,
} from "@vtuanjsorg/lib";

import { USER_INFO_KEY } from "@/lib/auth";

// The current user is the GetCurrentUser response: the user profile, the
// selected org, and the user's roles in that org. It's persisted to localStorage
// (under `wms_user_info`) after ExchangeToken so the UI re-hydrates on reload.
const common = createCommonContext({
  userInfoKey: USER_INFO_KEY,
  schema: GetCurrentUserResponseSchema,
});

export const CommonProvider = common.CommonProvider;
export const useCommon = common.useCommon;
export const usePageMeta = common.usePageMeta;

export type CommonContextValue = CommonContextValueBase<GetCurrentUserResponse>;
export type { Breadcrumb, BreadcrumbItem };
