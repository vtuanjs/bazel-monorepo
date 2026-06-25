import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// jsdom + Node's real BroadcastChannel clash on Event types, so we use a tiny
// in-process fake that mirrors the cross-tab contract: a message posted by one
// instance is delivered to every *other* instance sharing the channel name.
type Listener = (event: { data: unknown }) => void;

class FakeBroadcastChannel {
  static instances: FakeBroadcastChannel[] = [];
  private listeners = new Set<Listener>();
  constructor(public readonly name: string) {
    FakeBroadcastChannel.instances.push(this);
  }
  postMessage(data: unknown): void {
    for (const inst of FakeBroadcastChannel.instances) {
      if (inst !== this && inst.name === this.name) {
        inst.listeners.forEach((l) => l({ data }));
      }
    }
  }
  addEventListener(_type: string, l: Listener): void {
    this.listeners.add(l);
  }
  removeEventListener(_type: string, l: Listener): void {
    this.listeners.delete(l);
  }
  close(): void {}
}

// The test runtime config uses "test-auth" as the channel name.
const CHANNEL = "test-auth";

describe("auth-channel", () => {
  let onAuthLogout: typeof import("./auth-channel").onAuthLogout;
  let broadcastLogout: typeof import("./auth-channel").broadcastLogout;

  beforeEach(async () => {
    FakeBroadcastChannel.instances = [];
    vi.stubGlobal("BroadcastChannel", FakeBroadcastChannel);
    // Fresh module per test so the cached channel singleton starts empty.
    vi.resetModules();
    // resetModules also drops the registered runtime config, so re-register it
    // on the fresh module graph before importing auth-channel.
    await import("./test-setup");
    ({ onAuthLogout, broadcastLogout } = await import("./auth-channel"));
  });
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("delivers a logout posted by another tab to subscribers", () => {
    const handler = vi.fn();
    const off = onAuthLogout(handler);

    new FakeBroadcastChannel(CHANNEL).postMessage({ type: "logout" });

    expect(handler).toHaveBeenCalledTimes(1);
    off();
  });

  it("broadcastLogout posts to other tabs but not the sender", () => {
    const senderHandler = vi.fn();
    onAuthLogout(senderHandler); // subscribes the singleton (the "sender" tab)

    const otherHandler = vi.fn();
    const otherTab = new FakeBroadcastChannel(CHANNEL);
    otherTab.addEventListener("message", (e) => {
      if ((e.data as { type?: string }).type === "logout") otherHandler();
    });

    broadcastLogout();

    expect(otherHandler).toHaveBeenCalledTimes(1); // other tab notified
    expect(senderHandler).not.toHaveBeenCalled(); // sender never self-receives
  });

  it("ignores unrelated messages and stops firing after unsubscribe", () => {
    const handler = vi.fn();
    const off = onAuthLogout(handler);
    const otherTab = new FakeBroadcastChannel(CHANNEL);

    otherTab.postMessage({ type: "something-else" });
    expect(handler).not.toHaveBeenCalled();

    off();
    otherTab.postMessage({ type: "logout" });
    expect(handler).not.toHaveBeenCalled();
  });
});
