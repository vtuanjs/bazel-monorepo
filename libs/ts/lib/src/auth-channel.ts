"use client";

import { webRuntime } from "./runtime-config";

// Cross-tab auth coordination. A BroadcastChannel lets the tab that ends a
// session notify the others so they redirect immediately, instead of only on
// their next user action. (localStorage is already shared, so the tokens are
// gone for every tab — this just makes idle tabs react promptly.)

type AuthMessage = { type: "logout" };

let channel: BroadcastChannel | null = null;

function getChannel(): BroadcastChannel | null {
  if (typeof window === "undefined" || typeof BroadcastChannel === "undefined") {
    return null;
  }
  if (!channel) {
    channel = new BroadcastChannel(webRuntime().authChannelName);
  }
  return channel;
}

/** broadcastLogout tells other tabs the session ended so they redirect too. */
export function broadcastLogout(): void {
  getChannel()?.postMessage({ type: "logout" } satisfies AuthMessage);
}

/**
 * onAuthLogout subscribes to cross-tab logout events and returns an unsubscribe
 * fn. A BroadcastChannel never delivers a tab its own posts, so the tab that
 * called broadcastLogout won't re-handle it (it's already redirecting).
 */
export function onAuthLogout(handler: () => void): () => void {
  const ch = getChannel();
  if (!ch) return () => {};
  const listener = (event: MessageEvent<AuthMessage>) => {
    if (event.data?.type === "logout") handler();
  };
  ch.addEventListener("message", listener);
  return () => ch.removeEventListener("message", listener);
}
