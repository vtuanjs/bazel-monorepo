"use client";

import { AuthQuery, UserQuery } from "@vtuanjsorg/api-client";
import type { OrgInfo } from "@vtuanjsorg/api-client";
import { useMutation } from "@connectrpc/connect-query";
import { App, List, Modal, Spin } from "antd";
import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Suspense, useEffect, useRef, useState } from "react";

import { queryParams, routes } from "@/config";
import { setSessionExpires, setToken, setTokenExpires } from "@/lib/auth";
import { connectMessage } from "@/lib/connect-error";
import { useCommon } from "@/lib/context";
import { redirectToIamLogin } from "@/lib/sso";
import { useRouter } from "@/navigation";

// iam-web redirects here with ?code=<one-time>. We exchange it for a session at
// request time, so this page is never statically prerendered.
export const dynamic = "force-dynamic";

export default function CallbackPage() {
  // useSearchParams requires a Suspense boundary to avoid a CSR bailout at build.
  return (
    <Suspense fallback={<Spin size="large" />}>
      <CallbackExchange />
    </Suspense>
  );
}

function CallbackExchange() {
  const t = useTranslations();
  const router = useRouter();
  const { message } = App.useApp();
  const { setCurrentUser } = useCommon();
  const searchParams = useSearchParams();
  const triggered = useRef(false);

  const code = searchParams.get(queryParams.code) ?? "";

  const [orgs, setOrgs] = useState<OrgInfo[]>([]);
  const [pickerOpen, setPickerOpen] = useState(false);

  // The unscoped access token minted by LoginByCode — exchanged (with the
  // chosen org) for an org-scoped token. Held in refs so the org-pick handler
  // and the post-exchange GetCurrentUser call can read them.
  const loginTokenRef = useRef<string>("");
  const selectedOrgRef = useRef<OrgInfo | null>(null);

  const fail = (err: unknown) => {
    message.error(connectMessage(err, t("Auth.SessionExpired")));
    redirectToIamLogin();
  };

  // Step 4: load the current user for the chosen org, persist it, go to the app.
  const currentUserMutation = useMutation(UserQuery.getCurrentUser, {
    onSuccess: (res) => {
      setCurrentUser(res);
      router.replace(routes.dashboard);
    },
    onError: fail,
  });

  // Step 3: trade the unscoped token + org for an org-scoped session. The
  // refresh cookie is rotated server-side; we mirror only the access token.
  const exchangeMutation = useMutation(AuthQuery.exchangeToken, {
    onSuccess: (res) => {
      setToken(res.accessToken);
      setTokenExpires(res.accessTokenExpiresAt);
      setSessionExpires(res.refreshTokenExpiresAt);
      setPickerOpen(false);
      currentUserMutation.mutate({ orgId: selectedOrgRef.current?.id ?? "" });
    },
    onError: fail,
  });

  const pickOrg = (org: OrgInfo) => {
    selectedOrgRef.current = org;
    exchangeMutation.mutate({
      accessToken: loginTokenRef.current,
      orgCode: org.code,
    });
  };

  // Step 2: exchange the one-time code for the user, the refresh cookie, and the
  // list of orgs. One org → exchange immediately; many → let the user pick.
  const loginMutation = useMutation(AuthQuery.loginByCode, {
    onSuccess: (res) => {
      loginTokenRef.current = res.token;
      setToken(res.token);
      setTokenExpires(res.expired);
      setSessionExpires(res.refreshTokenExpired);
      if (res.orgs.length === 0) {
        router.replace(routes.accessDenied);
        return;
      }
      if (res.orgs.length === 1) {
        pickOrg(res.orgs[0]);
        return;
      }
      setOrgs(res.orgs);
      setPickerOpen(true);
    },
    onError: fail,
  });

  const { mutate: startLogin } = loginMutation;

  // Step 1: kick off the exchange once, when the page loads with a code.
  useEffect(() => {
    if (triggered.current) return;
    triggered.current = true;
    if (!code) {
      redirectToIamLogin();
      return;
    }
    startLogin({ code });
  }, [code, startLogin]);

  return (
    <div
      data-testid="callback-page"
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        minHeight: "100vh",
      }}
    >
      <Spin size="large" tip={t("Auth.SigningIn")}>
        <div style={{ minHeight: 80, width: 80 }} />
      </Spin>

      <Modal
        open={pickerOpen}
        title={t("Wms.SelectOrg")}
        footer={null}
        closable={false}
        maskClosable={false}
        data-testid="select-org-modal"
      >
        <List
          dataSource={orgs}
          renderItem={(org) => (
            <List.Item
              onClick={() => pickOrg(org)}
              style={{ cursor: "pointer" }}
              data-testid={`select-org-option-${org.code}`}
            >
              <List.Item.Meta title={org.name} description={org.code} />
            </List.Item>
          )}
        />
      </Modal>
    </div>
  );
}
