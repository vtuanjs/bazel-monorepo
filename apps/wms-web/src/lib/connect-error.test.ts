import { Code, ConnectError } from "@connectrpc/connect";
import { describe, expect, it } from "vitest";

import {
  connectCode,
  connectMessage,
  isCanceled,
  isCode,
  isUnauthenticated,
  toConnectError,
} from "./connect-error";

describe("connect-error helpers", () => {
  it("coerces arbitrary errors into a ConnectError", () => {
    const ce = toConnectError(new Error("boom"));
    expect(ce).toBeInstanceOf(ConnectError);
    expect(ce.code).toBe(Code.Unknown);
  });

  it("returns the code of a ConnectError", () => {
    const err = new ConnectError("nope", Code.PermissionDenied);
    expect(connectCode(err)).toBe(Code.PermissionDenied);
  });

  it("matches a specific code with isCode", () => {
    const err = new ConnectError("nope", Code.NotFound);
    expect(isCode(err, Code.NotFound)).toBe(true);
    expect(isCode(err, Code.Internal)).toBe(false);
    expect(isCode(new Error("plain"), Code.NotFound)).toBe(false);
  });

  it("returns the rawMessage without the [code] prefix", () => {
    const err = new ConnectError("sentence cannot be empty", Code.InvalidArgument);
    // .message carries the prefix; connectMessage strips it.
    expect(err.message).toContain("[invalid_argument]");
    expect(connectMessage(err)).toBe("sentence cannot be empty");
  });

  it("falls back when the error carries no message", () => {
    const err = new ConnectError("", Code.Unknown);
    expect(connectMessage(err, "default text")).toBe("default text");
  });

  it("classifies canceled and unauthenticated errors", () => {
    expect(isCanceled(new ConnectError("x", Code.Canceled))).toBe(true);
    expect(isUnauthenticated(new ConnectError("x", Code.Unauthenticated))).toBe(true);
    expect(isUnauthenticated(new ConnectError("x", Code.Internal))).toBe(false);
  });
});
