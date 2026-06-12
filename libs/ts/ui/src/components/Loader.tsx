"use client";

import { Spin } from "antd";
import type { SpinProps } from "antd";
// Namespace import keeps `React` in scope for the Bazel swc classic JSX emit.
import * as React from "react";

export interface LoaderProps extends SpinProps {
  /** Fill the viewport height and center — for route-level loading guards. */
  fullHeight?: boolean;
  /** Minimum height when not full-height (px). Defaults to 160. */
  minHeight?: number;
}

/**
 * Loader centers an Ant Design Spin inside a flex box — the centered spinner
 * used by route guards and pending sections.
 */
export function Loader({
  fullHeight = false,
  minHeight = 160,
  size = "large",
  ...spinProps
}: LoaderProps) {
  return (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        height: fullHeight ? "100vh" : undefined,
        minHeight: fullHeight ? undefined : minHeight,
      }}
    >
      <Spin size={size} {...spinProps} />
    </div>
  );
}
