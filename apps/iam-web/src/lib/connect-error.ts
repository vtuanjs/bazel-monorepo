"use client";

import { Code, ConnectError } from "@connectrpc/connect";
import { App } from "antd";
import { useCallback } from "react";

import { routes } from "@/config";
import { useRouter } from "@/navigation";

import { clearToken } from "./auth";

/**
 * Connect error handling for the UI layer.
 * See https://connectrpc.com/docs/web/errors/.
 *
 * Every failed RPC rejects with a ConnectError. `ConnectError.from(err)`
 * normalizes anything thrown into one, so these helpers are safe to call on a
 * react-query `error: unknown`.
 */

/** toConnectError coerces any thrown value into a ConnectError. */
export function toConnectError(err: unknown): ConnectError {
  return ConnectError.from(err);
}

/** connectCode returns the Connect Code for any error (Unknown if none). */
export function connectCode(err: unknown): Code {
  return ConnectError.from(err).code;
}

/** isCode reports whether `err` is a ConnectError with the given code. */
export function isCode(err: unknown, code: Code): boolean {
  return err instanceof ConnectError && err.code === code;
}

/**
 * connectMessage returns a clean, user-facing message: the server's
 * `rawMessage` (without the `[code]` prefix that `.message` carries), falling
 * back to a generic string when none is present.
 */
export function connectMessage(err: unknown, fallback = "Something went wrong"): string {
  const ce = ConnectError.from(err);
  return ce.rawMessage || fallback;
}

/** isCanceled is true when an RPC was aborted (signal abort / unmount). */
export function isCanceled(err: unknown): boolean {
  return isCode(err, Code.Canceled);
}

/** isUnauthenticated is true for 401-equivalent errors (token missing/expired). */
export function isUnauthenticated(err: unknown): boolean {
  return isCode(err, Code.Unauthenticated);
}

/**
 * useConnectError returns a handler that surfaces an RPC error to the user via
 * AntD's `message`, and on `Unauthenticated` clears the session and redirects
 * to login. Canceled errors (component unmounted, signal aborted) are silently
 * ignored — they are not real failures.
 *
 * Use it from `onError` callbacks:
 *   const handleError = useConnectError();
 *   useMutation(UserQuery.blockUser, { onError: handleError });
 */
export function useConnectError() {
  const { message } = App.useApp();
  const router = useRouter();

  return useCallback(
    (err: unknown, fallback?: string) => {
      if (isCanceled(err)) return;
      if (isUnauthenticated(err)) {
        clearToken();
        message.error(connectMessage(err, "Your session has expired. Please sign in again."));
        router.replace(routes.login);
        return;
      }
      message.error(connectMessage(err, fallback));
    },
    [message, router],
  );
}
